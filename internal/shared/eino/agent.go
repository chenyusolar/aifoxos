package eino

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// SemanticResult represents semantic analysis result
type SemanticResult struct {
	Intent     string                 `json:"intent"`
	Entities   []string               `json:"entities"`
	TaskType   string                 `json:"task_type"`
	Parameters map[string]interface{} `json:"parameters"`
	IsSimple   bool                   `json:"is_simple"`
	Confidence float64                `json:"confidence"`
}

// PlanStep represents a single step in an execution plan
type PlanStep struct {
	ID           int                    `json:"id"`
	Description  string                 `json:"description"`
	Skill        string                 `json:"skill"`
	Input        map[string]interface{} `json:"input"`
	Dependencies []int                  `json:"dependencies"`
}

// ExecutionPlan represents a task execution plan
type ExecutionPlan struct {
	Summary        string     `json:"summary"`
	EstimatedSteps int        `json:"estimated_steps"`
	Steps          []PlanStep `json:"steps"`
}

// StepResult represents the result of executing a step
type StepResult struct {
	StepID int         `json:"step_id"`
	Status string      `json:"status"`
	Result interface{} `json:"result"`
	Error  string      `json:"error,omitempty"`
}

// ExecutionResult represents the final execution result
type ExecutionResult struct {
	Status  string       `json:"status"`
	Summary string       `json:"summary"`
	Results []StepResult `json:"results"`
}

// Agent provides high-level AI agent capabilities
type Agent struct {
	llmClient    *LLMClient
	toolRegistry *ToolRegistry
}

// NewAgent creates a new Agent
func NewAgent(llmClient *LLMClient, toolRegistry *ToolRegistry) *Agent {
	return &Agent{
		llmClient:    llmClient,
		toolRegistry: toolRegistry,
	}
}

// LogKey is the context key for the agent logger
type LogKey struct{}

// LogFunc is a function type for handling agent logs
type LogFunc func(msg string)

// WithLogger returns a new context with the given log function
func WithLogger(ctx context.Context, logFunc LogFunc) context.Context {
	return context.WithValue(ctx, LogKey{}, logFunc)
}

func (a *Agent) log(ctx context.Context, format string, v ...interface{}) {
	if logFunc, ok := ctx.Value(LogKey{}).(LogFunc); ok {
		logFunc(fmt.Sprintf(format, v...))
	}
}

// IsSimpleQuery determines if a query can be answered directly without complex processing
func (a *Agent) IsSimpleQuery(query string) bool {
	// Simple heuristics for detecting simple queries (greetings, social talk)
	simplePatterns := []string{
		`^(你好|hi|hello|hey)`,
		`^(再见|bye|goodbye)`,
		`^(谢谢|thanks|thank you)`,
	}

	query = strings.ToLower(strings.TrimSpace(query))

	for _, pattern := range simplePatterns {
		if matched, _ := regexp.MatchString(pattern, query); matched {
			return true
		}
	}

	// Complex patterns that require agent processing (tool use)
	// Broadened to include information retrieval and general actions
	complexPatterns := []string{
		`(写|write|generate|create|build).*(代码|code|程序|script|function)`,
		`(分析|analyze|check|review).*(代码|code|file|data)`,
		`(搜索|search|find|查找|查询|如何|how|什么|what|谁|who|哪|where|什么时候|when|为什么|why)`,
		`(天气|weather|新闻|news|价格|price|报价|行情)`,
		`(读取|read|获取|get).*(文件|file|信息|info|内容|content)`,
		`(保存|save|写入|write).*(文件|file)`,
		`(执行|run|execute|部署|deploy)`,
		`(步骤|step|plan|计划)`,
	}

	for _, pattern := range complexPatterns {
		if matched, _ := regexp.MatchString(pattern, query); matched {
			return false
		}
	}

	// Default to simple for very short queries (less than 4 chars) that don't match complex patterns
	return len(query) < 4
}

// DirectResponse generates a direct LLM response without agent processing
func (a *Agent) DirectResponse(ctx context.Context, query string) (string, error) {
	systemPrompt := `你是一个智能助手。请直接回答用户的问题，保持友好和专业。`
	return a.llmClient.SimpleChat(ctx, systemPrompt, query)
}

