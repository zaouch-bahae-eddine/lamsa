const amqp = require('amqplib');

const rabbitmqUrl = 'amqp://localhost';

async function consumeMessage(queue) {
  try {
    // Create a connection to RabbitMQ server
    const connection = await amqp.connect(rabbitmqUrl);

    // Create a channel
    const channel = await connection.createChannel();

    // Assert a queue into existence
    await channel.assertQueue(queue, {
      durable: false
    });

    console.log(`Waiting for messages in ${queue}. To exit press CTRL+C`);

    // Consume messages from the queue
    channel.consume(queue, (msg) => {
      console.log(`Received message: ${msg.content}`);
      console.log(`Received message: ${msg.content.toString()}`);
    }, {
      noAck: true
    });
    console.log('Consumer started');
  } catch (error) {
    console.error('Error in consuming message:', error);
  }
}

// Consume messages from 'test_queue'
consumeMessage('test_queue');
