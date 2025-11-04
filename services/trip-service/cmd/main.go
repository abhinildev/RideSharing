package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	//"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
	"syscall"
	"ride-sharing/shared/messaging"
	//amqp "github.com/rabbitmq.amqp091-go"
	//"time"
	//"net/http"
	"ride-sharing/services/trip-service/internal/infrastructure/events"
	"ride-sharing/shared/env"
	//h "ride-sharing/services/trip-service/internal/infrastructure/http"
	hand "ride-sharing/services/trip-service/internal/infrastructure/grpc"
	"google.golang.org/grpc"
)
var GrpcAddr=":9093"
func main(){
	rabbitMqURI := env.GetString("RABBITMQ_URI", "amqp://guest:guest@rabbitmq:5672/")
	//ctx:=context.Background()

	inmemRepo:=repository.NewInmemRepository()

	svc :=service.NewService(inmemRepo)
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
	rabbitmq,err:=messaging.NewRabbitMQ(rabbitMqURI)
	if err!=nil{
		log.Fatal(err)
	}
	defer rabbitmq.Close()
	log.Println("Starting rabbitmq connection")
	publisher:=events.NewTripEventPublisher(rabbitmq)
	//conn, err:= amqp.Dial()
	driverConsumer := events.NewDriverConsumer(rabbitmq, svc)
	go driverConsumer.Listen()
	grpcServer :=grpc.NewServer()
	hand.NewGRPCHandler(grpcServer,svc,publisher)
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