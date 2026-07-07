package usecase

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct {
	errorToReturn error
}

func (f *fakeRepo) ConsumeMessagesSms(ctx context.Context, serviceName string) error {
	return f.errorToReturn
}

func (f *fakeRepo) ConsumeMessagesFcm(ctx context.Context, serviceName string) error {
	return f.errorToReturn
}

func (f *fakeRepo) ConsumeMessagesEmail(ctx context.Context, serviceName string) error {
	return f.errorToReturn
}

func TestMessageUseCase_Forwarding(t *testing.T) {
	fake := &fakeRepo{errorToReturn: nil}
	useCase := NewMessageUseCase(fake)

	if err := useCase.ConsumeMessagesSms(context.Background(), "SMS"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := useCase.ConsumeMessagesFcm(context.Background(), "FCM"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := useCase.ConsumeMessagesEmail(context.Background(), "EMAIL"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestMessageUseCase_ErrorPropagation(t *testing.T) {
	fake := &fakeRepo{errorToReturn: errors.New("failed")}
	useCase := NewMessageUseCase(fake)

	if err := useCase.ConsumeMessagesSms(context.Background(), "SMS"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
