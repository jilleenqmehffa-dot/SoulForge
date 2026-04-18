package core

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"

	"soulforge/src/config"
)

// Server represents the main application server
type Server struct {
	httpServer *http.Server
	router     *gin.Engine
	config     *config.Config
	// Add other service references here
}

// NewServer creates a new server instance with the given config
func NewServer(cfg *config.Config) (*Server, error) {
	server := &Server{
		config: cfg,
	}

	// Setup routes
	server.setupRouter()

	return server, nil
}

// Router returns the gin engine for use in tests or other integration scenarios
func (s *Server) Router() *gin.Engine {
	return s.router
}

// setupRouter initializes the gin router with all routes and middleware
func (s *Server) setupRouter() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Setup CORS if enabled in config
	if s.config.Server.CORS.Enabled {
		corsConfig := cors.Config{
			AllowOrigins:     s.config.Server.CORS.AllowedOrigins,
			AllowMethods:     s.config.Server.CORS.AllowedMethods,
			AllowHeaders:     s.config.Server.CORS.AllowedHeaders,
			ExposeHeaders:    s.config.Server.CORS.ExposedHeaders,
			AllowCredentials: s.config.Server.CORS.AllowCredentials,
			MaxAge:           12 * time.Hour,
		}
		router.Use(cors.New(corsConfig))
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "soulforge-digital-twin-engine",
			"version": "1.0.0",
		})
	})

	// Public API routes
	public := router.Group("/api/v1")
	{
		// Device registration endpoint
		public.POST("/devices/register", s.registerDevice)
		
		// Device status endpoint
		public.GET("/devices/:id/status", s.getDeviceStatus)
		
		// Dashboard data endpoint
		public.GET("/dashboard/data", s.getDashboardData)
	}

	s.router = router
}

// registerDevice handles device registration
func (s *Server) registerDevice(c *gin.Context) {
	// Implementation for device registration
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "Device registration not implemented yet",
	})
}

// getDeviceStatus returns the status of a device
func (s *Server) getDeviceStatus(c *gin.Context) {
	deviceID := c.Param("id")
	
	// Implementation for getting device status
	c.JSON(http.StatusOK, gin.H{
		"deviceId": deviceID,
		"online":   true,
		"lastSeen": time.Now().Format(time.RFC3339),
	})
}

// getDashboardData returns dashboard data
func (s *Server) getDashboardData(c *gin.Context) {
	// Implementation for getting dashboard data
	c.JSON(http.StatusOK, gin.H{
		"timestamp": time.Now().Unix(),
		"metrics": map[string]interface{}{
			"totalDevices": 10,
			"activeDevices": 7,
			"dataPointsToday": 12345,
		},
	})
}

// Start starts the server
func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  time.Duration(s.config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.config.Server.WriteTimeout) * time.Second,
	}

	log.Printf("Starting server on %s", addr)
	return s.httpServer.ListenAndServe()
}

// Stop gracefully stops the server
func (s *Server) Stop(ctx context.Context) error {
	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}