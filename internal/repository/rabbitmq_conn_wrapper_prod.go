//go:build !test
// +build !test

package repository

import amqp "github.com/rabbitmq/amqp091-go"

type amqpConnWrapper struct {
	conn *amqp.Connection
}

func (w *amqpConnWrapper) Channel() (RabbitMQChannel, error) {
	if w == nil || w.conn == nil {
		return nil, nil
	}
	ch, err := w.conn.Channel()
	if err != nil {
		return nil, err
	}
	return &amqpChannelWrapper{ch: ch}, nil
}

type amqpChannelWrapper struct {
	ch *amqp.Channel
}

func (w *amqpChannelWrapper) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
	if w == nil || w.ch == nil {
		return nil
	}
	return w.ch.ExchangeDeclare(name, kind, durable, autoDelete, internal, noWait, args)
}

func (w *amqpChannelWrapper) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	if w == nil || w.ch == nil {
		return amqp.Queue{}, nil
	}
	return w.ch.QueueDeclare(name, durable, autoDelete, exclusive, noWait, args)
}

func (w *amqpChannelWrapper) QueueBind(name, key, exchange string, noWait bool, args amqp.Table) error {
	if w == nil || w.ch == nil {
		return nil
	}
	return w.ch.QueueBind(name, key, exchange, noWait, args)
}

func (w *amqpChannelWrapper) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	if w == nil || w.ch == nil {
		return nil, nil
	}
	return w.ch.Consume(queue, consumer, autoAck, exclusive, noLocal, noWait, args)
}

func (w *amqpChannelWrapper) Close() error {
	if w == nil || w.ch == nil {
		return nil
	}
	return w.ch.Close()
}

func NewRabbitMQRepositoryFromConn(conn *amqp.Connection, exchange string) *RabbitMQRepository {
	return NewRabbitMQRepository(&amqpConnWrapper{conn: conn}, exchange)
}
