package types

import (
	"encoding/json"
	"time"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusPlanning  TaskStatus = "planning"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// TaskType represents the type of a task
type TaskType string

const (
	TaskTypeQuery  TaskType = "query"
	TaskTypeCode   TaskType = "code"
	TaskTypeWeb    TaskType = "web"
	TaskTypeData   TaskType = "data"
	TaskTypeCustom TaskType = "custom"
)

// WorkerStatus represents the status of a worker
type WorkerStatus string

const (
	WorkerStatusOnline  WorkerStatus = "online"
	WorkerStatusIdle    WorkerStatus = "idle"
	WorkerStatusBusy    WorkerStatus = "busy"
	WorkerStatusOffline WorkerStatus = "offline"
)

// LLMProvider represents LLM provider types
type LLMProvider string

const (
	LLMProviderOpenAI LLMProvider = "openai"
	LLMProviderOllama LLMProvider = "ollama"
	LLMProviderClaude LLMProvider = "claude"
	LLMProviderQwen   LLMProvider = "qwen"
	LLMProviderGLM    LLMProvider = "glm"
)

// SkillCategory represents skill categories
type SkillCategory string

const (
	SkillCategoryCode   SkillCategory = "code"
	SkillCategoryWeb    SkillCategory = "web"
	SkillCategoryFile   SkillCategory = "file"
	SkillCategoryData   SkillCategory = "data"
	SkillCategoryAI     SkillCategory = "ai"
	SkillCategoryCustom SkillCategory = "custom"
)

// Message represents a chat message
type Message struct {
	ID        int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID int64           `json:"session_id" gorm:"index"`
	Role      string          `json:"role"`
	Content   string          `json:"content"`
	Metadata  json.RawMessage `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt time.Time       `json:"created_at"`
}

// Task represents a task
type Task struct {
	ID           int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID    int64           `json:"session_id" gorm:"index"`
	ParentID     *int64          `json:"parent_id,omitempty" gorm:"index"`
	TaskID       string          `json:"task_id" gorm:"uniqueIndex"`
	Status       TaskStatus      `json:"status" gorm:"index"`
	TaskType     TaskType        `json:"task_type"`
	Priority     int             `json:"priority"`
	Input        json.RawMessage `json:"input" gorm:"type:jsonb"`
	Output       json.RawMessage `json:"output,omitempty" gorm:"type:jsonb"`
	Plan         json.RawMessage `json:"plan,omitempty" gorm:"type:jsonb"`
	ErrorMessage string          `json:"error_message,omitempty"`
	WorkerID     string          `json:"worker_id,omitempty" gorm:"index"`
	Progress     int             `json:"progress"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	StartedAt    *time.Time      `json:"started_at,omitempty"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty"`
}

// Worker represents a worker node
type Worker struct {
	ID            int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	WorkerID      string          `json:"worker_id" gorm:"uniqueIndex"`
	WorkerName    string          `json:"worker_name"`
	Status        WorkerStatus    `json:"status" gorm:"index"`
	Hostname      string          `json:"hostname"`
	IPAddress     string          `json:"ip_address"`
	Capabilities  json.RawMessage `json:"capabilities" gorm:"type:jsonb"`
	Config        json.RawMessage `json:"config" gorm:"type:jsonb"`
	LastHeartbeat time.Time       `json:"last_heartbeat" gorm:"index"`
	FirstSeen     time.Time       `json:"first_seen"`
	CreatedAt     time.Time       `json:"created_at"`
}

// Skill represents a skill definition
type Skill struct {
	ID           int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	SkillID      string          `json:"skill_id" gorm:"uniqueIndex"`
	Name         string          `json:"name"`
	Category     SkillCategory   `json:"category"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"input_schema" gorm:"type:jsonb"`
	OutputSchema json.RawMessage `json:"output_schema" gorm:"type:jsonb"`
	Status       string          `json:"status" gorm:"default:active"`
	Version      string          `json:"version"`
	Author       string          `json:"author"`
	Config       json.RawMessage `json:"config" gorm:"type:jsonb"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// SkillExecution represents a skill execution log
type SkillExecution struct {
	ID           int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskID       int64           `json:"task_id" gorm:"index"`
	SkillID      string          `json:"skill_id" gorm:"index"`
	WorkerID     string          `json:"worker_id"`
	Input        json.RawMessage `json:"input" gorm:"type:jsonb"`
	Output       json.RawMessage `json:"output" gorm:"type:jsonb"`
	Status       string          `json:"status" gorm:"index"`
	ErrorMessage string          `json:"error_message,omitempty"`
	DurationMs   int             `json:"duration_ms"`
	CreatedAt    time.Time       `json:"created_at"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty"`
}

// Tool represents a tool
type Tool struct {
	ID          int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	ToolID      string          `json:"tool_id" gorm:"uniqueIndex"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Endpoint    string          `json:"endpoint"`
	Config      json.RawMessage `json:"config" gorm:"type:jsonb"`
	Status      string          `json:"status" gorm:"default:active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// AgentPlan represents an agent execution plan
type AgentPlan struct {
	ID               int64           `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskID           int64           `json:"task_id" gorm:"index"`
	PlanID           string          `json:"plan_id" gorm:"uniqueIndex"`
	Query            string          `json:"query"`
	SemanticAnalysis json.RawMessage `json:"semantic_analysis" gorm:"type:jsonb"`
	PlanningResult   json.RawMessage `json:"planning_result" gorm:"type:jsonb"`
	Tasks            json.RawMessage `json:"tasks" gorm:"type:jsonb"`
	Status           string          `json:"status"`
	CreatedAt        time.Time       `json:"created_at"`
}

// LLMUsage represents LLM usage log
type LLMUsage struct {
	ID               int64       `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID        *int64      `json:"session_id,omitempty" gorm:"index"`
	TaskID           *int64      `json:"task_id,omitempty" gorm:"index"`
	Provider         LLMProvider `json:"provider" gorm:"index"`
	Model            string      `json:"model"`
	PromptTokens     int         `json:"prompt_tokens"`
	CompletionTokens int         `json:"completion_tokens"`
	TotalTokens      int         `json:"total_tokens"`
	Cost             float64     `json:"cost"`
	LatencyMs        int         `json:"latency_ms"`
	CreatedAt        time.Time   `json:"created_at"`
}

// WebSocket message types
const (
	WSMessageTypeMessage      = "message"
	WSMessageTypeChunk        = "chunk"
	WSMessageTypeTaskUpdate   = "task_update"
	WSMessageTypeWorkerUpdate = "worker_update"
	WSMessageTypeError        = "error"
)

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type      string      `json:"type"`
	SessionID string      `json:"session_id,omitempty"`
	TaskID    string      `json:"task_id,omitempty"`
	Content   string      `json:"content,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// SystemSetting represents a global system setting
type SystemSetting struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Key       string    `json:"key" gorm:"uniqueIndex"`
	Value     string    `json:"value"` // JSON string or simple value
	UpdatedAt time.Time `json:"updated_at"`
}
