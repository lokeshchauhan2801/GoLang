package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/middleware"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"github.com/lokeshchauhan2801/notes-api/pkg/response"
)

type NoteHandler struct {
	svc *service.NoteService
}

func NewNoteHandler(svc *service.NoteService) *NoteHandler {
	return &NoteHandler{svc: svc}
}

// RegisterRoutes adds the note routes to the given group, which must use
// middleware.AuthRequired.
func (h *NoteHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.GET("/notes", h.list)
	g.GET("/notes/:id", h.get)
	g.POST("/notes", h.create)
	g.PUT("/notes/:id", h.update)
	g.DELETE("/notes/:id", h.delete)
}

// Handlers never write error responses themselves: they call c.Error and
// return, and middleware.ErrorHandler writes the response.

func (h *NoteHandler) list(c *gin.Context) {
	notes, err := h.svc.List(c.Request.Context(), middleware.Actor(c), c.Query("search"), c.Query("sort"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]NoteResponse, 0, len(notes))
	for _, n := range notes {
		out = append(out, toResponse(n))
	}
	c.JSON(http.StatusOK, out)
}

func (h *NoteHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	n, err := h.svc.Get(c.Request.Context(), middleware.Actor(c), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toResponse(n))
}

func (h *NoteHandler) create(c *gin.Context) {
	var req NoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(response.FromBindError(err))
		return
	}
	n, err := h.svc.Create(c.Request.Context(), middleware.Actor(c), req.toModel())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toResponse(n))
}

func (h *NoteHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req NoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(response.FromBindError(err))
		return
	}
	n, err := h.svc.Update(c.Request.Context(), middleware.Actor(c), id, req.toModel())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toResponse(n))
}

func (h *NoteHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), middleware.Actor(c), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 0)
	if err != nil || id == 0 {
		_ = c.Error(response.BadRequest("invalid_id", "id must be a positive integer"))
		return 0, false
	}
	return uint(id), true
}
