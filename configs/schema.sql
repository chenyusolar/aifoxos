-- Database initialization script for AifoxOS + FoxWorker
-- Run: psql -U postgres -d aifoxos -f configs/schema.sql

-- Create database
-- CREATE DATABASE aifoxos;

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) DEFAULT 'user', -- admin, user
    status VARCHAR(20) DEFAULT 'active', -- active, inactive
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Sessions table
CREATE TABLE IF NOT EXISTS sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(200) DEFAULT 'New Chat',
    model VARCHAR(50) DEFAULT 'gpt-3.5-turbo',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Messages table
CREATE TABLE IF NOT EXISTS messages (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT REFERENCES sessions(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL, -- user, assistant, system
    content TEXT NOT NULL,
    metadata JSONB, -- Additional message metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tasks table
CREATE TABLE IF NOT EXISTS tasks (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT REFERENCES sessions(id) ON DELETE CASCADE,
    parent_id BIGINT REFERENCES tasks(id) ON DELETE SET NULL,
    task_id VARCHAR(100) UNIQUE NOT NULL, -- UUID
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, planning, running, completed, failed, cancelled
    task_type VARCHAR(50) NOT NULL,
    priority INT DEFAULT 5, -- 1-10, higher is more important
    input JSONB NOT NULL,
    output JSONB,
    plan JSONB,
    error_message TEXT,
    worker_id VARCHAR(100),
    progress INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);

-- Workers table
CREATE TABLE IF NOT EXISTS workers (
    id BIGSERIAL PRIMARY KEY,
    worker_id VARCHAR(100) UNIQUE NOT NULL,
    worker_name VARCHAR(100),
    status VARCHAR(20) NOT NULL DEFAULT 'offline', -- online, idle, busy, offline
    hostname VARCHAR(100),
    ip_address VARCHAR(50),
    capabilities JSONB, -- Available skills/capabilities
    config JSONB,
    last_heartbeat TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    first_seen TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Skills table
CREATE TABLE IF NOT EXISTS skills (
    id BIGSERIAL PRIMARY KEY,
    skill_id VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL, -- code, web, file, data, ai, custom
    description TEXT,
    input_schema JSONB,
    output_schema JSONB,
    status VARCHAR(20) DEFAULT 'active', -- active, inactive, deprecated
    version VARCHAR(20),
    author VARCHAR(100),
    config JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Skill executions log
CREATE TABLE IF NOT EXISTS skill_executions (
    id BIGSERIAL PRIMARY KEY,
    task_id BIGINT REFERENCES tasks(id) ON DELETE CASCADE,
    skill_id VARCHAR(100) REFERENCES skills(skill_id),
    worker_id VARCHAR(100),
    input JSONB,
    output JSONB,
    status VARCHAR(20) NOT NULL, -- pending, running, completed, failed
    error_message TEXT,
    duration_ms INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

-- Tools table
CREATE TABLE IF NOT EXISTS tools (
    id BIGSERIAL PRIMARY KEY,
    tool_id VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL, -- llm, api, script, function
    endpoint VARCHAR(255),
    config JSONB,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Agent plans table
CREATE TABLE IF NOT EXISTS agent_plans (
    id BIGSERIAL PRIMARY KEY,
    task_id BIGINT REFERENCES tasks(id) ON DELETE CASCADE,
    plan_id VARCHAR(100) UNIQUE NOT NULL,
    query TEXT,
    semantic_analysis JSONB,
    planning_result JSONB,
    tasks JSONB,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- LLM usage log
CREATE TABLE IF NOT EXISTS llm_usage (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT REFERENCES sessions(id) ON DELETE SET NULL,
    task_id BIGINT REFERENCES tasks(id) ON DELETE SET NULL,
    provider VARCHAR(50) NOT NULL, -- openai, ollama, claude, etc.
    model VARCHAR(100) NOT NULL,
    prompt_tokens INT,
    completion_tokens INT,
    total_tokens INT,
    cost DECIMAL(10, 6),
    latency_ms INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Worker stats
CREATE TABLE IF NOT EXISTS worker_stats (
    id BIGSERIAL PRIMARY KEY,
    worker_id VARCHAR(100) REFERENCES workers(worker_id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,
    tasks_completed INT DEFAULT 0,
    tasks_failed INT DEFAULT 0,
    total_execution_time_ms BIGINT DEFAULT 0,
    skill_executions INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(worker_id, stat_date)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_messages_session_id ON messages(session_id);
CREATE INDEX IF NOT EXISTS idx_tasks_session_id ON tasks(session_id);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_worker_id ON tasks(worker_id);
CREATE INDEX IF NOT EXISTS idx_workers_status ON workers(status);
CREATE INDEX IF NOT EXISTS idx_workers_last_heartbeat ON workers(last_heartbeat);
CREATE INDEX IF NOT EXISTS idx_skill_executions_task_id ON skill_executions(task_id);
CREATE INDEX IF NOT EXISTS idx_llm_usage_session_id ON llm_usage(session_id);
CREATE INDEX IF NOT EXISTS idx_worker_stats_worker_date ON worker_stats(worker_id, stat_date);

-- Insert default admin user (password: admin123, change this in production!)
INSERT INTO users (username, email, password_hash, role) VALUES
('admin', 'admin@aifoxos.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin')
ON CONFLICT (username) DO NOTHING;

-- Insert default skills
INSERT INTO skills (skill_id, name, category, description, version) VALUES
('code_generate', 'Code Generator', 'code', 'Generate code based on natural language description', '1.0.0'),
('code_analyze', 'Code Analyzer', 'code', 'Analyze code structure and provide insights', '1.0.0'),
('web_search', 'Web Search', 'web', 'Search the web for information', '1.0.0'),
('web_scrape', 'Web Scraper', 'web', 'Extract data from web pages', '1.0.0'),
('file_read', 'File Reader', 'file', 'Read file contents', '1.0.0'),
('file_write', 'File Writer', 'file', 'Write content to files', '1.0.0'),
('data_query', 'Data Query', 'data', 'Query databases for data', '1.0.0'),
('data_analyze', 'Data Analyzer', 'data', 'Analyze and process data', '1.0.0'),
('text_completion', 'Text Completion', 'ai', 'Complete text using LLM', '1.0.0'),
('image_generation', 'Image Generation', 'ai', 'Generate images from text descriptions', '1.0.0')
ON CONFLICT (skill_id) DO NOTHING;
