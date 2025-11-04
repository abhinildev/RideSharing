package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	//"ride-sharing/services/trip-service/internal/domain"
	//"ride-sharing/services/trip-service/internal/infrastructure/repository"
	//"ride-sharing/services/trip-service/internal/service"
	"syscall"
	"ride-sharing/shared/env"
	"ride-sharing/shared/messaging"
	//"time"
	//"net/http"
	//h "ride-sharing/services/trip-service/internal/infrastructure/http"
	//hand "ride-sharing/services/trip-service/internal/infrastructure/grpc"
	grpcserver "google.golang.org/grpc"
)
var GrpcAddr=":9092"
func main(){
	//ctx:=context.Background()
	rabbitMqURI := env.GetString("RABBITMQ_URI", "amqp://guest:guest@rabbitmq:5672/")
	
	//mux :=http.NewServeMux()
	ctx,cancel:=context.WithCancel(context.Background())
	defer cancel()
	go func(){
		sigCh :=make(chan os.Signal,1)
		signal.Notify(sigCh,os.Interrupt,syscall.SIGTERM)
		<-sigCh
		cancel()
	}()
	lis,err :=net.Listen("tcp",GrpcAddr)
	if err !=nil{
		log.Fatalf("failed to listen : %v",err)
	}
	svc :=NewService()
	rabbitmq, err := messaging.NewRabbitMQ(rabbitMqURI)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitmq.Close()

	log.Println("Starting RabbitMQ connection")
	grpcServer :=grpcserver.NewServer()
	NewGrpcHandler(grpcServer,svc)
	//grpcServer :=grpc.NewServer()
	//hand.NewGRPCHandler(grpcServer,svc)
	consumer := NewTripConsumer(rabbitmq,svc)
	go func() {
		if err := consumer.Listen(); err != nil {
			log.Fatalf("Failed to listen to the message: %v", err)
		}
	}()
	log.Printf("Starting grpc server on post %s",lis.Addr().String())
	go func ()  {
		if err:=grpcServer.Serve(lis); err!=nil{
			log.Printf("failed to server: %v",err)
			cancel()
		}
	}()
	<-ctx.Done()
	log.Println("Shutting down the server...")
	grpcServer.GracefulStop()
}