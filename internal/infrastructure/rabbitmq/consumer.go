package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go-usersvc-demo/internal/infrastructure/firebase"
	"go-usersvc-demo/internal/pkg/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	queue    string
	exchange string
	firebase *firebase.Client
}

func NewConsumer(url, exchange, queue string) (*Consumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		return nil, closeAfterSetupError(conn, nil, "open channel", err)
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
		return nil, closeAfterSetupError(conn, channel, "declare exchange", err)
	}

	if _, err := channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return nil, closeAfterSetupError(conn, channel, "declare queue", err)
	}

	if err := channel.QueueBind(queue, "user.created", exchange, false, nil); err != nil {
		return nil, closeAfterSetupError(conn, channel, "bind queue", err)
	}

	if err := channel.Qos(1, 0, false); err != nil {
		return nil, closeAfterSetupError(conn, channel, "set qos", err)
	}

	return &Consumer{conn: conn, channel: channel, queue: queue, exchange: exchange, firebase: firebase.NewClient()}, nil
}

func closeAfterSetupError(conn *amqp.Connection, channel *amqp.Channel, operation string, cause error) error {
	setupErr := fmt.Errorf("%s: %w", operation, cause)
	var cleanupErr error
	if channel != nil {
		if err := channel.Close(); err != nil {
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("close rabbitmq channel: %w", err))
		}
	}
	if err := conn.Close(); err != nil {
		cleanupErr = errors.Join(cleanupErr, fmt.Errorf("close rabbitmq connection: %w", err))
	}
	return errors.Join(setupErr, cleanupErr)
}

func (c *Consumer) Start(ctx context.Context) error {
	messages, err := c.channel.Consume(
		c.queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("start consuming: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-messages:
			if !ok {
				return nil
			}
			if err := c.handleMessage(msg); err != nil {
				logger.Get().Error("rabbitmq message handling failed", "error", err)
			}
			if ackErr := msg.Ack(false); ackErr != nil {
				logger.Get().Error("rabbitmq ack failed", "error", ackErr)
			}
		}
	}
}

func (c *Consumer) handleMessage(msg amqp.Delivery) error {
	var payload map[string]any
	if err := json.Unmarshal(msg.Body, &payload); err != nil {
		return fmt.Errorf("decode message: %w", err)
	}

	logger.Get().Info("rabbitmq notification consumed",
		"event", payload["event"],
		"user_id", payload["user_id"],
		"email", payload["email"],
	)

	if c.firebase != nil {
		if err := c.firebase.Send(context.Background(), payload); err != nil {
			logger.Get().Warn("firebase push failed", "error", err)
		}
	}

	return nil
}

func (c *Consumer) Close() error {
	var err error
	if c.channel != nil {
		err = c.channel.Close()
	}
	if c.conn != nil {
		if closeErr := c.conn.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	return err
}
