package router

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/pulsewatch/backend/internal/config"
	"github.com/pulsewatch/backend/internal/handlers"
	"github.com/pulsewatch/backend/internal/middleware"
	"gorm.io/gorm"
)

func New(db *gorm.DB, cfg *config.Config) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// X-Forwarded-For is believed only from the proxies in TRUSTED_PROXIES, so clients
	// cannot fake their IP. The rate limits below count by that IP.
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		panic("trusted proxies: " + err.Error()) // config.Load has already validated them
	}
	r.Use(gin.Recovery(), gin.Logger())
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.CORSOrigin},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	h := handlers.New(db, cfg)

	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(ctx) != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", middleware.RateLimit(5, time.Hour), h.Register)
		v1.POST("/auth/login", middleware.RateLimit(10, 15*time.Minute), h.Login)
		v1.POST("/auth/verify", middleware.RateLimit(20, time.Hour), h.VerifyEmail)
		v1.POST("/auth/password/forgot", middleware.RateLimit(5, time.Hour), h.ForgotPassword)
		v1.POST("/auth/password/reset", middleware.RateLimit(10, time.Hour), h.ResetPassword)

		v1.GET("/status/:slug", middleware.RateLimit(120, time.Minute), h.PublicStatus)
		v1.POST("/agent/metrics", h.AgentReport) // server token, not a user login

		authed := v1.Group("", middleware.Auth(cfg.JWTSecret, db))
		authed.GET("/me", h.Me)
		authed.POST("/auth/verify/send", middleware.RateLimit(3, time.Hour), h.SendVerification)
		authed.GET("/overview", h.Overview)
		authed.GET("/incidents", h.ListIncidents)
		authed.GET("/incidents/:id", h.GetIncident)
		authed.POST("/incidents/:id/updates", h.AddIncidentUpdate)

		authed.GET("/servers", h.ListServers)
		authed.POST("/servers", h.CreateServer)
		authed.GET("/servers/:id", h.GetServer)
		authed.DELETE("/servers/:id", h.DeleteServer)

		authed.PATCH("/me", h.UpdateProfile)
		authed.DELETE("/me", middleware.RateLimit(5, time.Hour), h.DeleteAccount)
		authed.POST("/me/password", middleware.RateLimit(5, time.Hour), h.ChangePassword)
		authed.GET("/notifications", h.GetNotifications)
		authed.PUT("/notifications", h.SetNotifications)
		authed.GET("/api-keys", h.ListKeys)
		authed.POST("/api-keys", h.CreateKey)
		authed.DELETE("/api-keys/:id", h.DeleteKey)
		authed.GET("/status-pages", h.ListPages)
		authed.POST("/status-pages", h.CreatePage)
		authed.DELETE("/status-pages/:id", h.DeletePage)

		mon := authed.Group("/monitors")
		mon.GET("", h.ListMonitors)
		mon.POST("", h.CreateMonitor)
		mon.GET("/:id", h.GetMonitor)
		mon.PUT("/:id", h.UpdateMonitor)
		mon.DELETE("/:id", h.DeleteMonitor)
		mon.PATCH("/:id/pause", h.PauseMonitor)
		mon.PATCH("/:id/resume", h.ResumeMonitor)
		mon.GET("/:id/results", h.MonitorResults)
		mon.GET("/:id/stats", h.MonitorStats)
		mon.GET("/:id/timeseries", h.MonitorTimeseries)
	}
	return r
}
