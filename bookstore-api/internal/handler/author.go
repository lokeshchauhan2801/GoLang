package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
	"github.com/lokeshchauhan2801/bookstore-api/internal/service"
)

type AuthorHandler struct {
	svc *service.AuthorService
}

func NewAuthorHandler(svc *service.AuthorService) *AuthorHandler {
	return &AuthorHandler{svc: svc}
}

// RegisterRoutes adds the author routes to the given group.
func (h *AuthorHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("/authors", h.create)
	g.GET("/authors/:id", h.get)
}

func (h *AuthorHandler) create(c *gin.Context) {
	var a model.Author
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := h.svc.Create(c.Request.Context(), a)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *AuthorHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	a, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}
