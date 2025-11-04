package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"ride-sharing/shared/env"
	"syscall"
	"time"
	"ride-sharing/shared/messaging"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8081")
	rabbitMqURI=env.GetString("RABBITMQ_URI","amqp://guest:guest@rabbitmq:5672/")
)

func main() {
	log.Println("Starting API Gateway")
	
	mux := http.NewServeMux()

	//http.ListenAndServe(httpAddr,nil)
	rabbitmq, err := messaging.NewRabbitMQ(rabbitMqURI)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbitmq.Close()

	log.Println("Starting RabbitMQ connection")
	mux.HandleFunc("POST /trip/preview",enableCors(handleTripPreview))
	mux.HandleFunc("POST /trip/start",enableCors(handleTripStart))
	mux.HandleFunc("/ws/drivers",func(w http.ResponseWriter,r *http.Request){
		handleDriversWebSocket(w,r,rabbitmq)
	})
	mux.HandleFunc("/ws/riders",func(w http.ResponseWriter, r *http.Request) {
		handleRiderWebSocket(w,r,rabbitmq)
	})

	server :=&http.Server{
		Addr: httpAddr,
		Handler: mux,
	}
	serverErrors := make(chan error ,1)
	go func(){
		log.Printf("server listening on %s",httpAddr)
		serverErrors <- server.ListenAndServe()
	}()
	shutdown :=make(chan os.Signal,1)
	signal.Notify(shutdown,os.Interrupt,syscall.SIGTERM)
	select{
	case err:= <-serverErrors:
		log.Printf("Error starting the Server %v",err)
	case sig :=<-shutdown:
		log.Printf("Server is shutting down due to %v signal",sig)
	
	ctx , cancel:= context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err!=nil{
		log.Printf("could not stop server gracefully: %v",err)
		server.Close()
	}
	}

}
