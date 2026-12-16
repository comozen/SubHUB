package translate_eval

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	llmRequestTimeout = 300 * time.Second
	// 流式会持续很久，单独给一个更宽的总时限，靠 ctx 取消兜底
	streamRequestTimeout = 600 * time.Second
	// 整片一次翻译时输出可能上万 token，Claude 必须显式给上限
	defaultClaudeMaxTokens = 32000
	llmMaxRetries          = 3
)

// Usage 单次调用的 token 消耗。Reasoning/Cached 为细分项（OpenAI/DeepSeek/Claude 有的才填）。
type Usage struct {
	PromptTokens      int `json:"prompt_tokens"`
	CompletionTokens  int `json:"completion_tokens"`
	ReasoningTokens   int `json:"reasoning_tokens,omitempty"`    // 推理消耗，包含在 CompletionTokens 内
	CachedInputTokens int `json:"cached_input_tokens,omitempty"` // 命中缓存的输入
}

func (u Usage) Add(other Usage) Usage {
	return Usage{
		PromptTokens:      u.PromptTokens + other.PromptTokens,
		CompletionTokens:  u.CompletionTokens + other.CompletionTokens,
		ReasoningTokens:   u.ReasoningTokens + other.ReasoningTokens,
		CachedInputTokens: u.CachedInputTokens + other.CachedInputTokens,
	}
}

// LLMClient 翻译与评测共用的对话客户端
type LLMClient struct {
	Provider    string
	BaseUrl     string
	APIKey      string
	Model       string
	ProxyUrl    string
	Temperature float64
	MaxTokens   int
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Chat 发送一轮对话，返回回复内容与 token 消耗
func (c *LLMClient) Chat(ctx context.Context, system, user string) (string, Usage, error) {

	spec := specFor(c.Provider)
	if spec.SystemInTopLevel {
		return c.chatMessages(ctx, system, user, spec)
	}

	return c.chatCompletions(ctx, system, user, spec)
}

func (c *LLMClient) chatCompletions(ctx context.Context, system, user string, spec providerSpec) (string, Usage, error) {

	payload := map[string]interface{}{
		"model": c.Model,
		"messages": []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	if spec.SupportsTemperature {
		payload["temperature"] = c.Temperature
	}
	if c.MaxTokens > 0 {
		payload[spec.MaxTokensField] = c.MaxTokens
	}

	body, err := c.post(ctx, spec.Path, payload, spec.AuthHeaders(c.APIKey))
	if err != nil {
		return "", Usage{}, err
	}

	var parsed struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
		Usage openAIUsage `json:"usage"`
	}
	if err = json.Unmarshal(body, &parsed); err != nil {
		return "", Usage{}, err
	}
	if len(parsed.Choices) == 0 {
		return "", Usage{}, fmt.Errorf("empty choices: %s", truncateForError(body))
	}

	return parsed.Choices[0].Message.Content, parsed.Usage.toUsage(), nil
}

func (c *LLMClient) chatMessages(ctx context.Context, system, user string, spec providerSpec) (string, Usage, error) {

	maxTokens := c.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultClaudeMaxTokens
	}

	payload := map[string]interface{}{
		"model":             c.Model,
		spec.MaxTokensField: maxTokens,
		"system":            system,
		"messages":          []chatMessage{{Role: "user", Content: user}},
	}
	if spec.SupportsTemperature {
		payload["temperature"] = c.Temperature
	}

	body, err := c.post(ctx, spec.Path, payload, spec.AuthHeaders(c.APIKey))
	if err != nil {
		return "", Usage{}, err
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens          int `json:"input_tokens"`
			OutputTokens         int `json:"output_tokens"`
			CacheReadInputTokens int `json:"cache_read_input_tokens"`
		} `json:"usage"`
	}
	if err = json.Unmarshal(body, &parsed); err != nil {
		return "", Usage{}, err
	}

	text := strings.Builder{}
	for _, block := range parsed.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if text.Len() == 0 {
		return "", Usage{}, fmt.Errorf("empty content: %s", truncateForError(body))
	}

	return text.String(), Usage{
		PromptTokens:      parsed.Usage.InputTokens,
		CompletionTokens:  parsed.Usage.OutputTokens,
		CachedInputTokens: parsed.Usage.CacheReadInputTokens,
	}, nil
}

