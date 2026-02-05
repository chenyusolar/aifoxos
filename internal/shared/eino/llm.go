package eino

import (
	"context"
	"fmt"
	"sync"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// LLMClient wraps an LLM provider with Eino interface
type LLMClient struct {
	provider LLMProvider
	mu       sync.RWMutex
}

// Config represents LLM configuration (alias for ProviderConfig for backward compatibility)
type Config = ProviderConfig

// NewLLMClient creates a new LLM client with the given config
func NewLLMClient(config *Config) (*LLMClient, error) {
	if config.Provider == "" {
		config.Provider = ProviderOllama
	}

	provider, err := NewProvider(config)
	if err != nil {
		return nil, fmt.Errorf("create provider: %w", err)
	}

	return &LLMClient{
		provider: provider,
	}, nil
}

// Chat sends a chat request and returns the response
func (c *LLMClient) Chat(ctx context.Context, messages []*schema.Message, tools []tool.BaseTool) (*schema.Message, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(tools) > 0 {
		// Convert tools to ToolInfo
		toolInfos := make([]*schema.ToolInfo, len(tools))
		for i, t := range tools {
			info, err := t.Info(ctx)
			if err != nil {
				return nil, fmt.Errorf("get tool info: %w", err)
			}
			toolInfos[i] = info
		}

		response, _, err := c.provider.ChatWithTools(ctx, messages, toolInfos)
		return response, err
	}

	return c.provider.Chat(ctx, messages)
}

// Stream sends a streaming chat request
func (c *LLMClient) Stream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.provider.Stream(ctx, messages)
}

// ChatWithTools sends a chat request with tools and returns tool calls if any
func (c *LLMClient) ChatWithTools(ctx context.Context, messages []*schema.Message, tools []tool.BaseTool) (*schema.Message, []schema.ToolCall, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	toolInfos := make([]*schema.ToolInfo, len(tools))
	for i, t := range tools {
		info, err := t.Info(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("get tool info: %w", err)
		}
		toolInfos[i] = info
	}

	return c.provider.ChatWithTools(ctx, messages, toolInfos)
}

// SimpleChat sends a simple text message and returns the response text
func (c *LLMClient) SimpleChat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	messages := []*schema.Message{
		{Role: schema.System, Content: systemPrompt},
		{Role: schema.User, Content: userMessage},
	}

	resp, err := c.Chat(ctx, messages, nil)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// GetModel returns the current model
func (c *LLMClient) GetModel() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.provider.GetModel()
}

// GetConfig returns the current config
func (c *LLMClient) GetConfig() *Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.provider.GetConfig()
}

// UpdateConfig updates the LLM configuration
func (c *LLMClient) UpdateConfig(config *Config) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If provider type changed, create new provider
	if config.Provider != c.provider.GetConfig().Provider {
		if err := c.provider.Close(); err != nil {
			return fmt.Errorf("close old provider: %w", err)
		}

		provider, err := NewProvider(config)
		if err != nil {
			return fmt.Errorf("create new provider: %w", err)
		}
		c.provider = provider
		return nil
	}

	// Otherwise just update config on existing provider
	return c.provider.UpdateConfig(config)
}

// ListModels returns available models
func (c *LLMClient) ListModels(ctx context.Context) ([]string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.provider.ListModels(ctx)
}

// Close closes the LLM client
func (c *LLMClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.provider.Close()
}
