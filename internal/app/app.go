// Package app Sinji...
package app

import (
	"log/slog"

	"revise/config"
	"revise/internal/auth"
	"revise/internal/banking"
	"revise/pkg/jwt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type App struct {
	cfg      *config.Config
	fiberApp *fiber.App
	db       *sqlx.DB
}

func New(cfg *config.Config) *App {
	db, err := sqlx.Connect("postgres", cfg.PostgresDSN())
	if err != nil {
		slog.Error("[DB] Failed to connect to database (x-x)", "err", err)
		panic(err)
	}

	f := fiber.New(fiber.Config{
		AppName: "Revise Fintech v1.0.0",
	})

	f.Use(logger.New())

	tokenService := jwt.NewTokenService(cfg.JWT.Secret)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, tokenService, cfg.JWT.TTL)
	authHandler := auth.NewHandler(authService)

	bankRepo := banking.NewBankingRepository(db)
	bankService := banking.NewService(bankRepo)
	bankHandler := banking.NewHandler(bankService)

	auth.RegisterRoutes(f, authHandler)
	banking.RegisterRoutes(f, bankHandler, tokenService)

	return &App{
		cfg:      cfg,
		fiberApp: f,
		db:       db,
	}
}

func (a *App) Run() error {
	slog.Info("server is starting...", "port", a.cfg.HTTPServer.Port)
	return a.fiberApp.Listen(":" + a.cfg.HTTPServer.Port)
}

func (a *App) Stop() error {
	if err := a.fiberApp.Shutdown(); err != nil {
		slog.Warn("Shutting down...")
	}

	slog.Info("Shutting down db connection...")
	return a.db.Close()
}
