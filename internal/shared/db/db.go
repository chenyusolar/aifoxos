package db

import (
	"fmt"
	"time"

	"github.com/aifoxos/aifox/internal/shared/types"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB represents the database connection
type DB struct {
	*gorm.DB
}

// New creates a new database connection
func New(dsn string) (*DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return &DB{DB: db}, nil
}

// AutoMigrate runs auto migration for all models
func (db *DB) AutoMigrate() error {
	// 使用 DisableForeignKeyConstraintWhenMigrating 避免外键约束问题
	err := db.DB.AutoMigrate(
		&types.User{},
		&types.Session{},
		&types.Message{},
		&types.Task{},
		&types.Worker{},
		&types.Skill{},
		&types.SkillExecution{},
		&types.Tool{},
		&types.AgentPlan{},
		&types.LLMUsage{},
		&types.WorkerStats{},
		&types.SystemSetting{},
	)
	if err != nil {
		// 如果是约束不存在的错误，记录警告但继续
		return fmt.Errorf("auto migrate failed: %w", err)
	}
	return nil
}

// AutoMigrateSafe 执行安全的自动迁移，忽略约束删除错误
func (db *DB) AutoMigrateSafe() error {
	// 先创建表（如果不存在）
	models := []any{
		&types.User{},
		&types.Session{},
		&types.Message{},
		&types.Task{},
		&types.Worker{},
		&types.Skill{},
		&types.SkillExecution{},
		&types.Tool{},
		&types.AgentPlan{},
		&types.LLMUsage{},
		&types.WorkerStats{},
		&types.SystemSetting{},
	}

	for _, model := range models {
		if !db.DB.Migrator().HasTable(model) {
			if err := db.DB.Migrator().CreateTable(model); err != nil {
				return fmt.Errorf("create table failed: %w", err)
			}
		}
	}

	// 忽略 AutoMigrate 的错误（约束问题）
	_ = db.DB.AutoMigrate(models...)

	return nil
}

// Close closes the database connection
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
