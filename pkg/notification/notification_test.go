package notification

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"notification_consumer/internal/entity"
)

func captureStdout(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	_ = w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	os.Stdout = old
	return buf.String()
}

func TestSendFunctions(t *testing.T) {
	msg := entity.Message{Content: "hello"}

	out := captureStdout(func() { SendEmail(msg) })
	if !strings.Contains(out, "sending email") {
		t.Fatalf("expected email output, got %q", out)
	}

	out = captureStdout(func() { SendSms(msg) })
	if !strings.Contains(out, "sending sms") {
		t.Fatalf("expected sms output, got %q", out)
	}

	out = captureStdout(func() { SendFcm(msg) })
	if !strings.Contains(out, "sending fcm") {
		t.Fatalf("expected fcm output, got %q", out)
	}
}
