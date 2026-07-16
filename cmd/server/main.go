package main

import (
	"log"
	"path/filepath"

	"github.com/agilesprint/scrum-master/configs"
	"github.com/agilesprint/scrum-master/internal/database"
	"github.com/agilesprint/scrum-master/internal/handlers"
	"github.com/agilesprint/scrum-master/internal/redisx"
	"github.com/agilesprint/scrum-master/internal/seed"
	"github.com/agilesprint/scrum-master/internal/websocket"
	"github.com/gin-gonic/gin"
)

// @title AgileSprint API
// @version 1.0
// @description Scrum Master Management System API
// @host localhost:8094
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := configs.Load()
	gin.SetMode(gin.ReleaseMode)

	db, err := database.Connect(cfg.DBDriver, cfg.DatabaseURL, cfg.DBPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	var rdb *redisx.Client
	rdb, err = redisx.Connect(cfg.RedisURL)
	if err != nil {
		log.Printf("redis unavailable (%v) — continuing without cache/pubsub", err)
		rdb = nil
	} else {
		log.Println("redis connected")
	}

	if cfg.SeedData {
		seed.Run(db)
	}

	hub := websocket.NewHub()
	api := handlers.NewAPI(db, cfg, rdb, hub)

	staticDir, _ := filepath.Abs(cfg.StaticDir)
	docsDir, _ := filepath.Abs(cfg.DocsDir)
	router := api.Router(staticDir, docsDir)

	addr := ":" + cfg.Port
	log.Printf("AgileSprint listening on http://localhost%s", addr)
	log.Printf("Swagger UI: http://localhost%s/swagger/index.html", addr)
	log.Printf("Demo login: admin@agilesprint.dev / admin123")
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
