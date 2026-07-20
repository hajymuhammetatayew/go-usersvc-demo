package service

import (
	"context"
	"fmt"

	"go-usersvc-demo/internal/domain"
)

type RabbitMQNotificationPublisher interface {
	PublishUserCreated(ctx context.Context, user *domain.User) error
}

type NotificationService struct {
	publisher RabbitMQNotificationPublisher
}

func NewNotificationService(publisher RabbitMQNotificationPublisher) *NotificationService {
	return &NotificationService{publisher: publisher}
}

func (s *NotificationService) SendUserCreated(ctx context.Context, user *domain.User) error {
	if s.publisher == nil {
		return fmt.Errorf("notification publisher is not configured")
	}
	return s.publisher.PublishUserCreated(ctx, user)
}
