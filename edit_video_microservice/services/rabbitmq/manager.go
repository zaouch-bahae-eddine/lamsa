package rabbitmq

import (
	"log"
	"os"
	"sync"
	"time"

	"github.com/streadway/amqp"
)

type RabbitMQInterface interface {
	ConnectToQueue() error
	Close()
	Consume(processingQueueMessage func([]byte) error, queueName string, numberWorker int, processPerMin int) error
	Publisher(message string, queueName string) error
	DeclareQueue(queueName string) error
}

type RabbitMQ struct {
	Conn *amqp.Connection
	Ch   *amqp.Channel
	done chan bool
}

type ErrorMsg struct {
	correlationID string
	Msg           string
}

func NewRabbitMQ() RabbitMQInterface {
	return &RabbitMQ{
		done: make(chan bool),
	}
}

func (mq *RabbitMQ) ConnectToQueue() error {
	var err error
	mq.Conn, err = amqp.Dial(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ: %v", err)
		return err
	}

	mq.Ch, err = mq.Conn.Channel()
	if err != nil {
		log.Printf("Failed to open a channel: %v", err)
		return err
	}

	go mq.handleReconnect()

	return nil
}

func (mq *RabbitMQ) handleReconnect() {
	connectionAttempts := 0
	for {
		reason, ok := <-mq.Conn.NotifyClose(make(chan *amqp.Error))
		if !ok {
			log.Println("Connection closed. Shutting down.")
			mq.done <- true
			return
		}
		log.Printf("Connection closed: %s. Reconnecting...", reason)

		for {
			connectionAttempts++
			err := mq.ConnectToQueue()
			if err == nil {
				log.Println("Reconnected to RabbitMQ")
				break
			}
			if connectionAttempts > 10 {
				log.Printf("Failed to reconnect 10 times: %v. Retrying 10 times without success", err)
				mq.Close()
				// TODO: send email to admin
				return
			}
			log.Printf("Failed to reconnect: %v. Retrying in 5 seconds...", err)
			time.Sleep(5 * time.Second)
		}
	}
}

func (mq *RabbitMQ) Close() {
	log.Printf("Closing RabbitMQ connection")
	if mq.Ch != nil {
		mq.Ch.Close()
	}
	if mq.Conn != nil {
		mq.Conn.Close()
	}
	<-mq.done
}

// Function to connect and listen to the RabbitMQ queue
func (mq *RabbitMQ) Consume(processingQueueMessage func([]byte) error, queueName string, numberWorker int, processPerMin int) error {
	log.Print("Listening to queue: ", queueName)
	q, err := mq.Ch.QueueDeclarePassive(
		queueName, // queue name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue (%s): %v", queueName, err)
		return err
	}

	msgs, err := mq.Ch.Consume(
		q.Name, // Queue name
		"",     // Consumer
		false,  // Auto-ack
		false,  // Exclusive
		false,  // No-local
		false,  // No-wait
		nil,    // Args
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
		return err
	}

	// Create a buffered channel to limit concurrent processing
	semaphore := make(chan struct{}, numberWorker)

	// Create a channel to track processed messages
	processed := make(chan time.Time, processPerMin)

	var wg sync.WaitGroup
	go func() {
		for msg := range msgs {
			wg.Add(1)
			go func() {
				defer wg.Done()

				// Limit the number of workers
				if numberWorker > 0 {
					semaphore <- struct{}{}
					defer func() { <-semaphore }()
				}

				// Limit the number of messages processed per minute
				if processPerMin > 0 {
					select {
					case processed <- time.Now():
					default:
						oldestTime := <-processed
						if time.Since(oldestTime) < time.Minute {
							log.Printf("Rate limit reached. sleeping 1 min")
							time.Sleep(time.Minute)
						}
						processed <- time.Now()
					}
				}

				log.Printf("Received a message: %s", msg.Body)
				err = processingQueueMessage(msg.Body) // Pass the video filename or metadata for processing
				// TODO: Handle error

				// Acknowledge the message
				if err := msg.Ack(false); err != nil {
					log.Printf("Error acknowledging message: %v", err)
					return
				}
			}()
		}
		wg.Wait()
	}()

	log.Printf("Waiting for messages. To exit press CTRL+C")
	select {} // Block the main thread
}

func (mq *RabbitMQ) Publisher(message string, queueName string) error {
	// Declare a queue
	q, err := mq.Ch.QueueDeclarePassive(
		queueName, // queue name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue (%s): %v", queueName, err)
		return err
	}

	err = mq.Ch.Publish(
		"",     // exchange
		q.Name, // routing key
		false,  // mandatory
		false,  // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		})
	if err != nil {
		log.Fatalf("Failed to publish a message: %v", err)
		return err
	}
	return nil
}

func (mq *RabbitMQ) DeclareQueue(queueName string) error {
	_, err := mq.Ch.QueueDeclare(
		queueName, // Name of the queue
		true,      // Durable
		false,     // Delete when unused
		false,     // Exclusive
		false,     // No-wait
		nil,       // Arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue (%s): %v", queueName, err)
		return err
	}
	return nil
}
