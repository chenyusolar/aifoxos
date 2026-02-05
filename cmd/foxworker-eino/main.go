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
	"github.com/aifoxos/aifox/internal/shared/eino"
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

	// CORS middleware
	h.Use(func(ctx context.Context, c *app.RequestContext) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if string(c.Request.Method()) == "OPTIONS" {
			c.SetStatusCode(consts.StatusOK)
			return
		}

		c.Next(ctx)
	})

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
	// Root handler
	h.GET("/", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, map[string]interface{}{
			"service":   "EinoFoxWorker",
			"status":    "running",
			"version":   "1.0.0",
			"endpoints": []string{"/health", "/api/worker/info", "/api/tools", "/api/chat", "/api/llm/settings"},
		})
	})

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

	// Execute query (simple)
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

	// Execute query with full analysis
	h.POST("/api/execute/detailed", func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			Query string `json:"query"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]interface{}{
				"error": "Invalid request body",
			})
			return
		}

		result, err := em.ExecuteQueryWithAnalysis(ctx, req.Query)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]interface{}{
				"error": err.Error(),
			})
			return
		}

		c.JSON(consts.StatusOK, result)
	})

	// Simple chat (no agent processing)
	h.POST("/api/chat", func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			Message string `json:"message"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]interface{}{
				"error": "Invalid request body",
			})
			return
		}

		result, err := em.SimpleChat(ctx, req.Message)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]interface{}{
				"error": err.Error(),
			})
			return
		}

		c.JSON(consts.StatusOK, map[string]interface{}{
			"response": result,
		})
	})

	// LLM Settings API
	h.GET("/api/llm/settings", func(ctx context.Context, c *app.RequestContext) {
		config := em.GetLLMConfig()
		c.JSON(consts.StatusOK, map[string]interface{}{
			"provider":    config.Provider,
			"model":       config.Model,
			"temperature": config.Temperature,
			"max_tokens":  config.MaxTokens,
			"ollama_url":  config.OllamaURL,
			"base_url":    config.BaseURL,
		})
	})

	h.PUT("/api/llm/settings", func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			Provider    string  `json:"provider,omitempty"`
			Model       string  `json:"model,omitempty"`
			Temperature float64 `json:"temperature,omitempty"`
			MaxTokens   int     `json:"max_tokens,omitempty"`
			OllamaURL   string  `json:"ollama_url,omitempty"`
			BaseURL     string  `json:"base_url,omitempty"`
			APIKey      string  `json:"api_key,omitempty"`
		}

		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]interface{}{
				"error": "Invalid request body",
			})
			return
		}

		currentConfig := em.GetLLMConfig()
		if req.Provider != "" {
			currentConfig.Provider = eino.ProviderType(req.Provider)
		}
		if req.Model != "" {
			currentConfig.Model = req.Model
		}
		if req.Temperature > 0 {
			currentConfig.Temperature = req.Temperature
		}
		if req.MaxTokens > 0 {
			currentConfig.MaxTokens = req.MaxTokens
		}
		if req.OllamaURL != "" {
			currentConfig.OllamaURL = req.OllamaURL
		}
		if req.BaseURL != "" {
			currentConfig.BaseURL = req.BaseURL
		}
		if req.APIKey != "" {
			currentConfig.APIKey = req.APIKey
		}

		if err := em.UpdateLLMConfig(currentConfig); err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]interface{}{
				"error": err.Error(),
			})
			return
		}

		c.JSON(consts.StatusOK, map[string]interface{}{
			"message":  "Settings updated",
			"settings": currentConfig,
		})
	})

	// List models mechanism
	h.GET("/api/llm/models", func(ctx context.Context, c *app.RequestContext) {
		// Check for query params to test temporary config
		provider := c.Query("provider")
		apiKey := c.Query("api_key")
		baseURL := c.Query("base_url")
		ollamaURL := c.Query("ollama_url")

		var models []string
		var err error

		if provider != "" {
			// Create temporary provider
			tempConfig := &eino.ProviderConfig{
				Provider:  eino.ProviderType(provider),
				APIKey:    apiKey,
				BaseURL:   baseURL,
				OllamaURL: ollamaURL,
			}
			// Use a temporary provider instance to list models
			tempProvider, createErr := eino.NewProvider(tempConfig)
			if createErr != nil {
				c.JSON(consts.StatusBadRequest, map[string]interface{}{
					"error": fmt.Sprintf("Failed to create provider: %v", createErr),
				})
				return
			}
			defer tempProvider.Close()
			models, err = tempProvider.ListModels(ctx)
		} else {
			// Use current active provider
			models, err = em.ListModels(ctx)
		}

		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]interface{}{
				"error": err.Error(),
			})
			return
		}

		c.JSON(consts.StatusOK, map[string]interface{}{
			"models": models,
		})
	})

	// Test connection
	h.GET("/api/llm/test", func(ctx context.Context, c *app.RequestContext) {
		// Use ListModels logic to test connection
		// Can reuse the logic by calling the internal handler or duplicating slight logic
		// Here we essentially do the same as models but return status

		provider := c.Query("provider")
		apiKey := c.Query("api_key")
		baseURL := c.Query("base_url")
		ollamaURL := c.Query("ollama_url")

		var models []string
		var err error

		if provider != "" {
			tempConfig := &eino.ProviderConfig{
				Provider:  eino.ProviderType(provider),
				APIKey:    apiKey,
				BaseURL:   baseURL,
				OllamaURL: ollamaURL,
			}
			tempProvider, createErr := eino.NewProvider(tempConfig)
			if createErr != nil {
				c.JSON(consts.StatusBadRequest, map[string]interface{}{
					"status":  "error",
					"message": fmt.Sprintf("Failed to create settings: %v", createErr),
				})
				return
			}
			defer tempProvider.Close()
			models, err = tempProvider.ListModels(ctx)
		} else {
			models, err = em.ListModels(ctx)
		}

		if err != nil {
			c.JSON(consts.StatusOK, map[string]interface{}{
				"status":  "error",
				"message": err.Error(),
			})
			return
		}

		c.JSON(consts.StatusOK, map[string]interface{}{
			"status":       "connected",
			"message":      "Successfully connected",
			"models_count": len(models),
			"models":       models,
		})
	})
}
