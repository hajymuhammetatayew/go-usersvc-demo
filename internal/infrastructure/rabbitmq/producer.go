package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go-usersvc-demo/internal/domain"
	"go-usersvc-demo/internal/pkg/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	queue    string
	exchange string
}

func NewProducer(url, exchange, queue string) (*Producer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}

	if err := channel.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("declare exchange: %w", err)
	}

	if _, err := channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("declare queue: %w", err)
	}

	if err := channel.QueueBind(queue, "user.created", exchange, false, nil); err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("bind queue: %w", err)
	}

	return &Producer{conn: conn, channel: channel, queue: queue, exchange: exchange}, nil
}

func (p *Producer) PublishUserCreated(ctx context.Context, user *domain.User) error {
	payload, err := json.Marshal(map[string]any{
		"event":      "user.created",
		"user_id":    user.ID,
		"email":      user.Email,
		"name":       user.Name,
		"created_at": user.CreatedAt.Format(time.RFC3339),
	})
	if err != nil {
		return fmt.Errorf("marshal notification payload: %w", err)
	}

	if err := p.channel.PublishWithContext(ctx,
		p.exchange,
		"user.created",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        payload,
			Timestamp:   time.Now(),
		},
	); err != nil {
		return fmt.Errorf("publish notification: %w", err)
	}

	logger.Get().Info("rabbitmq notification published",
		"event", "user.created",
		"user_id", user.ID,
		"email", user.Email,
	)
	return nil
}

func (p *Producer) Close() error {
	var err error
	if p.channel != nil {
		err = p.channel.Close()
	}
	if p.conn != nil {
		if closeErr := p.conn.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	return err
}
