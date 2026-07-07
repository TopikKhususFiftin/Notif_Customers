//go:build test
// +build test

package repository

import amqp "github.com/rabbitmq/amqp091-go"

type amqpConnWrapper struct {
	conn *amqp.Connection
}

func (w *amqpConnWrapper) Channel() (RabbitMQChannel, error) {
	return nil, nil
}

type amqpChannelWrapper struct {
	ch *amqp.Channel
}

func (w *amqpChannelWrapper) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
	return nil
}

func (w *amqpChannelWrapper) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	return amqp.Queue{}, nil
}

func (w *amqpChannelWrapper) QueueBind(name, key, exchange string, noWait bool, args amqp.Table) error {
	return nil
}

func (w *amqpChannelWrapper) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	return nil, nil
}

func (w *amqpChannelWrapper) Close() error {
	return nil
}

func NewRabbitMQRepositoryFromConn(conn *amqp.Connection, exchange string) *RabbitMQRepository {
	return NewRabbitMQRepository(&amqpConnWrapper{conn: conn}, exchange)
}
