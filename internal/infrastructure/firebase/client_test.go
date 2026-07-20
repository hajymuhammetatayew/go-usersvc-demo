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
	require.Equal(t, "/topics/users", message.To)
	require.Equal(t, "Yeni kullanıcı oluşturuldu", message.Notification.Title)
	require.Equal(t, "jane@example.com", message.Notification.Body)
}
