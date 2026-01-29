package transport

import (
	"encoding/json"
	"fmt"
	"log"

	"micro-shop/inventory-service/internal/service"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConsumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	service *service.InventoryService
}

type OrderCreatedEvent struct {
	OrderID   uint  `json:"order_id"`
	ProductID int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
}

func NewRabbitMQConsumer(url string, service *service.InventoryService) (*RabbitMQConsumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Объявляем exchange
	err = ch.ExchangeDeclare(
		"orders", // name
		"topic",  // type
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Создаем очередь
	q, err := ch.QueueDeclare(
		"inventory.orders", // name
		true,               // durable
		false,              // delete when unused
		false,              // exclusive
		false,              // no-wait
		nil,                // arguments
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	// Биндим очередь к exchange
	err = ch.QueueBind(
		q.Name,          // queue name
		"order.created", // routing key
		"orders",        // exchange
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to bind queue: %w", err)
	}

	return &RabbitMQConsumer{
		conn:    conn,
		channel: ch,
		service: service,
	}, nil
}

func (c *RabbitMQConsumer) Start() error {
	msgs, err := c.channel.Consume(
		"inventory.orders", // queue
		"",                 // consumer
		false,              // auto-ack
		false,              // exclusive
		false,              // no-local
		false,              // no-wait
		nil,                // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	go func() {
		for msg := range msgs {
			var event OrderCreatedEvent
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("Failed to unmarshal event: %v", err)
				msg.Nack(false, false)
				continue
			}

			log.Printf("Processing order %d: reserving product %d (qty: %d)",
				event.OrderID, event.ProductID, event.Quantity)

			// Резервируем товар
			if err := c.service.ReserveProduct(event.ProductID, event.Quantity); err != nil {
				log.Printf("Failed to reserve product: %v", err)
				msg.Nack(false, true) // requeue
				continue
			}

			log.Printf("Successfully reserved product for order %d", event.OrderID)
			msg.Ack(false)
		}
	}()

	log.Println("RabbitMQ consumer started")
	return nil
}

func (c *RabbitMQConsumer) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
