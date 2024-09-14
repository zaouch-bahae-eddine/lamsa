const amqp = require('amqplib');

const rabbitmqUrl = 'amqp://admin:password@rabbitmq:5672/';

async function publishMessage(queue, message) {
  try {
    // Create a connection to RabbitMQ server
    const connection = await amqp.connect(rabbitmqUrl);

    // Create a channel
    const channel = await connection.createChannel();

    // Assert a queue into existence
    await channel.assertQueue(queue, {
      durable: false
    });

    // Send message to queue
    channel.sendToQueue(queue, Buffer.from(message));
    console.log(`Message sent to queue ${queue}: ${message}`);

    // Close the connection after a small delay
    setTimeout(() => {
      connection.close();
    }, 500);
  } catch (error) {
    console.error('Error in publishing message:', error);
  }
}

// Publish a test message to 'test_queue'
// publishMessage('test_queue', 'Hello from RabbitMQ!');
