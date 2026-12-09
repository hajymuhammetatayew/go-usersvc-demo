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

func TestBuildMessage_UsesFallbackEmailWhenMissingOrEmpty(t *testing.T) {
	tests := []struct {
		name    string
		payload map[string]any
	}{
		{
			name: "missing email",
			payload: map[string]any{
				"event": "user.created",
			},
		},
		{
			name: "empty email",
			payload: map[string]any{
				"event": "user.created",
				"email": "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, err := (&Client{}).buildMessage(tt.payload)
			require.NoError(t, err)
			require.Equal(t, "yeni kullanıcı", message.Notification.Body)
			require.Equal(t, "yeni kullanıcı", message.Data["email"])
		})
	}
}
