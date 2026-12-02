package main

import (
	"log"
	"net/http"
	"os"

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

	if err := db.AutoMigrate(&model.Note{}, &model.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrated notes and users tables")

	repo := repository.NewGormNoteRepository(db)
	svc := service.NewNoteService(repo)
	notes := handler.NewNoteHandler(svc)

	userRepo := repository.NewGormUserRepository(db)
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	auth := handler.NewAuthHandler(authSvc)

	r := gin.New()
	r.Use(gin.Logger(), middleware.Recovery(), middleware.ErrorHandler())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	// Temporary route to prove the custom recovery; remove before production.
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})
	v1 := r.Group("/api/v1")
	notes.RegisterRoutes(v1)
	auth.RegisterRoutes(v1)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
