package main

import (
	"io/fs"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"admin-web-tpm/internal/api"
	"admin-web-tpm/internal/config"
	"admin-web-tpm/internal/db"
	"admin-web-tpm/internal/embed"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	if err := db.Initialize(cfg.Database.Path); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Create Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// API configuration
	apiCfg := &api.Config{
		JWTSecret:   cfg.Auth.JWTSecret,
		ExpireHours: cfg.Auth.ExpireHours,
	}

	// API routes
	apiGroup := e.Group("/api")
	{
		// Public routes
		apiGroup.POST("/login", api.Login(apiCfg))

		// Protected routes
		protectedGroup := apiGroup.Group("")
		protectedGroup.Use(api.JWTMiddleware(cfg.Auth.JWTSecret))
		protectedGroup.GET("/me", api.GetMe)

		// User CRUD routes
		users := protectedGroup.Group("/users")
		users.GET("", api.ListUsers)
		users.GET("/:id", api.GetUser)
		users.POST("", api.CreateUser)
		users.PUT("/:id", api.UpdateUser)
		users.DELETE("/:id", api.DeleteUser)
	}

	// Health check
	e.GET("/api/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "ok",
			"version": "1.0.0",
		})
	})

	// Serve embedded frontend assets
	frontendFS, _ := embed.Dist()
	distFS, _ := fs.Sub(frontendFS, "dist")

	// Serve index.html for all non-API routes (SPA support)
	fileServer := http.FileServer(http.FS(distFS))
	e.GET("/*", echo.WrapHandler(fileServer))

	// Start server
	addr := cfg.Server.Host + ":" + strconv.Itoa(cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
