package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/bookstore-api/internal/handler"
	"github.com/lokeshchauhan2801/bookstore-api/internal/repository"
	"github.com/lokeshchauhan2801/bookstore-api/internal/service"
)

func main() {
	repo := repository.NewMemoryBookRepository()
	svc := service.NewBookService(repo)
	books := handler.NewBookHandler(svc)

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	v1 := r.Group("/api/v1")
	v1.Use(handler.RequestTimer())
	books.RegisterRoutes(v1)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
