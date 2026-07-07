package config

import (
	"os"
	"testing"
)

func TestLoadConfig_UsesDefaults(t *testing.T) {
	// clear relevant env vars
	os.Unsetenv("ECOMMERCE_PORT")
	os.Unsetenv("ECOMMERCE_RABBITMQ_URL")
	os.Unsetenv("ECOMMERCE_EXCHANGE_NAME")

	var cfg Config
	if err := LoadConfig(&cfg); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.RabbitMQURL != "amqp://guest:guest@localhost:5672/" {
		t.Fatalf("expected default RabbitMQURL, got %s", cfg.RabbitMQURL)
	}
	if cfg.ExchangeName != "notifications" {
		t.Fatalf("expected default ExchangeName, got %s", cfg.ExchangeName)
	}
}

func TestLoadConfig_ReadsEnv(t *testing.T) {
	os.Setenv("ECOMMERCE_PORT", "9090")
	os.Setenv("ECOMMERCE_RABBITMQ_URL", "amqp://user:pass@host:1234/")
	os.Setenv("ECOMMERCE_EXCHANGE_NAME", "testexchange")
	os.Setenv("ECOMMERCE_PORT_NUM", "9090")
	defer func() {
		os.Unsetenv("ECOMMERCE_PORT")
		os.Unsetenv("ECOMMERCE_RABBITMQ_URL")
		os.Unsetenv("ECOMMERCE_EXCHANGE_NAME")
		os.Unsetenv("ECOMMERCE_PORT_NUM")
	}()

	var cfg Config
	if err := LoadConfig(&cfg); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.PortNum != 9090 {
		t.Fatalf("expected port number 9090, got %d", cfg.PortNum)
	}
}

func TestLoadConfig_InvalidInt(t *testing.T) {
	os.Setenv("ECOMMERCE_PORT_NUM", "invalid")
	defer os.Unsetenv("ECOMMERCE_PORT_NUM")

	var cfg Config
	if err := LoadConfig(&cfg); err == nil {
		t.Fatal("expected error parsing PORT_NUM, got nil")
	}
}
