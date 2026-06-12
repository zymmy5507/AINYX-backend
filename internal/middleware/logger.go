package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	appLogger "github.com/varun/ainyx-backend/internal/logger"
)

// RequestLogger logs the HTTP method, path, status code, and request duration
// for every incoming request using Uber Zap.
func RequestLogger() fiber.Handler {
	log := appLogger.Get()
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next() // process the request
		duration := time.Since(start)

		rid, _ := c.Locals("requestId").(string)

		log.Info("http request",
			zap.String("request_id", rid),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
			zap.String("ip", c.IP()),
		)
		return err
	}
}
