package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestID injects a unique X-Request-ID header into every response.
// If the client already sends one, it is echoed back unchanged; otherwise a
// new UUID v4 is generated. Downstream handlers can read it via
// c.Locals("requestId").
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		rid := c.Get("X-Request-ID")
		if rid == "" {
			rid = uuid.New().String()
		}
		c.Locals("requestId", rid)
		c.Set("X-Request-ID", rid)
		return c.Next()
	}
}
