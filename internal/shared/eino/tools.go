package eino

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// duckDuckGoSearch performs web search using DuckDuckGo's HTML interface (No API Key required)
func duckDuckGoSearch(ctx context.Context, query string, timeFilter string) (string, error) {
	// Try standard HTML first, then Lite as fallback
	endpoints := []string{
		"https://html.duckduckgo.com/html/?q=",
		"https://lite.duckduckgo.com/lite/?q=",
	}

	// Map timeFilter to DuckDuckGo df parameter
	df := ""
	switch strings.ToLower(timeFilter) {
	case "day", "d", "today":
		df = "&df=d"
	case "week", "w":
		df = "&df=w"
	case "month", "m":
		df = "&df=m"
	}

	// Auto-detect "latest/today/now" in query if no filter provided
	if df == "" {
		lowerQuery := strings.ToLower(query)
		if strings.Contains(lowerQuery, "today") || strings.Contains(lowerQuery, "latest") ||
			strings.Contains(lowerQuery, "now") || strings.Contains(lowerQuery, "价格") ||
			strings.Contains(lowerQuery, "新闻") {
			df = "&df=d"
		}
	}

	var lastErr error
	for _, endpoint := range endpoints {
		searchURL := endpoint + url.QueryEscape(query) + df
		req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
		if err != nil {
			continue
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("status code %d", resp.StatusCode)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}

		htmlContent := string(body)

		// Robust regex for title/link in standard and lite
		// Matches <a ... class="...result__a..." ... href="LINK" ...>TITLE</a>
		// and simple <a href="LINK">TITLE</a> in Lite
		reTitleLink := regexp.MustCompile(`(?s)<a[^>]*class="[^"]*result__a[^"]*"[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
		if endpoint == "https://lite.duckduckgo.com/lite/?q=" {
			// Specific for Lite version links which are often simpler
			reTitleLink = regexp.MustCompile(`(?s)<a[^>]*class="[^"]*result-link[^"]*"[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
		}

		reSnippet := regexp.MustCompile(`(?s)<a[^>]*class="[^"]*result__snippet[^"]*"[^>]*>(.*?)</a>`)
		if endpoint == "https://lite.duckduckgo.com/lite/?q=" {
			reSnippet = regexp.MustCompile(`(?s)<td[^>]*class="[^"]*result-snippet[^"]*"[^>]*>(.*?)</td>`)
		}

		titlesLinks := reTitleLink.FindAllStringSubmatch(htmlContent, 10)
		snippets := reSnippet.FindAllStringSubmatch(htmlContent, 10)

		if len(titlesLinks) == 0 {
			lastErr = fmt.Errorf("no results found on %s", endpoint)
			continue
		}

		var output strings.Builder
		output.WriteString(fmt.Sprintf("以下是关于 '%s' 的网络搜索结果：\n\n", query))

		tagRegex := regexp.MustCompile(`<.*?>`)

		for i := 0; i < len(titlesLinks) && i < 8; i++ {
			title := tagRegex.ReplaceAllString(titlesLinks[i][2], "")
			link := titlesLinks[i][1]

			// Clean up link
			decodedLink := link
			if strings.Contains(link, "uddg=") {
				u, _ := url.Parse(link)
				decodedLink = u.Query().Get("uddg")
			} else if strings.HasPrefix(link, "/l/?") {
				// Handle some DDG internal redirects
				u, _ := url.Parse("https://duckduckgo.com" + link)
				decodedLink = u.Query().Get("uddg")
			}
			if decodedLink == "" {
				decodedLink = link
			}

			snippet := "无摘要"
			if i < len(snippets) {
				snippet = tagRegex.ReplaceAllString(snippets[i][1], "")
			}

			output.WriteString(fmt.Sprintf("[%d] %s\n", i+1, strings.TrimSpace(title)))
			output.WriteString(fmt.Sprintf("摘要: %s\n", strings.TrimSpace(snippet)))
			output.WriteString(fmt.Sprintf("网址: %s\n\n", decodedLink))
		}

		return output.String(), nil
	}

	if lastErr != nil {
		return fmt.Sprintf("搜索失败: %v。请尝试换个描述重新查询。", lastErr), nil
	}

	return "未找到相关搜索结果。", nil
}

// browseWebsite fetches and cleans content from a specific URL
func browseWebsite(ctx context.Context, targetURL string) (string, error) {
	if !strings.HasPrefix(targetURL, "http") {
		targetURL = "https://" + targetURL
	}

	req, err := http.NewRequestWithContext(ctx, "GET", targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,zh-CN;q=0.8,zh;q=0.7")
	req.Header.Set("Cache-Control", "max-age=0")
	req.Header.Set("Sec-Ch-Ua", `"Not A(Brand";v="99", "Google Chrome";v="121", "Chromium";v="121"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("访问网站失败: %v", err), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("无法访问网站 [%s]: 状态码 %d", targetURL, resp.StatusCode), nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	content := string(body)

	// Clean HTML
	reScript := regexp.MustCompile(`(?s)<script.*?>.*?</script>`)
	content = reScript.ReplaceAllString(content, "")
	reStyle := regexp.MustCompile(`(?s)<style.*?>.*?</style>`)
	content = reStyle.ReplaceAllString(content, "")
	reHead := regexp.MustCompile(`(?s)<head.*?>.*?</head>`)
	content = reHead.ReplaceAllString(content, "")

	reTags := regexp.MustCompile(`<.*?>`)
	content = reTags.ReplaceAllString(content, " ")

	// Decode common entities
	content = strings.ReplaceAll(content, "&nbsp;", " ")
	content = strings.ReplaceAll(content, "&quot;", "\"")
	content = strings.ReplaceAll(content, "&lt;", "<")
	content = strings.ReplaceAll(content, "&gt;", ">")
	content = strings.ReplaceAll(content, "&amp;", "&")

	reWhitespace := regexp.MustCompile(`\s{2,}`)
	content = reWhitespace.ReplaceAllString(content, "\n")
	content = strings.TrimSpace(content)

	if len(content) > 5000 {
		content = content[:5000] + "\n... (内容已截断)"
	}

	if content == "" {
		return "无法从该网页提取有效正文内容。", nil
	}

	return fmt.Sprintf("--- 网页已抓取 [%s] ---\n\n%s", targetURL, content), nil
}

// RegisterBuiltinTools registers built-in tools with LLM support
func RegisterBuiltinTools(registry *ToolRegistry, llmClient *LLMClient) {
	// Code generation tool
	codeTool := NewBaseTool(ToolInfo{
		Name:        "code_generate",
		Description: "Generate code based on description. Use this for programming tasks.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"language": map[string]interface{}{
					"type":        "string",
					"description": "Programming language (python, go, javascript, etc.)",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Description of what code to generate",
				},
			},
			"required": []string{"description"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		language, _ := input["language"].(string)
		if language == "" {
			language = "python"
		}
		description, _ := input["description"].(string)

		prompt := fmt.Sprintf("生成%s代码：%s\n\n只返回代码，不需要解释。", language, description)
		response, err := llmClient.SimpleChat(ctx, "你是一个专业程序员。只返回代码，使用markdown代码块格式。", prompt)
		if err != nil {
			return "", err
		}
		return response, nil
	})
	registry.Register(codeTool)

	// Code analysis tool
	codeAnalyzeTool := NewBaseTool(ToolInfo{
		Name:        "code_analyze",
		Description: "Analyze code structure and provide insights",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "Code to analyze",
				},
			},
			"required": []string{"code"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		code, _ := input["code"].(string)
		prompt := fmt.Sprintf("分析以下代码，说明其功能、结构 and 潜在问题：\n\n%s", code)
		return llmClient.SimpleChat(ctx, "你是一个代码分析专家。", prompt)
	})
	registry.Register(codeAnalyzeTool)

	// Web search tool (Zero-Config DDG)
	searchTool := NewBaseTool(ToolInfo{
		Name:        "web_search",
		Description: "Search the web for real-time information, news, crypto prices, etc. Use time_limit='day' for most recent results.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Search query",
				},
				"time_limit": map[string]interface{}{
					"type":        "string",
					"description": "Time limit for results: day, week, month. Default is day for news/prices.",
				},
			},
			"required": []string{"query"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		query, _ := input["query"].(string)
		timeLimit, _ := input["time_limit"].(string)
		return duckDuckGoSearch(ctx, query, timeLimit)
	})
	registry.Register(searchTool)

	// Web scrape tool (Real browsing)
	scrapeTool := NewBaseTool(ToolInfo{
		Name:        "web_scrape",
		Description: "Fetch and read the full content of a specific website/URL. Use this after finding a good link from search.",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"url": map[string]interface{}{
					"type":        "string",
					"description": "The URL of the website to browse",
				},
			},
			"required": []string{"url"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		targetURL, _ := input["url"].(string)
		return browseWebsite(ctx, targetURL)
	})
	registry.Register(scrapeTool)

	// Text completion tool
	textCompletionTool := NewBaseTool(ToolInfo{
		Name:        "text_completion",
		Description: "Generate text completion or answer questions",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"prompt": map[string]interface{}{
					"type":        "string",
					"description": "Text to complete or question to answer",
				},
			},
			"required": []string{"prompt"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		prompt, _ := input["prompt"].(string)
		if prompt == "" {
			if q, ok := input["query"].(string); ok {
				prompt = q
			}
		}
		return llmClient.SimpleChat(ctx, "你是一个智能助手。", prompt)
	})
	registry.Register(textCompletionTool)

	// Data analysis tool
	dataAnalyzeTool := NewBaseTool(ToolInfo{
		Name:        "data_analyze",
		Description: "Analyze data and provide insights",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"data": map[string]interface{}{
					"type":        "string",
					"description": "Data to analyze (JSON, CSV, or text format)",
				},
				"task": map[string]interface{}{
					"type":        "string",
					"description": "What kind of analysis to perform",
				},
			},
			"required": []string{"data"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		data, _ := input["data"].(string)
		task, _ := input["task"].(string)
		if task == "" {
			task = "分析数据并提供洞察"
		}
		prompt := fmt.Sprintf("任务：%s\n\n数据：\n%s", task, data)
		return llmClient.SimpleChat(ctx, "你是一个数据分析专家。", prompt)
	})
	registry.Register(dataAnalyzeTool)

	// Summary tool
	summaryTool := NewBaseTool(ToolInfo{
		Name:        "summarize",
		Description: "Summarize text or content",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"content": map[string]interface{}{
					"type":        "string",
					"description": "Content to summarize",
				},
			},
			"required": []string{"content"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		content, _ := input["content"].(string)
		prompt := fmt.Sprintf("总结以下内容：\n\n%s", content)
		return llmClient.SimpleChat(ctx, "你是一个善于总结的助手。提供简洁但完整的摘要。", prompt)
	})
	registry.Register(summaryTool)

	// Translation tool
	translateTool := NewBaseTool(ToolInfo{
		Name:        "translate",
		Description: "Translate text between languages",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text": map[string]interface{}{
					"type":        "string",
					"description": "Text to translate",
				},
				"target_language": map[string]interface{}{
					"type":        "string",
					"description": "Target language",
				},
			},
			"required": []string{"text", "target_language"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		text, _ := input["text"].(string)
		targetLang, _ := input["target_language"].(string)
		if targetLang == "" {
			targetLang = "英文"
		}
		prompt := fmt.Sprintf("将以下文本翻译成%s：\n\n%s", targetLang, text)
		return llmClient.SimpleChat(ctx, "你是一个专业翻译。只返回翻译结果，不需要解释。", prompt)
	})
	registry.Register(translateTool)

	// Explanation tool
	explainTool := NewBaseTool(ToolInfo{
		Name:        "explain",
		Description: "Explain a concept or topic in detail",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"topic": map[string]interface{}{
					"type":        "string",
					"description": "Topic or concept to explain",
				},
				"level": map[string]interface{}{
					"type":        "string",
					"description": "Explanation level (beginner, intermediate, expert)",
				},
			},
			"required": []string{"topic"},
		},
	}, func(ctx context.Context, input map[string]interface{}) (string, error) {
		topic, _ := input["topic"].(string)
		level, _ := input["level"].(string)
		if level == "" {
			level = "intermediate"
		}
		prompt := fmt.Sprintf("以%s的水平解释：%s", level, topic)
		return llmClient.SimpleChat(ctx, "你是一个善于解释复杂概念的老师。使用清晰的语言和例子。", prompt)
	})
	registry.Register(explainTool)

	fmt.Printf("Registered %d tools\n", len(registry.List()))
}

// ToolInfo represents tool information
type ToolInfo struct {
	Name        string
	Description string
	Parameters  map[string]interface{}
}

// BaseTool is the base implementation of Eino tool
type BaseTool struct {
	info ToolInfo
	fn   func(ctx context.Context, input map[string]interface{}) (string, error)
}

// Info returns tool info
func (t *BaseTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	// Convert parameters to schema.ParameterInfo
	params := make(map[string]*schema.ParameterInfo)
	for k, v := range t.info.Parameters {
		if paramMap, ok := v.(map[string]interface{}); ok {
			param := &schema.ParameterInfo{}
			if typeStr, ok := paramMap["type"].(string); ok {
				param.Type = schema.String // Use schema.DataType
				_ = typeStr                // Avoid unused variable
			}
			if desc, ok := paramMap["description"].(string); ok {
				param.Desc = desc
			}
			params[k] = param
		}
	}

	return &schema.ToolInfo{
		Name:        t.info.Name,
		Desc:        t.info.Description,
		ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}, nil
}

// Execute executes the tool
func (t *BaseTool) Execute(ctx context.Context, input string) (string, error) {
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	return t.fn(ctx, params)
}

// NewBaseTool creates a new base tool
func NewBaseTool(info ToolInfo, fn func(ctx context.Context, input map[string]interface{}) (string, error)) tool.BaseTool {
	return &BaseTool{
		info: info,
		fn:   fn,
	}
}

// ToolRegistry manages tools
type ToolRegistry struct {
	tools map[string]tool.BaseTool
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]tool.BaseTool),
	}
}

// Register registers a tool
func (r *ToolRegistry) Register(t tool.BaseTool) error {
	info, err := t.Info(context.Background())
	if err != nil {
		return err
	}
	r.tools[info.Name] = t
	return nil
}

// Get gets a tool by name
func (r *ToolRegistry) Get(name string) (tool.BaseTool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List lists all tools
func (r *ToolRegistry) List() []tool.BaseTool {
	list := make([]tool.BaseTool, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, t)
	}
	return list
}

// ExecuteTool executes a tool by name with the given input
func (r *ToolRegistry) ExecuteTool(ctx context.Context, name string, input string) (string, error) {
	t, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("tool not found: %s", name)
	}

	// Type assert to our BaseTool implementation to access Execute
	if bt, ok := t.(*BaseTool); ok {
		return bt.Execute(ctx, input)
	}

	return "", fmt.Errorf("tool %s does not support execution", name)
}