// SemanticAnalyze performs semantic analysis on a query
func (a *Agent) SemanticAnalyze(ctx context.Context, query string) (*SemanticResult, error) {
	systemPrompt := `你是一个语义分析专家。分析用户的查询并提取以下信息：
1. intent: 用户的意图(code/web/data/file/general)
2. entities: 关键实体列表
3. task_type: 任务类型(code_generate/code_analyze/web_search/file_read/file_write/data_query/general)
4. parameters: 相关参数，如 {"query": "北京天气", "topic": "news", "time_limit": "day"}
5. is_simple: 是否是简单查询(true/false)。对话性查询如"你好"为true，需要获取信息或执行操作的操作为false。
6. confidence: 分析置信度(0-1)

重要：如果用户提到"最新"、"今天"、"现在"、"实时"或查询涉及高度动态的价格/新闻，请确保在 parameters 中包含 "time_limit": "day" 以便工具获取最鲜活的数据。

始终以JSON格式响应。`

	prompt := fmt.Sprintf("分析这个查询：%s", query)

	a.log(ctx, "开始语义分析...")
	response, err := a.llmClient.SimpleChat(ctx, systemPrompt, prompt)
	if err != nil {
		a.log(ctx, "语义分析失败: %v", err)
		return nil, fmt.Errorf("semantic analysis failed: %w", err)
	}

	// Parse JSON response
	result := &SemanticResult{}
	if err := parseJSONResponse(response, result); err != nil {
		// Better fallback: check for complex patterns even if JSON parsing fails
		isSimple := true
		taskType := "general"

		queryLower := strings.ToLower(query)
		// More general keywords for tool usage
		toolKeywords := []string{"如何", "how", "什么", "what", "谁", "who", "哪", "where", "多少", "how much", "天气", "weather", "新闻", "news", "价格", "price", "报价", "行情", "代码", "code", "搜索", "search"}
		for _, kw := range toolKeywords {
			if strings.Contains(queryLower, kw) {
				isSimple = false
				if kw == "代码" || kw == "code" {
					taskType = "code_generate"
				} else {
					taskType = "web_search" // Default most information retrieval to web_search
				}
				break
			}
		}

		return &SemanticResult{
			Intent:     "general",
			Entities:   []string{},
			TaskType:   taskType,
			Parameters: map[string]interface{}{"query": query},
			IsSimple:   isSimple,
			Confidence: 0.3,
		}, nil
	}

	a.log(ctx, "语义分析完成。意图: %s, 任务类型: %s, 是否简单: %v", result.Intent, result.TaskType, result.IsSimple)
	return result, nil
}