func (c *LLMClient) post(ctx context.Context, path string, payload interface{}, extraHeaders map[string]string) ([]byte, error) {

	endpoint := strings.TrimSuffix(strings.TrimSpace(c.BaseUrl), "/") + path
	requestBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= llmMaxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if attempt > 0 {
			time.Sleep(llmRetryDelay(attempt))
		}

		body, retryable, err := c.doPost(ctx, endpoint, requestBytes, extraHeaders)
		if err == nil {
			return body, nil
		}
		if !retryable {
			return nil, err
		}
		lastErr = err
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", llmMaxRetries, lastErr)
}

func llmRetryDelay(attempt int) time.Duration {
	base := time.Second << (attempt - 1)
	return base + time.Duration(rand.Float64()*0.8+0.1)*time.Second
}

func (c *LLMClient) doPost(ctx context.Context, endpoint string, requestBytes []byte, extraHeaders map[string]string) ([]byte, bool, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(requestBytes))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range extraHeaders {
		req.Header.Set(key, value)
	}

	client := &http.Client{Timeout: llmRequestTimeout}
	if c.ProxyUrl != "" {
		proxy, perr := url.Parse(c.ProxyUrl)
		if perr != nil {
			return nil, false, perr
		}
		client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	if resp.StatusCode != http.StatusOK {
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError
		return nil, retryable, fmt.Errorf("HTTP %d %s", resp.StatusCode, truncateForError(body))
	}

	return body, false, nil
}

func truncateForError(body []byte) string {
	const maxLen = 512
	if len(body) <= maxLen {
		return strings.TrimSpace(string(body))
	}
	return strings.TrimSpace(string(body[:maxLen]))
}

// openAIUsage 覆盖 OpenAI 与 DeepSeek 两种 usage 字段形状
type openAIUsage struct {
	PromptTokens            int `json:"prompt_tokens"`
	CompletionTokens        int `json:"completion_tokens"`
	PromptCacheHitTokens    int `json:"prompt_cache_hit_tokens"` // DeepSeek 命中缓存
	CompletionTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
	PromptTokensDetails struct {
		CachedTokens int `json:"cached_tokens"` // OpenAI 命中缓存
	} `json:"prompt_tokens_details"`
}

func (u openAIUsage) toUsage() Usage {
	cached := u.PromptTokensDetails.CachedTokens
	if cached == 0 {
		cached = u.PromptCacheHitTokens
	}
	return Usage{
		PromptTokens:      u.PromptTokens,
		CompletionTokens:  u.CompletionTokens,
		ReasoningTokens:   u.CompletionTokensDetails.ReasoningTokens,
		CachedInputTokens: cached,
	}
}

// ErrRepetitiveOutput 模型输出出现连续复读，已中止流式返回
var ErrRepetitiveOutput = errors.New("repetitive model output")

type streamStatusError struct {
	code int
	body string
}

func (e *streamStatusError) Error() string { return fmt.Sprintf("HTTP %d %s", e.code, e.body) }

// ChatStream 流式获取回复，边收边检测复读；不支持流式的供应商自动降级为 Chat。
func (c *LLMClient) ChatStream(ctx context.Context, system, user string) (string, Usage, error) {
	spec := specFor(c.Provider)
	if !spec.SupportsStream {
		return c.Chat(ctx, system, user)
	}
	return c.chatStream(ctx, system, user, spec)
}

