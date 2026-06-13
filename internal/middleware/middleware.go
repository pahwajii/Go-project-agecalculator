package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/yourusername/age-calculator/internal/logger"
	"go.uber.org/zap"
)

const (
	RequestIDHeader = "X-Request-ID"
)

// RequestIDMiddleware injects a unique request ID in responses
func RequestIDMiddleware(c *fiber.Ctx) error {
	requestID := c.Get(RequestIDHeader)
	if requestID == "" {
		requestID = uuid.New().String()
	}

	c.Set(RequestIDHeader, requestID)
	c.Locals("requestId", requestID)

	return c.Next()
}

// LoggingMiddleware logs request duration and details
func LoggingMiddleware(c *fiber.Ctx) error {
	start := time.Now()
	requestID := c.Locals("requestId").(string)

	// Log incoming request
	logger.Info("incoming request",
		zap.String("requestId", requestID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.String("remote_ip", c.IP()),
	)

	// Process request
	err := c.Next()

	// Log response
	duration := time.Since(start)
	logger.Info("request completed",
		zap.String("requestId", requestID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Int("status", c.Response().StatusCode()),
		zap.String("duration", duration.String()),
	)

	return err
}

// RecoveryMiddleware recovers from panics
func RecoveryMiddleware(c *fiber.Ctx) error {
	defer func() {
		if err := recover(); err != nil {
			requestID := c.Locals("requestId").(string)
			logger.Error("panic recovered",
				zap.String("requestId", requestID),
				zap.Any("error", err),
			)
			c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"code":    "INTERNAL_ERROR",
				"message": "Internal server error",
			})
		}
	}()

	return c.Next()
}
