package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/config"
	"github.com/lokeshchauhan2801/notes-api/internal/database"
	"github.com/lokeshchauhan2801/notes-api/internal/handler"
	"github.com/lokeshchauhan2801/notes-api/internal/middleware"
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

	repo := repository.NewGormNoteRepository(db)
	svc := service.NewNoteService(repo)
	notes := handler.NewNoteHandler(svc)

	userRepo := repository.NewGormUserRepository(db)
	tokenRepo := repository.NewGormRefreshTokenRepository(db)
	authSvc := service.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret)
	userSvc := service.NewUserService(userRepo)
	auth := handler.NewAuthHandler(authSvc, userSvc)

	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("trusted proxies: %v", err)
	}
	r.Use(
		gin.Logger(),
		middleware.Recovery(),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.ErrorHandler(),
		middleware.RateLimit(100, time.Minute), // per IP, all routes
	)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	// Temporary route to prove the custom recovery; remove before production.
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})
	v1 := r.Group("/api/v1")
	protected := v1.Group("", middleware.AuthRequired(authSvc))
	admin := protected.Group("/admin", middleware.RequireRole(service.RoleAdmin))

	auth.RegisterRoutes(v1, protected, middleware.RateLimit(5, time.Minute))
	notes.RegisterRoutes(protected)
	auth.RegisterAdminRoutes(admin)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
