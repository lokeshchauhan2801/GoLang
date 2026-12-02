package service

import (
	"net/http"

	"github.com/lokeshchauhan2801/notes-api/pkg/response"
)

const RoleAdmin = "admin"

var (
	ErrUnauthorized = &response.AppError{
		Status: http.StatusUnauthorized, Code: "unauthorized", Message: "missing or invalid access token",
	}
	ErrForbidden = &response.AppError{
		Status: http.StatusForbidden, Code: "forbidden", Message: "you are not allowed to do this",
	}
)

// Actor is the authenticated caller, taken from a verified access token.
type Actor struct {
	UserID uint
	Role   string
}

func (a Actor) IsAdmin() bool { return a.Role == RoleAdmin }
