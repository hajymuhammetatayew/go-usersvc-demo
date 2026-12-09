package firebase

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildMessage_UsesTopicWhenConfigured(t *testing.T) {
	client := &Client{topic: "users"}
	message, err := client.buildMessage(map[string]any{
		"event": "user.created",
		"email": "jane@example.com",
	})
	require.NoError(t, err)
	require.Equal(t, "users", message.Topic)
	require.Empty(t, message.To)
	require.Equal(t, "Yeni kullanıcı oluşturuldu", message.Notification.Title)
	require.Equal(t, "jane@example.com", message.Notification.Body)
}

func TestBuildMessage_UsesDefaultTopicWhenNotConfigured(t *testing.T) {
	client := &Client{}
	message, err := client.buildMessage(map[string]any{
		"event": "user.created",
		"email": "jane@example.com",
	})
	require.NoError(t, err)
	require.Equal(t, "/topics/default", message.To)
	require.Empty(t, message.Topic)
}
