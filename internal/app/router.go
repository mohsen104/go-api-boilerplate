package app

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"fmt"
	"net/http"
	"time"

	"github.com/yourorg/my-app/internal/platform/middleware"
	"github.com/yourorg/my-app/internal/platform/observability/metrics"
	"github.com/yourorg/my-app/pkg/response"
)

// NewRouter builds the Gin engine, registers global middleware in order,
// and mounts all feature routes via the composition container.
func NewRouter(a *App) *gin.Engine {
	if a.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	initializeNotifications(a)
	reg := prometheus.NewRegistry()
	if a.Notifications != nil {
		a.Notifications.Metrics.Register(reg)
	}

	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(
			collectors.ProcessCollectorOpts{},
		),
	)

	metrics := metrics.New(reg)

	engine := gin.New()
	engine.HandleMethodNotAllowed = true
	_ = engine.SetTrustedProxies(a.Config.HTTP.TrustedProxies) // Do not trust arbitrary forwarded IP headers.

	// Instrument the whole chain, including early 429/403 aborts and recovered panics.
	engine.Use(metrics.HTTPMiddleware())
	engine.Use(
		middleware.RequestID(),
		middleware.Logger(a.Logger),
		middleware.Recovery(a.Logger),
		middleware.SecureHeaders(),
		middleware.CORS(a.Config.CORS),
		middleware.CrossOriginProtection(a.Config.CORS.AllowedOrigins),
		middleware.BodyLimit(a.Config.HTTP.MaxBodyBytes),
		middleware.TimeoutByRoute(a.Config.HTTP.RequestTimeout, map[string]time.Duration{fmt.Sprintf("GET /api/%s/notifications/stream", a.Config.App.APIVersion): -1}),
		middleware.RateLimiter(a.Cache, a.Config.RateLimit),
	)

	engine.GET("/metrics", gin.WrapH(
		promhttp.HandlerFor(
			reg,
			promhttp.HandlerOpts{},
		),
	))

	engine.NoRoute(func(c *gin.Context) { c.JSON(http.StatusNotFound, response.Envelope{Message: "route not found"}) })
	engine.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, response.Envelope{Message: "method not allowed"})
	})
	registerRoutes(engine, a)

	return engine
}
