package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/romitou/pegasus/routers"
	"github.com/romitou/pegasus/routers/oauth"
)

// SetupRouter initializes the Gin engine with routes, templates and static assets.
func SetupRouter() *gin.Engine {
	engine := gin.Default()

	engine.LoadHTMLGlob("templates/*")
	engine.Static("/assets", "./assets")

	// System & Discovery
	engine.GET("/", routers.Index)
	engine.GET("/health", routers.HealthCheck)

	// OAuth 2.0 Core Endpoints
	engine.GET("/oauth/authorize", oauth.Authorize)
	engine.POST("/oauth/authorize", oauth.Authorize)
	engine.POST("/oauth/token", oauth.Token)

	// User Resource API
	engine.GET("/api/core/me", oauth.Me)

	// 404 Fallback
	engine.NoRoute(func(ctx *gin.Context) {
		if ctx.Request.Header.Get("Accept") == "application/json" {
			ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		routers.Index(ctx)
	})

	return engine
}

func main() {
	// Attempt to load .env; do not crash if not found in production/container environments
	if err := godotenv.Load(); err != nil {
		log.Println("Notice: No .env file loaded, relying on system environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	engine := SetupRouter()

	log.Printf("Starting Pegasus OAuth 2.0 server on :%s ...", port)
	if err := engine.Run(":" + port); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
