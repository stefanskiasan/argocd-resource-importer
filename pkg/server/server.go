package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stefanskiasan/argocd-resource-importer/pkg/discovery"
)

type DiscoveryRequest struct {
	Namespace string `json:"namespace"`
	OutputDir string `json:"outputDir"`
}

type DiscoveryResponse struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Errors  []string `json:"errors,omitempty"`
}

// Start initializes and starts the web server
func Start(port int) error {
	router := gin.Default()

	// Serve static files (Web UI)
	router.Static("/static", "/app/web")
	router.StaticFile("/", "/app/web/index.html")

	// API Routes
	api := router.Group("/api")
	{
		api.POST("/discover", handleDiscover)
		api.GET("/health", handleHealth)
	}

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("🚀 Starting Resource Importer Web UI on http://localhost%s\n", addr)
	return router.Run(addr)
}

func handleDiscover(c *gin.Context) {
	var req DiscoveryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, DiscoveryResponse{
			Success: false,
			Message: "Invalid request",
			Errors:  []string{err.Error()},
		})
		return
	}

	// Set defaults
	if req.OutputDir == "" {
		req.OutputDir = "./output"
	}

	// Run discovery
	if err := discovery.DiscoverResources(req.Namespace, req.OutputDir); err != nil {
		c.JSON(http.StatusInternalServerError, DiscoveryResponse{
			Success: false,
			Message: "Discovery failed",
			Errors:  []string{err.Error()},
		})
		return
	}

	c.JSON(http.StatusOK, DiscoveryResponse{
		Success: true,
		Message: "Discovery completed successfully",
	})
}

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"version": "1.0.0",
	})
}
