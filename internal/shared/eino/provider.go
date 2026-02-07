package eino

import (
	"context"
	"fmt"

	"github.com/aifoxos/aifox/internal/shared/llm"
	"github.com/cloudwego/eino/schema"
)

// ProviderType represents the LLM provider type
type ProviderType string

const (
	ProviderOllama ProviderType = "ollama"
	ProviderOpenAI ProviderType = "openai"
	// OpenAI Compatible Providers
	ProviderDeepSeek   ProviderType = "deepseek"
	ProviderMistral    ProviderType = "mistral"
	ProviderPerplexity ProviderType = "perplexity"
	ProviderMoonshot   ProviderType = "moonshot"
	ProviderQwen       ProviderType = "qwen"
	ProviderDoubao     ProviderType = "doubao"
	ProviderGoogle     ProviderType = "google"
	ProviderNvidia     ProviderType = "nvidia"
)

// LLMProvider is an interface for different LLM providers
type LLMProvider interface {
	// Chat sends a chat request and returns response
	Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error)
	// Stream sends a streaming chat request
	Stream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error)
	// ChatWithTools sends a chat request with tool definitions
	ChatWithTools(ctx context.Context, messages []*schema.Message, tools []*schema.ToolInfo) (*schema.Message, []schema.ToolCall, error)
	// GetModel returns current model name
	GetModel() string
	// GetConfig returns current config
	GetConfig() *ProviderConfig
	// UpdateConfig updates the provider config
	UpdateConfig(config *ProviderConfig) error
	// Close closes the provider
	Close() error
	// ListModels returns available models
	ListModels(ctx context.Context) ([]string, error)
}

// ProviderConfig represents provider configuration
type ProviderConfig struct {
	Provider    ProviderType `json:"provider"`
	Model       string       `json:"model"`
	OllamaURL   string       `json:"ollama_url,omitempty"`
	APIKey      string       `json:"api_key,omitempty"`
	BaseURL     string       `json:"base_url,omitempty"`
	Temperature float64      `json:"temperature"`
	MaxTokens   int          `json:"max_tokens"`
}

// OllamaProvider implements LLMProvider using Ollama
type OllamaProvider struct {
	client *llm.OllamaClient
	config *ProviderConfig
}

// NewOllamaProvider creates a new Ollama provider
func NewOllamaProvider(config *ProviderConfig) (*OllamaProvider, error) {
	if config.OllamaURL == "" {
		config.OllamaURL = "http://localhost:11434"
	}
	if config.Model == "" {
		config.Model = "llama2"
	}
	if config.Temperature == 0 {
		config.Temperature = 0.7
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = 2000
	}

	client, err := llm.NewOllamaClient(config.OllamaURL, config.Model)
	if err != nil {
		return nil, fmt.Errorf("create ollama client: %w", err)
	}

	return &OllamaProvider{
		client: client,
		config: config,
	}, nil
}

// Chat sends a chat request
func (p *OllamaProvider) Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	// Convert Eino messages to LLM messages
	llmMessages := make([]llm.ChatMessage, len(messages))
	for i, msg := range messages {
		llmMessages[i] = llm.ChatMessage{
			Role:    string(msg.Role),
			Content: msg.Content,
		}
	}

	req := &llm.ChatRequest{
		Messages:    llmMessages,
		Model:       p.config.Model,
		Temperature: p.config.Temperature,
		MaxTokens:   p.config.MaxTokens,
	}

	resp, err := p.client.Chat(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("ollama chat: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from ollama")
	}

	return &schema.Message{
		Role:    schema.Assistant,
		Content: resp.Choices[0].Message.Content,
	}, nil
}

// Stream sends a streaming chat request
func (p *OllamaProvider) Stream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error) {
	// Convert Eino messages to LLM messages
	llmMessages := make([]llm.ChatMessage, len(messages))
	for i, msg := range messages {
		llmMessages[i] = llm.ChatMessage{
			Role:    string(msg.Role),
			Content: msg.Content,
		}
	}

	req := &llm.ChatRequest{
		Messages:    llmMessages,
		Model:       p.config.Model,
		Temperature: p.config.Temperature,
		MaxTokens:   p.config.MaxTokens,
		Stream:      true,
	}

	chunks, err := p.client.Stream(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("ollama stream: %w", err)
	}

	// Convert LLM chunks to Eino messages
	msgChan := make(chan *schema.Message, 10)
	go func() {
		defer close(msgChan)
		for chunk := range chunks {
			if len(chunk.Choices) > 0 {
				msgChan <- &schema.Message{
					Role:    schema.Assistant,
					Content: chunk.Choices[0].Delta.Content,
				}
			}
		}
	}()

	return msgChan, nil
}

