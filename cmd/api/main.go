package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/dchanda29/evntly-be/internal/auth"
	"github.com/dchanda29/evntly-be/internal/config"
	"github.com/dchanda29/evntly-be/internal/database"
	"github.com/dchanda29/evntly-be/internal/events"
	"github.com/dchanda29/evntly-be/internal/middleware"
	"github.com/dchanda29/evntly-be/internal/vendors"
	"github.com/dchanda29/evntly-be/pkg/response"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/health", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "service": "evntly-be"})
	})

	api := router.Group("/api/v1")

	authHandler := auth.NewHandler(db, cfg)
	authMiddleware := middleware.Auth(cfg.JWTSecret)
	eventHandler := events.NewHandler(db)
	vendorHandler := vendors.NewHandler(db)

	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.GET("/auth/me", authMiddleware, authHandler.Me)

	protected := api.Group("")
	protected.Use(authMiddleware)
	protected.POST("/events", eventHandler.Create)
	protected.GET("/events", eventHandler.List)
	protected.GET("/events/:id", eventHandler.Get)
	protected.PATCH("/events/:id", eventHandler.Update)
	protected.DELETE("/events/:id", eventHandler.Delete)
	protected.POST("/events/:id/generate/plan", eventHandler.GenerateAll)
	protected.POST("/events/:id/generate/budget", eventHandler.GenerateAll)
	protected.POST("/events/:id/generate/invites", eventHandler.GenerateAll)
	protected.POST("/events/:id/generate/workflow", eventHandler.GenerateAll)
	protected.POST("/events/:id/generate/all", eventHandler.GenerateAll)

	protected.POST("/vendors", vendorHandler.Create)
	protected.GET("/vendor/leads", vendorHandler.MyLeads)

	api.GET("/vendors", vendorHandler.List)
	api.GET("/vendors/compare", vendorHandler.Compare)
	api.GET("/vendors/:id", vendorHandler.Get)

	admin := api.Group("/admin")
	admin.Use(authMiddleware, middleware.RequireRole("ADMIN"))
	admin.GET("/overview", func(c *gin.Context) {
		response.OK(c, gin.H{
			"users":   0,
			"events":  0,
			"vendors": 0,
			"revenue": 0,
		})
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Evntly backend listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
