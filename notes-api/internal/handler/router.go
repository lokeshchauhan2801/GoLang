package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/middleware"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
)

// Services are the services the router needs.
type Services struct {
	Auth  *service.AuthService
	Users *service.UserService
	Notes *service.NoteService
}

// RouterConfig holds the HTTP settings.
type RouterConfig struct {
	CORSAllowedOrigins []string
	TrustedProxies     []string
	GlobalRateLimit    int // requests per minute per IP on every route
	LoginRateLimit     int // requests per minute per IP on POST /auth/login
	Logging            bool
}

// NewRouter builds the whole HTTP API: middleware, public, protected and
// admin routes. main and the tests both use it, so tests see the real wiring.
func NewRouter(cfg RouterConfig, s Services) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	if cfg.Logging {
		r.Use(gin.Logger())
	}
	r.Use(
		middleware.Recovery(),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.ErrorHandler(),
		middleware.RateLimit(cfg.GlobalRateLimit, time.Minute),
	)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	// Temporary route to prove the custom recovery; remove before production.
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	v1 := r.Group("/api/v1")
	protected := v1.Group("", middleware.AuthRequired(s.Auth))
	admin := protected.Group("/admin", middleware.RequireRole(service.RoleAdmin))

	auth := NewAuthHandler(s.Auth, s.Users)
	auth.RegisterRoutes(v1, protected, middleware.RateLimit(cfg.LoginRateLimit, time.Minute))
	auth.RegisterAdminRoutes(admin)
	NewNoteHandler(s.Notes).RegisterRoutes(protected)

	return r, nil
}