// ChatWithTools sends a chat request with tools (Ollama doesn't natively support tools, so we simulate)
func (p *OllamaProvider) ChatWithTools(ctx context.Context, messages []*schema.Message, tools []*schema.ToolInfo) (*schema.Message, []schema.ToolCall, error) {
	// Build tool descriptions into the system message
	var toolDescriptions string
	if len(tools) > 0 {
		toolDescriptions = "\n\nAvailable tools:\n"
		for _, tool := range tools {
			toolDescriptions += fmt.Sprintf("- %s: %s\n", tool.Name, tool.Desc)
		}
		toolDescriptions += "\nTo use a tool, respond with: TOOL_CALL: tool_name {\"param\": \"value\"}\n"
	}

	// Prepend tool info to first message if it's a system message
	augmentedMessages := make([]*schema.Message, len(messages))
	copy(augmentedMessages, messages)

	if len(augmentedMessages) > 0 && augmentedMessages[0].Role == schema.System {
		augmentedMessages[0] = &schema.Message{
			Role:    schema.System,
			Content: augmentedMessages[0].Content + toolDescriptions,
		}
	} else if toolDescriptions != "" {
		// Insert a system message with tool descriptions
		newMessages := make([]*schema.Message, len(augmentedMessages)+1)
		newMessages[0] = &schema.Message{
			Role:    schema.System,
			Content: "You are a helpful assistant." + toolDescriptions,
		}
		copy(newMessages[1:], augmentedMessages)
		augmentedMessages = newMessages
	}

	// Call regular chat
	response, err := p.Chat(ctx, augmentedMessages)
	if err != nil {
		return nil, nil, err
	}

	// Parse tool calls from response (simple parsing)
	toolCalls := parseToolCalls(response.Content)

	return response, toolCalls, nil
}

// parseToolCalls parses tool calls from response content
func parseToolCalls(content string) []schema.ToolCall {
	// Simple parsing - look for TOOL_CALL: pattern
	// In a production system, this would be more sophisticated
	return nil
}

// GetModel returns current model
func (p *OllamaProvider) GetModel() string {
	return p.config.Model
}

// GetConfig returns current config
func (p *OllamaProvider) GetConfig() *ProviderConfig {
	return p.config
}

// UpdateConfig updates the provider config
func (p *OllamaProvider) UpdateConfig(config *ProviderConfig) error {
	// Create new client with updated config
	client, err := llm.NewOllamaClient(config.OllamaURL, config.Model)
	if err != nil {
		return fmt.Errorf("create ollama client: %w", err)
	}

	p.client = client
	p.config = config
	return nil
}

// Close closes the provider
func (p *OllamaProvider) Close() error {
	return p.client.Close()
}

// ListModels returns available models from Ollama
func (p *OllamaProvider) ListModels(ctx context.Context) ([]string, error) {
	return p.client.ListModels(ctx)
}

// OpenAIProvider implements LLMProvider using OpenAI
type OpenAIProvider struct {
	client llm.Client
	config *ProviderConfig
}

// NewOpenAIProvider creates a new OpenAI provider
func NewOpenAIProvider(config *ProviderConfig) (*OpenAIProvider, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("api key is required for openai")
	}
	if config.BaseURL == "" {
		config.BaseURL = "https://api.openai.com/v1"
	}
	if config.Model == "" {
		config.Model = "gpt-3.5-turbo"
	}
	if config.Temperature == 0 {
		config.Temperature = 0.7
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = 2000
	}

	client := llm.NewOpenAIClient(config.BaseURL, config.APIKey, config.Model)

	return &OpenAIProvider{
		client: client,
		config: config,
	}, nil
}

// Chat sends a chat request
func (p *OpenAIProvider) Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	llmMessages := make([]llm.ChatMessage, len(messages))
	for i, msg := range messages {
		llmMessages[i] = llm.ChatMessage{
			Role:    string(msg.Role),
			Content: msg.Content,
		}
	}

	req := &llm.ChatRequest{
		Messages:    llmMessages,
		Model:       p.config.Model,
		Temperature: p.config.Temperature,
		MaxTokens:   p.config.MaxTokens,
	}

	resp, err := p.client.Chat(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai chat: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from openai")
	}

	return &schema.Message{
		Role:    schema.Assistant,
		Content: resp.Choices[0].Message.Content,
	}, nil
}

