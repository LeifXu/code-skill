package middleware

import (
	"time"

	"gin-layered-skeleton/logger"

	"github.com/gin-gonic/gin"
)

// AccessLog records request summaries.
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		logger.Info(c.Request.Context(), "http", "middleware", "AccessLog", "request completed",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
	}
}
