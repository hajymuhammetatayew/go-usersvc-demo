package http

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-usersvc-demo/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestNewAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokenManager := auth.NewManager("middleware-test-secret", time.Hour, time.Hour)
	validToken, err := tokenManager.GenerateAccessToken(42)
	require.NoError(t, err)

	tests := []struct {
		name          string
		header        string
		tokenText     string
		status        int
		failureReason string
	}{
		{
			name:          "missing header",
			tokenText:     "missing-header-token-sentinel",
			status:        http.StatusUnauthorized,
			failureReason: "missing header",
		},
		{
			name:          "malformed header",
			header:        "Basic malformed-token-sentinel",
			tokenText:     "malformed-token-sentinel",
			status:        http.StatusUnauthorized,
			failureReason: "malformed header",
		},
		{
			name:          "invalid token",
			header:        "Bearer invalid-token-sentinel",
			tokenText:     "invalid-token-sentinel",
			status:        http.StatusUnauthorized,
			failureReason: "invalid token",
		},
		{
			name:      "valid token",
			header:    "Bearer " + validToken,
			tokenText: validToken,
			status:    http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			previousWriter := log.Writer()
			var logOutput bytes.Buffer
			log.SetOutput(&logOutput)
			t.Cleanup(func() { log.SetOutput(previousWriter) })

			router := gin.New()
			router.Use(NewAuthMiddleware(tokenManager))
			router.GET("/protected", func(c *gin.Context) {
				if userID, ok := UserIDFromContext(c.Request.Context()); !ok || userID != 42 {
					t.Errorf("expected user ID 42 in request context, got (%d, %t)", userID, ok)
				}
				c.Status(http.StatusNoContent)
			})

			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			require.Equal(t, tt.status, response.Code)
			require.NotContains(t, response.Body.String(), tt.tokenText)
			require.NotContains(t, logOutput.String(), tt.tokenText)
			if tt.failureReason != "" {
				require.JSONEq(t, `{"error":"unauthorized"}`, response.Body.String())
				require.Contains(t, logOutput.String(), tt.failureReason)
				require.NotContains(t, logOutput.String(), "token validation")
			} else {
				require.Empty(t, logOutput.String())
				require.Empty(t, response.Body.String())
			}
		})
	}
}
