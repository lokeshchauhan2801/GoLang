package main

import (
	"log"
	"os"

	"github.com/lokeshchauhan2801/notes-api/internal/config"
	"github.com/lokeshchauhan2801/notes-api/internal/database"
	"github.com/lokeshchauhan2801/notes-api/internal/handler"
	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/repository"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Printf("config: %v", err)
		os.Exit(1)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	log.Println("connected to PostgreSQL")

	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrated users, notes and refresh_tokens tables")

	userRepo := repository.NewGormUserRepository(db)
	tokenRepo := repository.NewGormRefreshTokenRepository(db)
	noteRepo := repository.NewGormNoteRepository(db)

	r, err := handler.NewRouter(handler.RouterConfig{
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
		TrustedProxies:     cfg.TrustedProxies,
		GlobalRateLimit:    100,
		LoginRateLimit:     5,
		Logging:            true,
	}, handler.Services{
		Auth:  service.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret),
		Users: service.NewUserService(userRepo),
		Notes: service.NewNoteService(noteRepo),
	})
	if err != nil {
		log.Fatalf("router: %v", err)
	}

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