// CreatePlan creates an execution plan based on semantic analysis
func (a *Agent) CreatePlan(ctx context.Context, query string, analysis *SemanticResult) (*ExecutionPlan, error) {
	// Get available tools
	var toolDescriptions string
	if a.toolRegistry != nil {
		tools := a.toolRegistry.List()
		if len(tools) > 0 {
			toolDescriptions = "\n可用工具:\n"
			for _, t := range tools {
				info, _ := t.Info(ctx)
				if info != nil {
					toolDescriptions += fmt.Sprintf("- %s: %s\n", info.Name, info.Desc)
				}
			}
		}
	}

	systemPrompt := fmt.Sprintf(`你是一个任务规划专家。基于语义分析结果，创建一个详细的、以结果为导向的执行计划。
%s

规划准则：
1. **追求时效性**：如果查询涉及实时信息（如：币价、新闻、黄金价格），在 web_search 步骤中必须包含 "time_limit": "day" 参数。
2. **深度获取**：为了确保数据是最新的，不要仅依赖搜索摘要。在搜索后，应安排 1-2 个 web_scrape 步骤，抓取搜索结果中排名靠前的权威网站（如 CoinMarketCap, 新浪财经等）。
3. **自律审核**：如果前一步没拿到结果，后续步骤应包含重搜或换词搜索。

始终以JSON格式响应，格式如下：
{
  "summary": "计划概述",
  "estimated_steps": 3,
  "steps": [
    {"id": 1, "description": "搜索最新的[实体]价格", "skill": "web_search", "input": {"query": "[query]", "time_limit": "day"}, "dependencies": []},
    {"id": 2, "description": "抓取具体报价网站内容", "skill": "web_scrape", "input": {"url": "{{step1.link}}"}, "dependencies": [1]}
  ]
}`, toolDescriptions)

	analysisJSON, _ := json.Marshal(analysis)
	prompt := fmt.Sprintf("查询: %s\n语义分析: %s\n\n创建执行计划:", query, string(analysisJSON))

	a.log(ctx, "正在创建执行计划...")
	response, err := a.llmClient.SimpleChat(ctx, systemPrompt, prompt)
	if err != nil {
		a.log(ctx, "创建计划失败: %v", err)
		return nil, fmt.Errorf("planning failed: %w", err)
	}

	plan := &ExecutionPlan{}
	if err := parseJSONResponse(response, plan); err != nil {
		// Better fallback: If it looks like it needs information, default to web_search
		if analysis.TaskType == "web_search" || !analysis.IsSimple {
			return &ExecutionPlan{
				Summary:        "获取相关信息",
				EstimatedSteps: 1,
				Steps: []PlanStep{
					{
						ID:          1,
						Description: "搜索相关信息",
						Skill:       "web_search",
						Input:       map[string]interface{}{"query": query},
					},
				},
			}, nil
		}

		// Default fallback to simple plan
		return &ExecutionPlan{
			Summary:        "直接回答",
			EstimatedSteps: 1,
			Steps: []PlanStep{
				{
					ID:          1,
					Description: "回答用户问题",
					Skill:       "text_completion",
					Input:       map[string]interface{}{"query": query},
				},
			},
		}, nil
	}

	a.log(ctx, "执行计划创建完成。步骤数: %d, 摘要: %s", len(plan.Steps), plan.Summary)
	return plan, nil
}

// ExecutePlan executes a plan and returns results with an intelligent summary
func (a *Agent) ExecutePlan(ctx context.Context, query string, plan *ExecutionPlan) (*ExecutionResult, error) {
	results := make([]StepResult, 0, len(plan.Steps))

	for _, step := range plan.Steps {
		result := StepResult{
			StepID: step.ID,
			Status: "completed",
		}

		// Execute tool
		a.log(ctx, "正在执行步骤 %d: %s (%s)", step.ID, step.Description, step.Skill)
		var output string
		var err error
		if a.toolRegistry != nil {
			if _, exists := a.toolRegistry.Get(step.Skill); exists {
				inputJSON, _ := json.Marshal(step.Input)
				output, err = a.toolRegistry.ExecuteTool(ctx, step.Skill, string(inputJSON))
			} else {
				a.log(ctx, "工具 %s 不在本节点, 正在尝试 LLM 模拟执行...", step.Skill)
				// Fallback to text completion
				output, err = a.llmClient.SimpleChat(ctx, "你是一个智能助手。请根据步骤描述完成任务。", step.Description)
			}
		} else {
			a.log(ctx, "工具注册中心未就绪, 使用 LLM 直接生成...")
			output, err = a.llmClient.SimpleChat(ctx, "你是一个智能助手。", step.Description)
		}

		if err != nil {
			a.log(ctx, "步骤 %d 执行失败: %v", step.ID, err)
			result.Status = "failed"
			result.Error = err.Error()
		} else {
			a.log(ctx, "步骤 %d 执行成功", step.ID)
			result.Result = output
		}
		results = append(results, result)

		// Self-Correction/Verification: If it's a search step and returned "no results",
		// we could potentially reinject a new step, but for now we rely on generateSummary to detect gaps.
	}

	a.log(ctx, "正在生成最终美化报告...")
	// Generate beautified summary using LLM
	summary := a.generateBeautifiedSummary(ctx, query, plan, results)
	a.log(ctx, "报告生成完成。")

	return &ExecutionResult{
		Status:  "completed",
		Summary: summary,
		Results: results,
	}, nil
}

