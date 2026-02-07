package llm

import (
	"context"
	"fmt"
	"io"
)

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest represents a chat request
type ChatRequest struct {
	Messages    []ChatMessage `json:"messages"`
	Model       string        `json:"model"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

// ChatChoice represents a chat choice
type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []ChatChoice `json:"choices"`
	Usage   Usage        `json:"usage"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// StreamChunk represents a streaming chunk
type StreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// Client is the interface for LLM clients
type Client interface {
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	Stream(ctx context.Context, req *ChatRequest) (<-chan StreamChunk, error)
	ListModels(ctx context.Context) ([]string, error)
	Close() error
}

// Config represents LLM configuration
type Config struct {
	Provider  string `mapstructure:"provider"` // openai, ollama, claude, etc.
	BaseURL   string `mapstructure:"base_url"`
	APIKey    string `mapstructure:"api_key"`
	Model     string `mapstructure:"model"`
	OllamaURL string `mapstructure:"ollama_url"` // for ollama provider
}

// NewClient creates a new LLM client based on provider
func NewClient(config *Config) (Client, error) {
	switch config.Provider {
	case "ollama":
		if config.OllamaURL == "" {
			config.OllamaURL = "http://localhost:11434"
		}
		if config.Model == "" {
			config.Model = "llama2"
		}
		return NewOllamaClient(config.OllamaURL, config.Model)
	case "openai":
		if config.APIKey == "" {
			return nil, fmt.Errorf("openai api key is required")
		}
		if config.BaseURL == "" {
			config.BaseURL = "https://api.openai.com/v1"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "deepseek":
		if config.BaseURL == "" {
			config.BaseURL = "https://api.deepseek.com"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "mistral":
		if config.BaseURL == "" {
			config.BaseURL = "https://api.mistral.ai/v1"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "perplexity":
		if config.BaseURL == "" {
			config.BaseURL = "https://api.perplexity.ai"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "qwen":
		if config.BaseURL == "" {
			config.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "doubao":
		if config.BaseURL == "" {
			config.BaseURL = "https://ark.cn-beijing.volces.com/api/v3"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "moonshot":
		if config.BaseURL == "" {
			config.BaseURL = "https://api.moonshot.cn/v1"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "google":
		if config.BaseURL == "" {
			config.BaseURL = "https://generativelanguage.googleapis.com/v1beta/openai/"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	case "nvidia":
		if config.BaseURL == "" {
			config.BaseURL = "https://integrate.api.nvidia.com/v1"
		}
		return NewOpenAIClient(config.BaseURL, config.APIKey, config.Model), nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", config.Provider)
	}
}

// ReadAll reads all chunks from a stream channel
func ReadAll(ctx context.Context, chunks <-chan StreamChunk) (*ChatResponse, error) {
	var fullContent string
	for chunk := range chunks {
		if len(chunk.Choices) > 0 {
			fullContent += chunk.Choices[0].Delta.Content
		}
	}

	return &ChatResponse{
		Choices: []ChatChoice{
			{
				Message: ChatMessage{
					Role:    "assistant",
					Content: fullContent,
				},
			},
		},
	}, nil
}

// StreamToString reads a stream and returns the complete response
func StreamToString(ctx context.Context, chunks <-chan StreamChunk) (string, error) {
	var fullContent string
	for chunk := range chunks {
		if len(chunk.Choices) > 0 {
			fullContent += chunk.Choices[0].Delta.Content
		}
	}
	return fullContent, nil
}

// StreamToWriter writes a stream to an io.Writer
func StreamToWriter(ctx context.Context, w io.Writer, chunks <-chan StreamChunk) error {
	for chunk := range chunks {
		if len(chunk.Choices) > 0 {
			if _, err := w.Write([]byte(chunk.Choices[0].Delta.Content)); err != nil {
				return err
			}
		}
	}
	return nil
}
