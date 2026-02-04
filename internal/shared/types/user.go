package types

import (
	"time"
)

// User represents a user
type User struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:50"`
	Email        string    `json:"email" gorm:"uniqueIndex;size:100"`
	PasswordHash string    `json:"-" gorm:"size:255"`
	Role         string    `json:"role" gorm:"default:user;size:20"`
	Status       string    `json:"status" gorm:"default:active;size:20"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Session represents a chat session
type Session struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64     `json:"user_id" gorm:"index"`
	Title     string    `json:"title" gorm:"default:New Chat;size:200"`
	Model     string    `json:"model" gorm:"default:gpt-3.5-turbo;size:50"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Messages []Message `json:"messages,omitempty" gorm:"foreignKey:SessionID"`
	Tasks    []Task    `json:"tasks,omitempty" gorm:"foreignKey:SessionID"`
}

// WorkerStats represents worker statistics
type WorkerStats struct {
	ID                int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	WorkerID          string    `json:"worker_id" gorm:"index;size:100"`
	StatDate          time.Time `json:"stat_date" gorm:"index"`
	TasksCompleted    int       `json:"tasks_completed" gorm:"default:0"`
	TasksFailed       int       `json:"tasks_failed" gorm:"default:0"`
	TotalExecutionTimeMs int64  `json:"total_execution_time_ms" gorm:"default:0"`
	SkillExecutions   int       `json:"skill_executions" gorm:"default:0"`
	CreatedAt         time.Time `json:"created_at"`
}
