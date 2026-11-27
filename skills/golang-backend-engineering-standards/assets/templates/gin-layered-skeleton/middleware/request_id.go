package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"gin-layered-skeleton/logger"

	"github.com/gin-gonic/gin"
)

// RequestID injects or propagates request id into context and response headers.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(logger.RequestIDHeader))
		if requestID == "" {
			requestID = newRequestID()
		}

		ctx := logger.WithRequestID(c.Request.Context(), requestID)
		c.Request = c.Request.WithContext(ctx)
		c.Set(logger.RequestIDKey, requestID)
		c.Writer.Header().Set(logger.RequestIDHeader, requestID)
		c.Next()
	}
}

func newRequestID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "request-id-unavailable"
	}
	return hex.EncodeToString(buf)
}
