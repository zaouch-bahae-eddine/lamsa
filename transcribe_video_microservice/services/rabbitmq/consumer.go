package rabbitmq

import (
    "log"
    "github.com/streadway/amqp"
)

// Function to connect and listen to the RabbitMQ queue
func ListenToQueue(processingQueueMessage func([]byte)) {
    conn, err := amqp.Dial("amqp://admin:password@rabbitmq:5672/")
    if err != nil {
        log.Fatalf("Failed to connect to RabbitMQ: %v", err)
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        log.Fatalf("Failed to open a channel: %v", err)
    }
    defer ch.Close()

    q, err := ch.QueueDeclare(
        "video_queue", // Name of the queue
        true,         // Durable
        false,         // Delete when unused
        false,         // Exclusive
        false,         // No-wait
        nil,           // Arguments
    )
    if err != nil {
        log.Fatalf("Failed to declare a queue: %v", err)
    }

    msgs, err := ch.Consume(
        q.Name, // Queue name
        "",     // Consumer
        false,   // Auto-ack
        false,  // Exclusive
        false,  // No-local
        false,  // No-wait
        nil,    // Args
    )
    if err != nil {
        log.Fatalf("Failed to register a consumer: %v", err)
    }

    // Process incoming messages
    go func() {
        for d := range msgs {
            log.Printf("Received a message: %s", d.Body)
            processingQueueMessage(d.Body)  // Pass the video filename or metadata for processing
        }
    }()

    log.Printf("Waiting for messages. To exit press CTRL+C")
    select {} // Block the main thread
}
