package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aifoxos/aifox/internal/foxworker/eino_worker"
	"github.com/aifoxos/aifox/internal/shared/config"
	"github.com/aifoxos/aifox/internal/shared/db"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func main() {
	// Load configuration
	cfg, err := config.Load("configs/foxworker.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	cfg.LoadFromEnv()

	// Initialize logger
	hlog.SetLevel(hlog.LevelDebug)

	// Initialize database
	database, err := db.New(cfg.Database.GetDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Create Eino manager
	einoManager, err := eino_worker.NewEinoManager(database, cfg)
	if err != nil {
		log.Fatalf("Failed to create Eino manager: %v", err)
	}

	// Start Eino worker
	go einoManager.Start()

	// Create HTTP server for admin API
	h := server.Default(
		server.WithHostPorts(fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)),
		server.WithReadTimeout(30*time.Second),
		server.WithWriteTimeout(30*time.Second),
	)

	// Setup admin routes
	setupAdminRoutes(h, einoManager)

	// Start admin server
	go func() {
		hlog.Infof("EinoFoxWorker admin server starting on %s:%d", cfg.App.Host, cfg.App.Port)
		if err := h.Run(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Admin server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	hlog.Info("Shutting down EinoFoxWorker...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	einoManager.Stop()
	h.Shutdown(ctx)

	hlog.Info("EinoFoxWorker stopped")
}

func setupAdminRoutes(h *server.Hertz, em *eino_worker.EinoManager) {
	// Health check
	h.GET("/health", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, map[string]interface{}{
			"status":    "ok",
			"worker":    em.GetWorkerID(),
			"framework": "eino",
		})
	})

	// Worker info
	h.GET("/api/worker/info", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, map[string]interface{}{
			"worker_id":   em.GetWorkerID(),
			"status":      "running",
			"framework":   "CloudWeGo Eino",
			"tools_count": len(em.GetTools()),
		})
	})

	// Tools management
	h.GET("/api/tools", func(ctx context.Context, c *app.RequestContext) {
		tools := em.GetTools()
		toolInfos := make([]map[string]interface{}, 0)

		for _, t := range tools {
			info, err := t.Info(ctx)
			if err != nil {
				continue
			}
			toolInfos = append(toolInfos, map[string]interface{}{
				"name":        info.Name,
				"description": info.Desc,
			})
		}

		c.JSON(consts.StatusOK, map[string]interface{}{
			"tools": toolInfos,
		})
	})

	// Execute query (for testing)
	h.POST("/api/execute", func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			Query string `json:"query"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]interface{}{
				"error": "Invalid request body",
			})
			return
		}

		result, err := em.ExecuteQuery(ctx, req.Query)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]interface{}{
				"error": err.Error(),
			})
			return
		}

		c.JSON(consts.StatusOK, map[string]interface{}{
			"result": result,
		})
	})
}
