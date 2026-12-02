package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/bookstore-api/internal/database"
	"github.com/lokeshchauhan2801/bookstore-api/internal/handler"
	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
	"github.com/lokeshchauhan2801/bookstore-api/internal/repository"
	"github.com/lokeshchauhan2801/bookstore-api/internal/service"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	log.Println("connected to PostgreSQL")

	if err := db.AutoMigrate(&model.Author{}, &model.Book{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	authorRepo := repository.NewGormAuthorRepository(db)
	bookRepo := repository.NewGormBookRepository(db)

	authorSvc := service.NewAuthorService(authorRepo)
	bookSvc := service.NewBookService(bookRepo, authorRepo)

	authors := handler.NewAuthorHandler(authorSvc)
	books := handler.NewBookHandler(bookSvc)

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	v1 := r.Group("/api/v1")
	v1.Use(handler.RequestTimer())
	books.RegisterRoutes(v1)
	authors.RegisterRoutes(v1)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
