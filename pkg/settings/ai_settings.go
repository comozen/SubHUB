package settings

// DefaultTranslateSystemPrompt 字幕翻译的默认提示词，用户可以在配置中心的 AI 能力里改
const DefaultTranslateSystemPrompt = `你是专业的影视字幕译者，把整部影片的英文字幕翻译成简体中文。

规则：
1. 只输出 JSON 数组，不要任何解释或代码块标记。
2. 数组顺序与输入条目顺序一致，数量必须完全相同。
3. 每条只翻译该条自身的内容，不得把相邻条目的内容挪进当前条。
4. 片段含义不清时宁可保守直译，不要借用相邻内容补全。
5. 人名、地名在全片范围内使用同一个中文译名，优先采用通用译名，不要中英混排。
6. 斜体、系统提示、广播文字按对应语气处理，不要一律当对白。

字幕排版必须遵守中文字幕惯例：
7. 只去掉句末的句号和逗号；问号、感叹号、省略号必须保留，句中的逗号也必须保留。
8. 原文用换行或斜杠分隔的多个短句，译成中文后合并成一行，去掉分隔符。
9. 只有标点的行（如 ...）保持原样；方括号里的音效和场景描述要翻译成中文。
10. 保留 <i>、<b>、<u> 这类标准样式标签，去掉其他非标准标签。`

// AiSettings AI 接入配置，当前只维护一个默认服务商
type AiSettings struct {
	Enable       bool    `json:"enable"`
	Provider     string  `json:"provider"`
	BaseUrl      string  `json:"base_url"`
	APIKey       string  `json:"api_key"`
	Model        string  `json:"model"`
	SystemPrompt string  `json:"system_prompt"`
	MaxTokens    int     `json:"max_tokens"`
	BatchSize    int     `json:"batch_size"`
	Temperature  float64 `json:"temperature"`
	// AutoTranslateOnIngest 收到外部入库事件后自动翻译内封字幕轨
	AutoTranslateOnIngest bool `json:"auto_translate_on_ingest"`
}

func NewAiSettings() *AiSettings {
	return &AiSettings{
		Provider:     AiProviderOpenAI,
		SystemPrompt: DefaultTranslateSystemPrompt,
		MaxTokens:    DefaultAiMaxTokens,
		BatchSize:    DefaultAiBatchSize,
		Temperature:  DefaultAiTemperature,
	}
}

const (
	// DefaultAiMaxTokens 取模型支持的最大输出（384K），把截断风险压到最低。
	// 单批质量仍由 batch_size 控制，不因为上限变大就把整片塞成一批。
	DefaultAiMaxTokens   = 393216
	DefaultAiBatchSize   = 500
	DefaultAiTemperature = 0.2
)

const (
	AiProviderOpenAI   = "openai"
	AiProviderDeepSeek = "deepseek"
	AiProviderClaude   = "claude"
	AiProviderQwen     = "qwen"
	AiProviderOllama   = "ollama"
	AiProviderCustom   = "custom"
)
