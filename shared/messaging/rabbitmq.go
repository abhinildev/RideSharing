package messaging

import (
	"context"
	"fmt"
	"encoding/json"
	"log"
	"ride-sharing/shared/contracts"
	amqp "github.com/rabbitmq/amqp091-go"
)
const (
	TripExchange="trip"
)
type RabbitMQ struct {
	conn 	*amqp.Connection
	Channel *amqp.Channel
}
func NewRabbitMQ(uri string) (*RabbitMQ, error) {
	log.Printf("🔌 Attempting to connect to RabbitMQ: %s", uri)
	
	conn, err := amqp.Dial(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}
	log.Println("✅ Connected to RabbitMQ")
	
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create channel: %v", err)
	}
	log.Println("✅ Channel created")
	
	rmq := &RabbitMQ{
		conn:    conn,
		Channel: ch,
	}
	
	log.Println("📦 Setting up queues...")
	if err := rmq.setupExchangesAndQueues(); err != nil {
		rmq.Close()
		return nil, fmt.Errorf("failed to setup queues: %v", err)
	}
	log.Println("✅ Queues setup complete")
	
	return rmq, nil
}

func (r *RabbitMQ) setupExchangesAndQueues() error {
	 err := r.Channel.ExchangeDeclare(
		TripExchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	 )
	 if err!=nil{
		return fmt.Errorf("failed to declare exchange: %s: %v",TripExchange,err)
	 }
	 if err:=r.declareAndBindQueue(
		FindAvailableDriversQueue,
		[]string{
			contracts.TripEventCreated,
			contracts.TripEventDriverNotInterested,
		},
		TripExchange,
	 );err!=nil{
		return nil
	 }
	 if err := r.declareAndBindQueue(
		DriverCmdTripRequestQueue,
		[]string{contracts.DriverCmdTripRequest},
		TripExchange,
	); err != nil {
		return err
	}
	if err:=r.declareAndBindQueue(
		DriverTripResponseQueue,
		[]string{contracts.DriverCmdTripAccept,
		contracts.DriverCmdTripDecline},
		TripExchange,
	);err!=nil{
		return  err
	}
	if err :=r.declareAndBindQueue(
		NotifyDriverNoDriversFoundQueue,
		[]string{contracts.TripEventNoDriversFound},
		TripExchange,
	); err!=nil{
		return err
	}
	if err := r.declareAndBindQueue(
		NotifyDriverAssignQueue,
		[]string{contracts.TripEventDriverAssigned},
		TripExchange,
	); err != nil {
		return err
	}
	 return nil
}

func (r *RabbitMQ) Close(){
	if r.conn!=nil{
		r.conn.Close()
	}
}

func (r *RabbitMQ) PublishMessage(ctx context.Context, routingKey string, message contracts.AmqpMessage) error {
	log.Printf("Publishing message with routing key: %s",routingKey)
	jsonMsg,err:=json.Marshal(message)
	if err!=nil{
		return fmt.Errorf("failed to marshal message")
	}
	return r.Channel.PublishWithContext(ctx,
		TripExchange,      // exchange
		routingKey, // routing key
		false,   // mandatory
		false,   // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:      jsonMsg,
			DeliveryMode: amqp.Persistent,
		})
}
func (r *RabbitMQ) declareAndBindQueue(queueName string, messageTypes []string, exchange string) error {
	q, err := r.Channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, msg := range messageTypes {
		if err := r.Channel.QueueBind(
			q.Name,   // queue name
			msg,      // routing key
			exchange, // exchange
			false,
			nil,
		); err != nil {
			return fmt.Errorf("failed to bind queue to %s: %v", queueName, err)
		}
	}

	return nil
}


type MessageHandler func(context.Context, amqp.Delivery) error

func (r *RabbitMQ) ConsumeMessages(queueName string, handler MessageHandler) error {
	err := r.Channel.Qos(
		1,     // prefetchCount: Limit to 1 unacknowledged message per consumer
		0,     // prefetchSize: No specific limit on message size
		false, // global: Apply prefetchCount to each consumer individually
	)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %v", err)
	}

	
	
	msgs, err := r.Channel.Consume(
		queueName, // queue
		"",        // consumer
		false,      // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return err
	}

	ctx := context.Background()

	go func() {
		for msg := range msgs {
			log.Printf("Received a message: %s", msg.Body)

			if err := handler(ctx, msg); err != nil {
				//log.Fatalf("failed to handle the message: %v", err)
				log.Printf("ERROR: Failed to handle message: %v. Message body: %s", err, msg.Body)
				// Nack the message. Set requeue to false to avoid immediate redelivery loops.
				// Consider a dead-letter exchange (DLQ) or a more sophisticated retry mechanism for production.
				if nackErr := msg.Nack(false, false); nackErr != nil {
					log.Printf("ERROR: Failed to Nack message: %v", nackErr)
				}
				
				// Continue to the next message
				continue
			}

			// Only Ack if the handler succeeds
			if ackErr := msg.Ack(false); ackErr != nil {
				log.Printf("ERROR: Failed to Ack message: %v. Message body: %s", ackErr, msg.Body)
			}
		}
	}()

	return nil
}
