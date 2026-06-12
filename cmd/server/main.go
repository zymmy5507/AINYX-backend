package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq" // PostgreSQL driver – blank import registers it with database/sql

	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/varun/ainyx-backend/config"
	"github.com/varun/ainyx-backend/internal/handler"
	appLogger "github.com/varun/ainyx-backend/internal/logger"
	"github.com/varun/ainyx-backend/internal/repository"
	"github.com/varun/ainyx-backend/internal/routes"
	"github.com/varun/ainyx-backend/internal/service"
)

func main() {
	// ── Logger ──────────────────────────────────────────────────────────────
	isDev := os.Getenv("APP_ENV") != "production"
	appLogger.Init(isDev)
	defer appLogger.Sync()
	log := appLogger.Get()

	// ── Config ──────────────────────────────────────────────────────────────
	cfg := config.Load()

	// ── Database ─────────────────────────────────────────────────────────────
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		log.Fatal("failed to open database connection", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("database unreachable", zap.Error(err), zap.String("dsn", cfg.DSN()))
	}
	log.Info("connected to database", zap.String("host", cfg.DBHost), zap.String("db", cfg.DBName))

	// ── Dependency graph ─────────────────────────────────────────────────────
	userRepo := repository.NewPostgresUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)

	// ── Fiber app ────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		// Return a clean JSON error instead of an HTML stack-trace on panics.
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var e *fiber.Error
			if ok := false; !ok {
				_ = e
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Recover from panics so the server stays up even if a handler crashes.
	app.Use(recover.New())

	routes.Register(app, userHandler)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Info("server starting", zap.String("addr", addr))
	if err := app.Listen(addr); err != nil {
		log.Fatal("server error", zap.Error(err))
	}
}
