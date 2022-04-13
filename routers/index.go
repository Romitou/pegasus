package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Index handles the root landing page and service status.
func Index(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"Version": "1.0.0",
		"Status":  "operational",
	})
}

// HealthCheck provides a lightweight JSON health probe for containers and monitoring.
func HealthCheck(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "pegasus",
	})
}
