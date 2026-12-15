package settings

// AiSettings AI 接入配置，当前只维护一个默认服务商
type AiSettings struct {
	Enable      bool    `json:"enable"`
	Provider    string  `json:"provider"`
	BaseUrl     string  `json:"base_url"`
	APIKey      string  `json:"api_key"`
	Model       string  `json:"model"`
	MaxTokens   int     `json:"max_tokens"`
	BatchSize   int     `json:"batch_size"`
	Temperature float64 `json:"temperature"`
	// AutoTranslateOnIngest 收到外部入库事件后自动翻译内封字幕轨
	AutoTranslateOnIngest bool `json:"auto_translate_on_ingest"`
}

func NewAiSettings() *AiSettings {
	return &AiSettings{
		Provider:    AiProviderOpenAI,
		MaxTokens:   DefaultAiMaxTokens,
		BatchSize:   DefaultAiBatchSize,
		Temperature: DefaultAiTemperature,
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
