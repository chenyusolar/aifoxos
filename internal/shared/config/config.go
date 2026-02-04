package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	LLM      LLMConfig      `mapstructure:"llm"`
	Worker   WorkerConfig   `mapstructure:"worker"`
}

// AppConfig represents application configuration
type AppConfig struct {
	Name        string `mapstructure:"name"`
	Env         string `mapstructure:"env"`
	Port        int    `mapstructure:"port"`
	Debug       bool   `mapstructure:"debug"`
	Host        string `mapstructure:"host"`
	SessionKey  string `mapstructure:"session_key"`
	CORSOrigins string `mapstructure:"cors_origins"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"database"`
	SSLMode  string `mapstructure:"ssl_mode"`
}

// GetDSN returns the database connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// RedisConfig represents Redis configuration
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// GetAddr returns the Redis address
func (c *RedisConfig) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// LLMConfig represents LLM configuration
type LLMConfig struct {
	Provider  string  `mapstructure:"provider"`
	BaseURL   string  `mapstructure:"base_url"`
	APIKey    string  `mapstructure:"api_key"`
	Model     string  `mapstructure:"model"`
	OllamaURL string  `mapstructure:"ollama_url"`
	Temperature float64 `mapstructure:"temperature"`
	MaxTokens int    `mapstructure:"max_tokens"`
}

// WorkerConfig represents worker configuration
type WorkerConfig struct {
	WorkerID     string   `mapstructure:"worker_id"`
	WorkerName   string   `mapstructure:"worker_name"`
	Capabilities []string `mapstructure:"capabilities"`
	Heartbeat    int      `mapstructure:"heartbeat"` // seconds
	TaskTimeout  int      `mapstructure:"task_timeout"` // seconds
}

// Load loads configuration from file
func Load(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// Set defaults
	v.SetDefault("app.env", "development")
	v.SetDefault("app.port", 8080)
	v.SetDefault("app.debug", false)
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.ssl_mode", "disable")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.db", 0)
	v.SetDefault("llm.temperature", 0.7)
	v.SetDefault("llm.max_tokens", 2000)
	v.SetDefault("worker.heartbeat", 30)
	v.SetDefault("worker.task_timeout", 300)

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

// LoadFromEnv loads configuration from environment variables
func (c *Config) LoadFromEnv() {
	if v := viper.GetString("APP_PORT"); v != "" {
		c.App.Port = viper.GetInt("APP_PORT")
	}
	if v := viper.GetString("DB_HOST"); v != "" {
		c.Database.Host = v
	}
	if v := viper.GetString("DB_PASSWORD"); v != "" {
		c.Database.Password = v
	}
	if v := viper.GetString("REDIS_HOST"); v != "" {
		c.Redis.Host = v
	}
	if v := viper.GetString("LLM_API_KEY"); v != "" {
		c.LLM.APIKey = v
	}
}

// GetCORSOrigins returns CORS origins as a slice
func (c *Config) GetCORSOrigins() []string {
	if c.App.CORSOrigins == "" {
		return []string{"*"}
	}
	return strings.Split(c.App.CORSOrigins, ",")
}
