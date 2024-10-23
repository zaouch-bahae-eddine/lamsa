const amqp = require('amqplib');

class RabbitMQManager {
    constructor(config) {
        this.config = config;
        this.connection = null;
        this.channel = null;
        this.reconnectTimeout = null;
        this.isShuttingDown = false;
        this.consumers = new Map();
    }

    async connect() {
        try {
            this.connection = await amqp.connect(this.config.url);
            this.channel = await this.connection.createChannel();
            
            console.log('Connected to RabbitMQ');
            
            this.connection.on('error', (err) => {
                console.error('RabbitMQ connection error', err);
                this.reconnect();
            });
            
            this.connection.on('close', () => {
                if (!this.isShuttingDown) {
                    console.warn('RabbitMQ connection closed unexpectedly');
                    this.reconnect();
                }
            });
            
        } catch (error) {
            console.error('Failed to connect to RabbitMQ:', error);
            this.reconnect();
        }
    }

    async gracefulShutdown() {
        this.isShuttingDown = true;
        console.log('Initiating graceful shutdown of RabbitMQ connection...');
        
        if (this.channel) {
            await this.channel.close();
        }
        if (this.connection) {
            await this.connection.close();
        }
        
        console.log('RabbitMQ connection closed gracefully');
    }
    
    reconnect() {
        if (this.reconnectTimeout) {
            return;
        }
        this.reconnectTimeout = setTimeout(async () => {
            console.log('Attempting to reconnect to RabbitMQ...');
            this.reconnectTimeout = null;
            await this.connect();
        }, 5000); // Wait for 5 seconds before attempting to reconnect
    }
    

    async publishMessage(queue, message) {
        if (!this.channel) {
            throw new Error('RabbitMQ channel not initialized');
        }

        try {
            await this.channel.assertQueue(queue, { durable: true });
            this.channel.sendToQueue(queue, Buffer.from(JSON.stringify(message)));
            console.log(`Message sent to queue ${queue}: ${message}`);
        } catch (error) {
            console.error('Error publishing message:', error);
            throw error;
        }
    }

    async consumeMessages(queue, messageHandler, correlationId = null) {
        if (!this.channel) {
            throw new Error('RabbitMQ channel not initialized');
        }

        try {
            await this.channel.assertQueue(queue, { durable: true });
            const { consumerTag } = this.channel.consume(queue, (msg) => {
                if (msg !== null) {
                    const content = JSON.parse(msg.content.toString());
                    console.log(`Content: ${content}`, content.CorrelationId, correlationId);
                    if (!correlationId || content.CorrelationId === correlationId) {
                        messageHandler(content);
                        this.channel.ack(msg);
                    }
                    else {
                        this.channel.nack(msg, false, true);
                    }
                } 
            }, { noAck: false });

            if (correlationId) {
                this.consumers.set(correlationId, consumerTag);
            }
            return consumerTag;
        } catch (error) {
            console.error('Error consuming messages:', error);
            throw error;
        }
    }

    async cancelConsumer(correlationId) {
        const consumerTag = this.consumers.get(correlationId);
        if (consumerTag) {
            await this.channel.cancel(consumerTag);
            this.consumers.delete(correlationId);
            console.log(`Cancelled consumer for correlation ID: ${correlationId}`);
        } else {
            console.log(`No consumer found for correlation ID: ${correlationId}`);
        }
    }
    
    async closeConnection() {
        try {
            await this.channel.close();
            await this.connection.close();
            console.log('RabbitMQ connection closed');
        } catch (error) {
            console.error('Error closing RabbitMQ connection:', error);
        }
    }
}

module.exports = RabbitMQManager;