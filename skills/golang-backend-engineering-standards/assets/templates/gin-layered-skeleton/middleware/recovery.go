package middleware

import (
	"fmt"
	"runtime/debug"

	"gin-layered-skeleton/common/e"
	"gin-layered-skeleton/common/retcode"
	"gin-layered-skeleton/logger"

	"github.com/gin-gonic/gin"
)

// Recovery converts panics into unified error responses.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error(
					c.Request.Context(),
					"http",
					"middleware",
					"Recovery",
					"panic recovered",
					"http_method", c.Request.Method,
					"path", c.FullPath(),
					"panic_type", fmt.Sprintf("%T", recovered),
					"stack", string(debug.Stack()),
				)

				c.Abort()
				if !c.Writer.Written() {
					status, body := retcode.Failure(e.InternalServerError, "")
					c.JSON(status, body)
				}
			}
		}()

		c.Next()
	}
}
