// Package llm provides a unified ChatModel factory for the eino-practice project.
//
// It reads configuration from environment variables and creates a ChatModel
// compatible with OpenAI, DeepSeek, and Ollama endpoints.
//
// Environment variables:
//   - LLM_API_KEY:  API key (default: "ollama" for local Ollama)
//   - LLM_BASE_API: Base URL (default: "http://localhost:11434/v1")
//   - LLM_MODEL:    Model name (default: "qwen2.5")
package llm

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// Config holds the LLM connection configuration.
type Config struct {
	APIKey  string // API key for the LLM service
	BaseURL string // Base URL of the LLM API endpoint
	Model   string // Model name to use
}

// DefaultConfig returns a Config with default values suitable for local Ollama.
func DefaultConfig() *Config {
	return &Config{
		APIKey:  getEnv("LLM_API_KEY", "ollama"),
		BaseURL: getEnv("LLM_BASE_API", "http://localhost:11434/v1"),
		Model:   getEnv("LLM_MODEL", "qwen2.5"),
	}
}

// NewChatModel creates a ChatModel instance using the default configuration.
// It returns a model.ToolCallingChatModel that supports Generate, Stream,
// and tool calling (BindTools / WithTools).
//
// Usage:
//
//	cm, err := llm.NewChatModel(ctx)
//	if err != nil { ... }
//	resp, err := cm.Generate(ctx, messages)
func NewChatModel(ctx context.Context) (model.ToolCallingChatModel, error) {
	return NewChatModelWithConfig(ctx, DefaultConfig())
}

// NewChatModelWithConfig creates a ChatModel with the given configuration.
func NewChatModelWithConfig(ctx context.Context, cfg *Config) (model.ToolCallingChatModel, error) {
	cm, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		BaseURL: cfg.BaseURL,
		Model:   cfg.Model,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create ChatModel (base_url=%s, model=%s): %w", cfg.BaseURL, cfg.Model, err)
	}
	return cm, nil
}

// PrintConfig prints the current LLM configuration (masking the API key).
func PrintConfig(cfg *Config) {
	maskedKey := "****"
	if len(cfg.APIKey) <= 4 {
		maskedKey = "****"
	} else {
		maskedKey = cfg.APIKey[:4] + "****"
	}
	fmt.Printf("  LLM Config: BaseURL=%s, Model=%s, APIKey=%s\n", cfg.BaseURL, cfg.Model, maskedKey)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
