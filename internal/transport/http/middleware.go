package http

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"go-usersvc-demo/internal/auth"

	"github.com/gin-gonic/gin"
)

type contextKey string

const userIDContextKey contextKey = "userID"

func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("[%s] %s %s %d %s %s\n",
			param.TimeStamp.Format(time.RFC822),
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
			param.ClientIP,
		)
	})
}

func NewAuthMiddleware(tokenManager *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Printf("[AUTH] authentication failed: missing header")
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			log.Printf("[AUTH] authentication failed: malformed header")
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		userID, err := tokenManager.ValidateAccessToken(parts[1])
		if err != nil {
			log.Printf("[AUTH] authentication failed: invalid token")
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}

		ctx := ContextWithUserID(c.Request.Context(), userID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDContextKey).(int64)
	return userID, ok
}
func ContextWithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}
