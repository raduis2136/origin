package middleware

import (
	"time"

	"radius/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func RequestLogger(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		c.Next()
		log.Info("http request", zap.Int("status", c.Writer.Status()), zap.String("method", c.Request.Method), zap.String("path", path), zap.String("query", query), zap.String("ip", c.ClientIP()), zap.String("user_agent", c.Request.UserAgent()), zap.Duration("latency", time.Since(start)), zap.String("errors", c.Errors.String()))
	}
}

func Recovery(log *logger.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Logger.Error("panic recovered", zap.Any("error", recovered))
		c.AbortWithStatus(500)
	})
}
