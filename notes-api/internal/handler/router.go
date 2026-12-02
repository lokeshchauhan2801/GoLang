package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lokeshchauhan2801/notes-api/internal/middleware"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"go.uber.org/zap"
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

	// Logger receives request and error logs; nil means no logging.
	Logger *zap.Logger
	// Ready reports whether dependencies (the database) are reachable;
	// /readyz returns 503 when it fails. nil means always ready.
	Ready func(ctx context.Context) error
	// SlowDelay is how long the temporary GET /slow endpoint takes.
	SlowDelay time.Duration
}

// NewRouter builds the whole HTTP API: middleware, public, protected and
// admin routes. main and the tests both use it, so tests see the real wiring.
func NewRouter(cfg RouterConfig, s Services) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	log := cfg.Logger
	if log == nil {
		log = zap.NewNop()
	}
	// RequestID must come before RequestLogger so every log line has the ID.
	r.Use(
		middleware.RequestID(),
		middleware.RequestLogger(log),
		middleware.Recovery(log),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORSAllowedOrigins),
		middleware.ErrorHandler(log),
		middleware.RateLimit(cfg.GlobalRateLimit, time.Minute),
	)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// Liveness: the process is up. Never checks dependencies, so a database
	// outage does not make the platform restart a healthy container.
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	// Readiness: the app can serve traffic, i.e. the database answers.
	r.GET("/readyz", func(c *gin.Context) {
		if cfg.Ready != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := cfg.Ready(ctx); err != nil {
				log.Warn("not ready", zap.String("request_id", middleware.GetRequestID(c)), zap.Error(err))
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// Temporary route to prove the custom recovery; remove before production.
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})
	// Temporary route to prove graceful shutdown; remove before production.
	r.GET("/slow", func(c *gin.Context) {
		log.Info("slow request started", zap.String("request_id", middleware.GetRequestID(c)))
		select {
		case <-time.After(cfg.SlowDelay):
			log.Info("slow request finished", zap.String("request_id", middleware.GetRequestID(c)))
			c.JSON(http.StatusOK, gin.H{"message": "done"})
		case <-c.Request.Context().Done():
			log.Warn("slow request cancelled", zap.String("request_id", middleware.GetRequestID(c)))
		}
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
