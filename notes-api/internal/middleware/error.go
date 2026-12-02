package middleware

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"github.com/lokeshchauhan2801/notes-api/pkg/response"
)

// ErrorHandler writes the response for the last error a handler added with
// c.Error. It is the only place that turns errors into status codes.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		err := c.Errors.Last().Err

		var appErr *response.AppError
		switch {
		case errors.As(err, &appErr):
			c.JSON(appErr.Status, appErr.Response())
		case errors.Is(err, service.ErrNotFound):
			c.JSON(http.StatusNotFound, response.New("not_found", err.Error(), nil))
		default:
			log.Printf("internal error: %v", err)
			c.JSON(http.StatusInternalServerError, response.New("internal_error", "internal server error", nil))
		}
	}
}

// Recovery turns a panic into the standard 500 response, without a stack
// trace in the body, and keeps the server running.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.Printf("panic recovered: %v", recovered)
		c.AbortWithStatusJSON(http.StatusInternalServerError,
			response.New("internal_error", "internal server error", nil))
	})
}
