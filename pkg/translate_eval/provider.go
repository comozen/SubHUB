package translate_eval

import "github.com/comozen/SubHUB/pkg/settings"

// providerSpec 描述一家供应商在请求路径、参数名和鉴权上的差异。
// 新增供应商时在这里加一条，不用改请求流程本身。
type providerSpec struct {
	Path                string
	MaxTokensField      string
	SupportsTemperature bool
	// SupportsStream 是否走 SSE 流式（用于复读守卫）；不支持的走一次性返回
	SupportsStream bool
	// SystemInTopLevel Claude 那种 system 是顶层字段、走 /messages 的格式
	SystemInTopLevel bool
	AuthHeaders      func(apiKey string) map[string]string
}

func bearerAuth(apiKey string) map[string]string {
	if apiKey == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + apiKey}
}

func claudeAuth(apiKey string) map[string]string {
	return map[string]string{
		"x-api-key":         apiKey,
		"anthropic-version": "2023-06-01",
	}
}

var providerSpecs = map[string]providerSpec{
	settings.AiProviderClaude: {
		Path:                "/messages",
		MaxTokensField:      "max_tokens",
		SupportsTemperature: true,
		SystemInTopLevel:    true,
		AuthHeaders:         claudeAuth,
	},
}

// openAICompatibleSpec 默认协议，DeepSeek、通义千问、Ollama 兼容接口、自建服务都走这里
var openAICompatibleSpec = providerSpec{
	Path:                "/chat/completions",
	MaxTokensField:      "max_tokens",
	SupportsTemperature: true,
	SupportsStream:      true,
	AuthHeaders:         bearerAuth,
}

func specFor(provider string) providerSpec {

	if spec, bok := providerSpecs[provider]; bok {
		return spec
	}

	return openAICompatibleSpec
}
