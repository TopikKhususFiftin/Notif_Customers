package usecase

import (
	"context"
)

type MessageRepository interface {
	ConsumeMessagesSms(ctx context.Context, serviceName string) error
	ConsumeMessagesFcm(ctx context.Context, serviceName string) error
	ConsumeMessagesEmail(ctx context.Context, serviceName string) error
}

type MessageUseCase struct {
	repo MessageRepository
}

func NewMessageUseCase(repo MessageRepository) *MessageUseCase {
	return &MessageUseCase{repo: repo}
}

func (u *MessageUseCase) ConsumeMessagesSms(ctx context.Context, serviceName string) error {
	return u.repo.ConsumeMessagesSms(ctx, serviceName)
}

func (u *MessageUseCase) ConsumeMessagesFcm(ctx context.Context, serviceName string) error {
	return u.repo.ConsumeMessagesFcm(ctx, serviceName)
}

func (u *MessageUseCase) ConsumeMessagesEmail(ctx context.Context, serviceName string) error {
	return u.repo.ConsumeMessagesEmail(ctx, serviceName)
}
