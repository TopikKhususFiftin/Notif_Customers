package repository

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"notification_consumer/internal/entity"
	amqp "github.com/rabbitmq/amqp091-go"
)

type fakeChannel struct {
	msgs chan amqp.Delivery
}

func (f *fakeChannel) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
	return nil
}

func (f *fakeChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	return amqp.Queue{Name: name}, nil
}

func (f *fakeChannel) QueueBind(name, key, exchange string, noWait bool, args amqp.Table) error {
	return nil
}

func (f *fakeChannel) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	return f.msgs, nil
}

func (f *fakeChannel) Close() error {
	return nil
}

type fakeConn struct {
	channel RabbitMQChannel
	err     error
}

func (f *fakeConn) Channel() (RabbitMQChannel, error) {
	return f.channel, f.err
}

type failingChannel struct {
	failOn string
}

func (f *failingChannel) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
	if f.failOn == "exchange" {
		return errors.New("exchange error")
	}
	return nil
}

func (f *failingChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	if f.failOn == "queue" {
		return amqp.Queue{}, errors.New("queue error")
	}
	return amqp.Queue{Name: name}, nil
}

func (f *failingChannel) QueueBind(name, key, exchange string, noWait bool, args amqp.Table) error {
	if f.failOn == "bind" {
		return errors.New("bind error")
	}
	return nil
}

func (f *failingChannel) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	if f.failOn == "consume" {
		return nil, errors.New("consume error")
	}
	return make(chan amqp.Delivery), nil
}

func (f *failingChannel) Close() error {
	return nil
}

func TestConsumeMessagesSms_ChannelError(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{err: ErrChannelNotAvailable}, "test")
	if err := repo.ConsumeMessagesSms(context.Background(), "sms-service"); err == nil {
		t.Fatal("expected error when channel open fails")
	}
}

func TestConsumeMessagesSms_ProcessMessage(t *testing.T) {
	msgChan := make(chan amqp.Delivery)
	repo := NewRabbitMQRepository(&fakeConn{channel: &fakeChannel{msgs: msgChan}}, "test")

	if err := repo.ConsumeMessagesSms(context.Background(), "sms-service"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// send a valid json message
	valid := entity.Message{OrderID: "1", UserID: "u1", Content: "hello", Timestamp: "t"}
	encoded, _ := json.Marshal(valid)

	msgChan <- amqp.Delivery{Body: encoded}
	msgChan <- amqp.Delivery{Body: []byte("not json")}
	close(msgChan)

	// give goroutine time to process
	time.Sleep(100 * time.Millisecond)
}

func TestConsumeMessagesFcm_ProcessMessage(t *testing.T) {
	msgChan := make(chan amqp.Delivery)
	repo := NewRabbitMQRepository(&fakeConn{channel: &fakeChannel{msgs: msgChan}}, "test")

	if err := repo.ConsumeMessagesFcm(context.Background(), "fcm-service"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	valid := entity.Message{OrderID: "2", UserID: "u2", Content: "hello fcm", Timestamp: "t2"}
	encoded, _ := json.Marshal(valid)

	msgChan <- amqp.Delivery{Body: encoded}
	msgChan <- amqp.Delivery{Body: []byte("bad payload")}
	close(msgChan)
	
	time.Sleep(100 * time.Millisecond)
}

func TestConsumeMessagesEmail_ProcessMessage(t *testing.T) {
	msgChan := make(chan amqp.Delivery)
	repo := NewRabbitMQRepository(&fakeConn{channel: &fakeChannel{msgs: msgChan}}, "test")

	if err := repo.ConsumeMessagesEmail(context.Background(), "email-service"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	valid := entity.Message{OrderID: "3", UserID: "u3", Content: "hello email", Timestamp: "t3"}
	encoded, _ := json.Marshal(valid)

	msgChan <- amqp.Delivery{Body: encoded}
	msgChan <- amqp.Delivery{Body: []byte("bad payload")}
	close(msgChan)

	time.Sleep(100 * time.Millisecond)
}

func TestConsumeMessagesSms_ExchangeDeclareFailure(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{channel: &failingChannel{failOn: "exchange"}}, "test")
	if err := repo.ConsumeMessagesSms(context.Background(), "sms-service"); err == nil {
		t.Fatal("expected exchange declare error")
	}
}

func TestConsumeMessagesSms_QueueDeclareFailure(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{channel: &failingChannel{failOn: "queue"}}, "test")
	if err := repo.ConsumeMessagesSms(context.Background(), "sms-service"); err == nil {
		t.Fatal("expected queue declare error")
	}
}

func TestConsumeMessagesSms_QueueBindFailure(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{channel: &failingChannel{failOn: "bind"}}, "test")
	if err := repo.ConsumeMessagesSms(context.Background(), "sms-service"); err == nil {
		t.Fatal("expected queue bind error")
	}
}

func TestConsumeMessagesSms_ConsumeFailure(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{channel: &failingChannel{failOn: "consume"}}, "test")
	if err := repo.ConsumeMessagesSms(context.Background(), "sms-service"); err == nil {
		t.Fatal("expected consume error")
	}
}

func TestConsumeMessagesFcm_ExchangeDeclareFailure(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{channel: &failingChannel{failOn: "exchange"}}, "test")
	if err := repo.ConsumeMessagesFcm(context.Background(), "fcm-service"); err == nil {
		t.Fatal("expected exchange declare error for fcm")
	}
}

func TestConsumeMessagesEmail_QueueDeclareFailure(t *testing.T) {
	repo := NewRabbitMQRepository(&fakeConn{channel: &failingChannel{failOn: "queue"}}, "test")
	if err := repo.ConsumeMessagesEmail(context.Background(), "email-service"); err == nil {
		t.Fatal("expected queue declare error for email")
	}
}

func TestNewRabbitMQRepositoryFromConn(t *testing.T) {
	repo := NewRabbitMQRepositoryFromConn(nil, "test-exchange")
	if repo == nil {
		t.Fatal("expected repository instance")
	}
}

var ErrChannelNotAvailable = amqp.ErrClosed