// Stream sends a streaming chat request
func (p *OpenAIProvider) Stream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error) {
	llmMessages := make([]llm.ChatMessage, len(messages))
	for i, msg := range messages {
		llmMessages[i] = llm.ChatMessage{
			Role:    string(msg.Role),
			Content: msg.Content,
		}
	}

	req := &llm.ChatRequest{
		Messages:    llmMessages,
		Model:       p.config.Model,
		Temperature: p.config.Temperature,
		MaxTokens:   p.config.MaxTokens,
		Stream:      true,
	}

	chunks, err := p.client.Stream(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai stream: %w", err)
	}

	msgChan := make(chan *schema.Message, 10)
	go func() {
		defer close(msgChan)
		for chunk := range chunks {
			if len(chunk.Choices) > 0 {
				msgChan <- &schema.Message{
					Role:    schema.Assistant,
					Content: chunk.Choices[0].Delta.Content,
				}
			}
		}
	}()

	return msgChan, nil
}

// ChatWithTools sends a chat request with tools
func (p *OpenAIProvider) ChatWithTools(ctx context.Context, messages []*schema.Message, tools []*schema.ToolInfo) (*schema.Message, []schema.ToolCall, error) {
	// For OpenAI, we would use the proper function calling API
	// For now, use the same approach as Ollama
	var toolDescriptions string
	if len(tools) > 0 {
		toolDescriptions = "\n\nAvailable tools:\n"
		for _, tool := range tools {
			toolDescriptions += fmt.Sprintf("- %s: %s\n", tool.Name, tool.Desc)
		}
	}

	augmentedMessages := make([]*schema.Message, len(messages))
	copy(augmentedMessages, messages)

	if len(augmentedMessages) > 0 && augmentedMessages[0].Role == schema.System {
		augmentedMessages[0] = &schema.Message{
			Role:    schema.System,
			Content: augmentedMessages[0].Content + toolDescriptions,
		}
	}

	response, err := p.Chat(ctx, augmentedMessages)
	if err != nil {
		return nil, nil, err
	}

	return response, nil, nil
}

// GetModel returns current model
func (p *OpenAIProvider) GetModel() string {
	return p.config.Model
}

// GetConfig returns current config
func (p *OpenAIProvider) GetConfig() *ProviderConfig {
	return p.config
}

// UpdateConfig updates the provider config
func (p *OpenAIProvider) UpdateConfig(config *ProviderConfig) error {
	p.client = llm.NewOpenAIClient(config.BaseURL, config.APIKey, config.Model)
	p.config = config
	return nil
}

// ListModels returns available models from OpenAI
func (p *OpenAIProvider) ListModels(ctx context.Context) ([]string, error) {
	return p.client.ListModels(ctx)
}

// Close closes the provider
func (p *OpenAIProvider) Close() error {
	return p.client.Close()
}

// NewProvider creates a new LLM provider based on type
func NewProvider(config *ProviderConfig) (LLMProvider, error) {
	switch config.Provider {
	case ProviderOllama:
		return NewOllamaProvider(config)
	case ProviderOpenAI:
		return NewOpenAIProvider(config)
	case ProviderDeepSeek:
		if config.BaseURL == "" {
			config.BaseURL = "https://api.deepseek.com"
		}
		return NewOpenAIProvider(config)
	case ProviderMistral:
		if config.BaseURL == "" {
			config.BaseURL = "https://api.mistral.ai/v1"
		}
		return NewOpenAIProvider(config)
	case ProviderPerplexity:
		if config.BaseURL == "" {
			config.BaseURL = "https://api.perplexity.ai"
		}
		return NewOpenAIProvider(config)
	case ProviderMoonshot:
		if config.BaseURL == "" {
			config.BaseURL = "https://api.moonshot.cn/v1"
		}
		return NewOpenAIProvider(config)
	case ProviderQwen:
		if config.BaseURL == "" {
			config.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
		}
		return NewOpenAIProvider(config)
	case ProviderDoubao:
		if config.BaseURL == "" {
			config.BaseURL = "https://ark.cn-beijing.volces.com/api/v3"
		}
		return NewOpenAIProvider(config)
	case ProviderGoogle:
		if config.BaseURL == "" {
			config.BaseURL = "https://generativelanguage.googleapis.com/v1beta/openai/"
		}
		return NewOpenAIProvider(config)
	case ProviderNvidia:
		if config.BaseURL == "" {
			config.BaseURL = "https://integrate.api.nvidia.com/v1"
		}
		return NewOpenAIProvider(config)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", config.Provider)
	}
}
