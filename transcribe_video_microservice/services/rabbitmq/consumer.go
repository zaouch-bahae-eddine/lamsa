package rabbitmq

import (
	"log"
	"os"
	"sync"
	"time"

	"github.com/streadway/amqp"
)

// Function to connect and listen to the RabbitMQ queue
func ListenToQueue(processingQueueMessage func([]byte) error, queueName string, numberWorker int, processPerMin int) error {
	log.Print("Listening to queue", queueName)
	conn, err := amqp.Dial(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
		return err
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		queueName, // Name of the queue
		true,      // Durable
		false,     // Delete when unused
		false,     // Exclusive
		false,     // No-wait
		nil,       // Arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
		return err
	}

	msgs, err := ch.Consume(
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
				processingQueueMessage(msg.Body) // Pass the video filename or metadata for processing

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
