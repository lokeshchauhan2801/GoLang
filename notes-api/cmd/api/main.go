package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/config"
	"github.com/lokeshchauhan2801/notes-api/internal/database"
	"github.com/lokeshchauhan2801/notes-api/internal/handler"
	"github.com/lokeshchauhan2801/notes-api/internal/logger"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/repository"
	"github.com/lokeshchauhan2801/notes-api/internal/server"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

func main() {
	cfg, err := config.Load()
	if err != nil {
		// The real logger needs the config, so report config errors with a
		// default production logger.
		zap.Must(zap.NewProduction()).Fatal("invalid config", zap.Error(err))
	}

	log, err := logger.New(cfg.AppEnv, cfg.LogLevel)
	if err != nil {
		zap.Must(zap.NewProduction()).Fatal("create logger", zap.Error(err))
	}
	defer func() { _ = log.Sync() }()

	if err := run(cfg, log); err != nil {
		log.Fatal("server stopped", zap.Error(err))
	}
}

func run(cfg config.Config, log *zap.Logger) error {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	log.Info("connected to PostgreSQL")

	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		return err
	}
	log.Info("migrated tables", zap.Strings("tables", []string{"users", "notes", "refresh_tokens"}))

	userRepo := repository.NewGormUserRepository(db)
	tokenRepo := repository.NewGormRefreshTokenRepository(db)
	noteRepo := repository.NewGormNoteRepository(db)

	r, err := handler.NewRouter(handler.RouterConfig{
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
		TrustedProxies:     cfg.TrustedProxies,
		GlobalRateLimit:    100,
		LoginRateLimit:     5,
		Logger:             log,
		Ready:              sqlDB.PingContext,
		SlowDelay:          5 * time.Second,
	}, handler.Services{
		Auth:  service.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret),
		Users: service.NewUserService(userRepo),
		Notes: service.NewNoteService(noteRepo),
	})
	if err != nil {
		return err
	}

	// Ctrl+C (SIGINT) or SIGTERM from the platform cancels ctx.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := server.New(":"+cfg.Port, r)
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	return server.Run(ctx, srv, ln, log, shutdownTimeout)
}
