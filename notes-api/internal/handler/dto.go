package handler

import (
	"time"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
)

// NoteRequest is the body for creating or updating a note.
type NoteRequest struct {
	Title    string `json:"title" binding:"required,min=2,max=200"`
	Content  string `json:"content" binding:"max=10000"`
	Priority string `json:"priority" binding:"omitempty,oneof=low medium high"`
}

func (r NoteRequest) toModel() model.Note {
	return model.Note{Title: r.Title, Content: r.Content, Priority: r.Priority}
}

// NoteResponse is what clients see; it hides GORM's internal fields.
type NoteResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Priority  string    `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResponse(n model.Note) NoteResponse {
	return NoteResponse{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Priority:  n.Priority,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
}
