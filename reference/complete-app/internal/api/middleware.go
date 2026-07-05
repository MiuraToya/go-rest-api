package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

const requestIDContextKey = "requestID"

var requestCounter atomic.Uint64

func withRequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := fmt.Sprintf("req-%06d", requestCounter.Add(1))
		c.Set(requestIDContextKey, requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func withLogging(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startedAt := time.Now()
		c.Next()

		logger.InfoContext(
			c.Request.Context(),
			"request completed",
			"request_id", requestIDFromContext(c),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(startedAt).String(),
		)
	}
}

func withRecover(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.ErrorContext(
					c.Request.Context(),
					"request panicked",
					"request_id", requestIDFromContext(c),
					"panic", recovered,
					"panic_type", fmt.Sprintf("%T", recovered),
				)
				writeError(c, http.StatusInternalServerError, "internal_server_error", "internal server error")
				c.Abort()
			}
		}()
		c.Next()
	}
}

func requestIDFromContext(c *gin.Context) string {
	rawRequestID, ok := c.Get(requestIDContextKey)
	if !ok {
		return ""
	}

	requestID, _ := rawRequestID.(string)
	return requestID
}
