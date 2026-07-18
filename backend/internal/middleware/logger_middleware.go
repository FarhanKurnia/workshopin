package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/pkg/logger"
)

// LoggerMiddleware returns a Gin middleware that logs each request's method,
// path, status code, and latency using the global structured logger.
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method

		fields := []interface{}{
			"status", status,
			"method", method,
			"path", path,
			"latency", latency.String(),
			"client_ip", c.ClientIP(),
		}

		if query != "" {
			fields = append(fields, "query", query)
		}

		if len(c.Errors) > 0 {
			fields = append(fields, "errors", c.Errors.String())
		}

		if status >= 500 {
			logger.Log.Errorw("request completed with server error", fields...)
		} else if status >= 400 {
			logger.Log.Warnw("request completed with client error", fields...)
		} else {
			logger.Log.Infow("request completed", fields...)
		}
	}
}
