package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/varun/ainyx-backend/internal/handler"
	"github.com/varun/ainyx-backend/internal/middleware"
)

// Register wires all application routes onto the Fiber app.
// Global middleware (RequestID, RequestLogger) is applied first so every
// route benefits from tracing and duration logging automatically.
func Register(app *fiber.App, userHandler *handler.UserHandler) {
	// Global middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())

	// Health-check – useful for Docker / Kubernetes liveness probes
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Users resource
	users := app.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}