func (c *LLMClient) chatStream(ctx context.Context, system, user string, spec providerSpec) (string, Usage, error) {

	payload := map[string]interface{}{
		"model": c.Model,
		"messages": []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		"stream":         true,
		"stream_options": map[string]interface{}{"include_usage": true},
	}
	if spec.SupportsTemperature {
		payload["temperature"] = c.Temperature
	}
	if c.MaxTokens > 0 {
		payload[spec.MaxTokensField] = c.MaxTokens
	}

	endpoint := strings.TrimSuffix(strings.TrimSpace(c.BaseUrl), "/") + spec.Path
	headers := spec.AuthHeaders(c.APIKey)

	var lastErr error
	for attempt := 0; attempt <= llmMaxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", Usage{}, err
		}
		if attempt > 0 {
			time.Sleep(llmRetryDelay(attempt))
		}

		text, usage, retryable, err := c.doStream(ctx, endpoint, payload, headers)
		if err == nil {
			return text, usage, nil
		}
		if errors.Is(err, ErrRepetitiveOutput) {
			return text, usage, err
		}
		// 首次遇到 4xx（非 429，如服务端不支持 stream/stream_options）→ 降级非流式
		var se *streamStatusError
		if attempt == 0 && errors.As(err, &se) && se.code != http.StatusTooManyRequests && se.code < 500 {
			return c.Chat(ctx, system, user)
		}
		if !retryable {
			return "", usage, err
		}
		lastErr = err
	}
	return "", Usage{}, fmt.Errorf("request failed after %d retries: %w", llmMaxRetries, lastErr)
}

func (c *LLMClient) doStream(ctx context.Context, endpoint string, payload interface{}, headers map[string]string) (string, Usage, bool, error) {

	reqBytes, err := json.Marshal(payload)
	if err != nil {
		return "", Usage{}, false, err
	}

	streamCtx, cancel := context.WithTimeout(ctx, streamRequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(streamCtx, http.MethodPost, endpoint, bytes.NewReader(reqBytes))
	if err != nil {
		return "", Usage{}, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// 流式不设整体 Timeout，避免长生成被截断；由 streamCtx 兜底
	client := &http.Client{}
	if c.ProxyUrl != "" {
		proxy, perr := url.Parse(c.ProxyUrl)
		if perr != nil {
			return "", Usage{}, false, perr
		}
		client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", Usage{}, true, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return "", Usage{}, retryable, &streamStatusError{code: resp.StatusCode, body: truncateForError(body)}
	}

	var sb strings.Builder
	var usage Usage
	guard := newRepetitionGuard()

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Usage *openAIUsage `json:"usage"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		if chunk.Usage != nil {
			usage = chunk.Usage.toUsage()
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content == "" {
				continue
			}
			sb.WriteString(ch.Delta.Content)
			if guard.Feed(ch.Delta.Content) {
				return sb.String(), usage, false, ErrRepetitiveOutput
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return sb.String(), usage, true, err
	}
	if sb.Len() == 0 {
		return "", usage, false, fmt.Errorf("empty streamed content")
	}
	return sb.String(), usage, false, nil
}

// repetitionGuard 检测尾部是否出现「同一段连续重复 4 次」，判断模型陷入复读
type repetitionGuard struct {
	tail []rune
}

const (
	repeatTailMax = 640
	repeatRepeats = 4
)

var repeatBlockSizes = []int{24, 48, 96}

func newRepetitionGuard() *repetitionGuard { return &repetitionGuard{} }

// Feed 追加一段增量，返回 true 表示检测到复读
func (g *repetitionGuard) Feed(delta string) bool {
	g.tail = append(g.tail, []rune(delta)...)
	if len(g.tail) > repeatTailMax {
		g.tail = g.tail[len(g.tail)-repeatTailMax:]
	}

	n := len(g.tail)
	for _, blk := range repeatBlockSizes {
		need := blk * repeatRepeats
		if n < need {
			continue
		}
		seg := g.tail[n-need:]
		repeated := true
		for rep := 1; rep < repeatRepeats && repeated; rep++ {
			for k := 0; k < blk; k++ {
				if seg[rep*blk+k] != seg[k] {
					repeated = false
					break
				}
			}
		}
		if repeated {
			return true
		}
	}
	return false
}
