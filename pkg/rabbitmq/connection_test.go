package rabbitmq

import "testing"

func TestNewRabbitMQConnection_InvalidURL(t *testing.T) {
	_, err := NewRabbitMQConnection("invalid-url")
	if err == nil {
		t.Fatal("expected error for invalid URL")
	}
}