// generateBeautifiedSummary generates a professional, structured, and visual summary of execution results
func (a *Agent) generateBeautifiedSummary(ctx context.Context, query string, plan *ExecutionPlan, results []StepResult) string {
	var context strings.Builder
	for _, r := range results {
		if r.Status == "completed" && r.Result != nil {
			context.WriteString(fmt.Sprintf("\n--- 步骤 %d 结果 ---\n%v\n", r.StepID, r.Result))
		} else if r.Status == "failed" {
			context.WriteString(fmt.Sprintf("\n--- 步骤 %d 失败 ---\n错误: %v\n", r.StepID, r.Error))
		}
	}

	systemPrompt := `你是一个高级数据分析与报告专家。请根据提供的工具搜索/执行结果，为用户生成一份极具专业感和视觉美感的回答。

要求：
1. **审核结果**：仔细核对结果中的数据。如果搜索结果显示“未找到结果”或数据不全，请在回复中说明，并尝试根据你已有的知识进行合理补充（注明是基于历史知识）。
2. **结构化输出**：禁止输出大段散乱文字。
   - **表格化**：对比数据、价格走势、排名等必须使用 Markdown 表格。
   - **图表化**：如果涉及时间趋势、比例分布，请使用 Mermaid 语法嵌入图表（如 pie, sequenceDiagram, gantt, 或 graph TD）。
   - **重点突出**：使用加粗、引用块、列表来强调关键结论。
3. **针对性风格**：
   - 金融/报价：采用严谨的报表风格。
   - 新闻/天气：采用简洁的新闻快讯风格。
   - 技术/代码：采用清晰的文档风格。
4. **语言**：始终使用中文输出。`

	prompt := fmt.Sprintf("原始查询: %s\n\n执行过程数据: %s\n\n请生成最终美化报告:", query, context.String())

	summary, err := a.llmClient.SimpleChat(ctx, systemPrompt, prompt)
	if err != nil {
		// Fallback to simple concatenation
		return strings.ReplaceAll(context.String(), "---", "\n")
	}

	return summary
}

// ProcessQuery is the main entry point for query processing
func (a *Agent) ProcessQuery(ctx context.Context, query string) (string, error) {
	// 1. Check if simple query
	if a.IsSimpleQuery(query) {
		return a.DirectResponse(ctx, query)
	}

	// 2. Semantic analysis
	analysis, err := a.SemanticAnalyze(ctx, query)
	if err != nil {
		// Fallback to direct response on analysis failure
		return a.DirectResponse(ctx, query)
	}

	// If analysis says it's simple, use direct response
	if analysis.IsSimple {
		return a.DirectResponse(ctx, query)
	}

	// 3. Create plan
	plan, err := a.CreatePlan(ctx, query, analysis)
	if err != nil {
		return a.DirectResponse(ctx, query)
	}

	// 4. Execute plan
	result, err := a.ExecutePlan(ctx, query, plan)
	if err != nil {
		return "", err
	}

	return result.Summary, nil
}

// parseJSONResponse parses JSON from LLM response
func parseJSONResponse(response string, v interface{}) error {
	// Try to extract JSON from response
	response = strings.TrimSpace(response)

	// Look for JSON block
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")

	if start == -1 || end == -1 || end < start {
		return fmt.Errorf("no JSON found in response")
	}

	jsonStr := response[start : end+1]
	return json.Unmarshal([]byte(jsonStr), v)
}

// ChatWithAgentPipeline processes a chat message through the agent pipeline
func (a *Agent) ChatWithAgentPipeline(ctx context.Context, messages []*schema.Message, tools []tool.BaseTool) (*schema.Message, error) {
	// Get the last user message
	var lastUserMessage string
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == schema.User {
			lastUserMessage = messages[i].Content
			break
		}
	}

	if lastUserMessage == "" {
		return nil, fmt.Errorf("no user message found")
	}

	// Process through agent
	response, err := a.ProcessQuery(ctx, lastUserMessage)
	if err != nil {
		return nil, err
	}

	return &schema.Message{
		Role:    schema.Assistant,
		Content: response,
	}, nil
}
