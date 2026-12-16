package translate_eval

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatStreamParsesUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n")
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"世界\"}}]}\n\n")
		io.WriteString(w, `data: {"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5,"completion_tokens_details":{"reasoning_tokens":3},"prompt_tokens_details":{"cached_tokens":4}}}`+"\n\n")
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	c := &LLMClient{Provider: "qwen", BaseUrl: srv.URL, Model: "m"}
	text, usage, err := c.ChatStream(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("ChatStream error: %v", err)
	}
	if text != "你好世界" {
		t.Fatalf("text = %q", text)
	}
	if usage.PromptTokens != 10 || usage.CompletionTokens != 5 || usage.ReasoningTokens != 3 || usage.CachedInputTokens != 4 {
		t.Fatalf("usage not parsed: %#v", usage)
	}
}

func TestChatStreamDeepSeekCacheField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n")
		io.WriteString(w, `data: {"choices":[],"usage":{"prompt_tokens":8,"completion_tokens":2,"prompt_cache_hit_tokens":6}}`+"\n\n")
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	c := &LLMClient{Provider: "deepseek", BaseUrl: srv.URL, Model: "m"}
	_, usage, err := c.ChatStream(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("ChatStream error: %v", err)
	}
	if usage.CachedInputTokens != 6 {
		t.Fatalf("deepseek cache hit not parsed: %#v", usage)
	}
}

func TestChatStreamStopsOnRepetition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		block := strings.Repeat("A", 32)
		for i := 0; i < 10; i++ {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", block)
		}
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	c := &LLMClient{Provider: "qwen", BaseUrl: srv.URL, Model: "m"}
	text, _, err := c.ChatStream(context.Background(), "sys", "user")
	if !errors.Is(err, ErrRepetitiveOutput) {
		t.Fatalf("want ErrRepetitiveOutput, got %v", err)
	}
	if len(text) == 0 {
		t.Fatal("partial text should be returned on repetition abort")
	}
}

func TestChatStreamFallsBackToNonStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), `"stream":true`) {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error":"stream unsupported"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"回退成功"}}],"usage":{"prompt_tokens":7,"completion_tokens":3}}`)
	}))
	defer srv.Close()

	c := &LLMClient{Provider: "qwen", BaseUrl: srv.URL, Model: "m"}
	text, usage, err := c.ChatStream(context.Background(), "sys", "user")
	if err != nil {
		t.Fatalf("fallback should succeed, got %v", err)
	}
	if text != "回退成功" || usage.PromptTokens != 7 {
		t.Fatalf("fallback result wrong: %q %#v", text, usage)
	}
}

func TestRepetitionGuard(t *testing.T) {
	g := newRepetitionGuard()
	if g.Feed("正常的对白，没有任何重复。") {
		t.Fatal("normal text should not trip the guard")
	}

	g2 := newRepetitionGuard()
	block := strings.Repeat("重复片段", 6) // 24 runes，与守卫块长对齐
	tripped := false
	for i := 0; i < 20; i++ {
		if g2.Feed(block) {
			tripped = true
			break
		}
	}
	if !tripped {
		t.Fatal("repeated block should trip the guard")
	}
}
