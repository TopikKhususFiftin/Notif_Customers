package repository

import "testing"

func TestAmqpConnWrapper_Nil(t *testing.T) {
	w := &amqpConnWrapper{conn: nil}
	ch, err := w.Channel()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch != nil {
		t.Fatalf("expected nil channel wrapper for nil connection, got %v", ch)
	}
}

func TestAmqpChannelWrapper_Nil(t *testing.T) {
	w := &amqpChannelWrapper{ch: nil}
	if err := w.ExchangeDeclare("x", "fanout", true, false, false, false, nil); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	if _, err := w.QueueDeclare("q", true, false, false, false, nil); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	if err := w.QueueBind("q", "", "x", false, nil); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	if _, err := w.Consume("q", "c", false, false, false, false, nil); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}
