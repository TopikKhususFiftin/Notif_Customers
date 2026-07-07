package repository

import (
	"context"
	"encoding/json"
	"log"
	"notification_consumer/internal/entity"
	"notification_consumer/pkg/notification"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConn interface {
	Channel() (RabbitMQChannel, error)
}

type RabbitMQChannel interface {
	ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error)
	QueueBind(name, key, exchange string, noWait bool, args amqp.Table) error
	Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error)
	Close() error
}

func NewRabbitMQRepository(conn RabbitMQConn, exchange string) *RabbitMQRepository {
	return &RabbitMQRepository{conn: conn, exchangeName: exchange}
}

type RabbitMQRepository struct {
	conn         RabbitMQConn
	exchangeName string
}

func (r *RabbitMQRepository) ConsumeMessagesFcm(ctx context.Context, serviceName string) error {
	ch, err := r.conn.Channel()
	if err != nil {
		return err
	}

	err = ch.ExchangeDeclare(r.exchangeName, "fanout", true, false, false, false, nil)
	if err != nil {
		return err
	}

	q, err := ch.QueueDeclare(serviceName, true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = ch.QueueBind(q.Name, "", r.exchangeName, false, nil)
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, serviceName, false, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			var message entity.Message
			if err := json.Unmarshal(msg.Body, &message); err != nil {
				log.Printf("[%s] Failed to unmarshal message: %v", serviceName, err)
				continue
			}
			log.Printf("[%s] Received message: %+v", serviceName, message)

			notification.SendFcm(message)

			msg.Ack(false)
		}
	}()

	return nil
}

func (r *RabbitMQRepository) ConsumeMessagesSms(ctx context.Context, serviceName string) error {
	ch, err := r.conn.Channel()
	if err != nil {
		return err
	}

	err = ch.ExchangeDeclare(r.exchangeName, "fanout", true, false, false, false, nil)
	if err != nil {
		return err
	}

	q, err := ch.QueueDeclare(serviceName, true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = ch.QueueBind(q.Name, "", r.exchangeName, false, nil)
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, serviceName, false, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			var message entity.Message
			if err := json.Unmarshal(msg.Body, &message); err != nil {
				log.Printf("[%s] Failed to unmarshal message: %v", serviceName, err)
				continue
			}
			log.Printf("[%s] Received message: %+v", serviceName, message)
			notification.SendSms(message)
			msg.Ack(false)
		}
	}()

	return nil
}

func (r *RabbitMQRepository) ConsumeMessagesEmail(ctx context.Context, serviceName string) error {
	ch, err := r.conn.Channel()
	if err != nil {
		return err
	}

	err = ch.ExchangeDeclare(r.exchangeName, "fanout", true, false, false, false, nil)
	if err != nil {
		return err
	}

	q, err := ch.QueueDeclare(serviceName, true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = ch.QueueBind(q.Name, "", r.exchangeName, false, nil)
	if err != nil {
		return err
	}

	msgs, err := ch.Consume(q.Name, serviceName, false, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			var message entity.Message
			if err := json.Unmarshal(msg.Body, &message); err != nil {
				log.Printf("[%s] Failed to unmarshal message: %v", serviceName, err)
				continue
			}
			log.Printf("[%s] Received message: %+v", serviceName, message)

			notification.SendEmail(message)

			msg.Ack(false)
		}
	}()

	return nil
}
