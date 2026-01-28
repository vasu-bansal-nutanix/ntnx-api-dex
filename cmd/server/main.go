package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ntnx/apidex/config"
	"github.com/ntnx/apidex/internal/api"
	"github.com/ntnx/apidex/internal/db"
	_ "github.com/lib/pq"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	dbConn, err := sql.Open("postgres", cfg.DatabaseDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// Test database connection
	if err := dbConn.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Ensure default dev user exists (id=1) when no users present
	if _, err := dbConn.Exec(`INSERT INTO users (id, github_id, username, email, avatar_url, created_at, updated_at)
		SELECT 1, 0, 'dev', 'dev@local', '', NOW(), NOW()
		WHERE NOT EXISTS (SELECT 1 FROM users LIMIT 1)`); err != nil {
		log.Printf("Warning: could not ensure default user: %v", err)
	}
	// Reset sequence so next real user gets id >= 2
	if _, err := dbConn.Exec("SELECT setval(pg_get_serial_sequence('users', 'id'), (SELECT coalesce(max(id), 1) FROM users))"); err != nil {
		log.Printf("Warning: could not reset users sequence: %v", err)
	}

	// Initialize repository
	repo := db.NewRepository(dbConn)

	// Initialize handlers
	handler := api.NewHandler(repo, cfg.GitHub.WebhookSecret, cfg.GitHub.Token, cfg)

	// Setup routes
	router := api.SetupRoutes(handler)

	// Serve frontend static files (if built)
	distPath := "./web/dist"
	if _, err := os.Stat(distPath); err == nil {
		// dist directory exists, serve static files and HTML templates
		router.Static("/static", distPath)
		router.LoadHTMLGlob(filepath.Join(distPath, "*.html"))
		router.GET("/", func(c *gin.Context) {
			c.HTML(http.StatusOK, "index.html", nil)
		})
	} else {
		log.Printf("Frontend dist directory not found at %s, skipping frontend routes", distPath)
	}

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
