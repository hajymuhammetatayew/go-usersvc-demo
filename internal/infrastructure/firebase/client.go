package firebase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Client struct {
	serverKey string
	topic     string
	endpoint  string
}

type Message struct {
	To           string            `json:"to,omitempty"`
	Topic        string            `json:"topic,omitempty"`
	Notification Notification      `json:"notification,omitempty"`
	Data         map[string]string `json:"data,omitempty"`
}

type Notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func NewClient() *Client {
	return &Client{
		serverKey: os.Getenv("FIREBASE_SERVER_KEY"),
		topic:     os.Getenv("FIREBASE_TOPIC"),
		endpoint:  "https://fcm.googleapis.com/fcm/send",
	}
}

func (c *Client) Send(ctx context.Context, payload map[string]any) error {
	if c.serverKey == "" {
		return fmt.Errorf("firebase server key is not configured")
	}

	message, err := c.buildMessage(payload)
	if err != nil {
		return err
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal firebase payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create firebase request: %w", err)
	}
	req.Header.Set("Authorization", "key="+c.serverKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send firebase request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("firebase request failed with status: %s", resp.Status)
	}
	return nil
}

func (c *Client) buildMessage(payload map[string]any) (Message, error) {
	email, _ := payload["email"].(string)
	if email == "" {
		email = "yeni kullanıcı"
	}

	message := Message{
		Notification: Notification{
			Title: "Yeni kullanıcı oluşturuldu",
			Body:  email,
		},
		Data: map[string]string{
			"event": "user.created",
			"email": email,
		},
	}

	if c.topic != "" {
		message.To = ""
		message.Topic = c.topic
	} else {
		message.To = "/topics/default"
	}

	return message, nil
}
