package translate_eval

import (
	"strings"
	"testing"
)

func TestProtectTextNoMatch(t *testing.T) {
	text := "Hello world"
	protected, tokens := protectText(text)
	if protected != text || tokens != nil {
		t.Fatalf("no-match case altered: %q %v", protected, tokens)
	}
}

func TestProtectTextItalicTag(t *testing.T) {
	text := "<i>Hello</i>"
	protected, tokens := protectText(text)
	if len(tokens) != 2 {
		t.Fatalf("want 2 tokens, got %d", len(tokens))
	}
	if tokens[0].Raw != "<i>" || tokens[0].Kind != TokenTag {
		t.Errorf("token 0: %v", tokens[0])
	}
	if tokens[1].Raw != "</i>" || tokens[1].Kind != TokenTag {
		t.Errorf("token 1: %v", tokens[1])
	}
	if strings.Contains(protected, "<i>") || strings.Contains(protected, "</i>") {
		t.Errorf("tags not protected: %q", protected)
	}
	if !strings.Contains(protected, "__ST_TAG_0__") || !strings.Contains(protected, "__ST_TAG_1__") {
		t.Errorf("placeholders missing: %q", protected)
	}
}

func TestProtectTextURL(t *testing.T) {
	text := "Visit https://example.com/page?x=1 for info"
	protected, tokens := protectText(text)
	if len(tokens) != 1 || tokens[0].Kind != TokenURL {
		t.Fatalf("unexpected tokens: %v", tokens)
	}
	if strings.Contains(protected, "https://") {
		t.Errorf("URL not protected: %q", protected)
	}
	if !strings.Contains(protected, "__ST_URL_0__") {
		t.Errorf("placeholder missing: %q", protected)
	}
}

func TestProtectTextEmail(t *testing.T) {
	text := "Contact a.b+c@example.co.uk"
	protected, tokens := protectText(text)
	if len(tokens) != 1 || tokens[0].Kind != TokenEmail {
		t.Fatalf("unexpected tokens: %v", tokens)
	}
	if strings.Contains(protected, "@") {
		t.Errorf("email not protected: %q", protected)
	}
}

func TestProtectTextMixed(t *testing.T) {
	text := "<i>Go to</i> https://x.io or email me@x.io"
	protected, tokens := protectText(text)
	if len(tokens) != 4 {
		t.Fatalf("want 4 tokens, got %d: %v", len(tokens), tokens)
	}
	// 顺序：<i>, </i>, URL, email
	kinds := []ProtectedTokenKind{TokenTag, TokenTag, TokenURL, TokenEmail}
	for i, want := range kinds {
		if tokens[i].Kind != want {
			t.Errorf("token %d: want %s, got %s", i, want, tokens[i].Kind)
		}
	}
	if strings.Contains(protected, "<i>") || strings.Contains(protected, "https://") || strings.Contains(protected, "@") {
		t.Errorf("original content leaked through: %q", protected)
	}
}

func TestRestoreValid(t *testing.T) {
	text := "<i>Hello</i>"
	protected, tokens := protectText(text)
	translated := strings.Replace(protected, "Hello", "你好", 1)
	restored, err := restoreProtectedTokens(translated, tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if restored != "<i>你好</i>" {
		t.Fatalf("want <i>你好</i>, got %q", restored)
	}
}

func TestRestoreMissingPlaceholder(t *testing.T) {
	_, tokens := protectText("<i>Hello</i>")
	_, err := restoreProtectedTokens("你好", tokens)
	if err == nil {
		t.Fatal("want error when placeholders are missing")
	}
}

func TestRestoreWrongOrder(t *testing.T) {
	text := "<i>A</i><b>B</b>"
	_, tokens := protectText(text)
	// 故意交换顺序
	swapped := "__ST_TAG_1__B__ST_TAG_0__A"
	_, err := restoreProtectedTokens(swapped, tokens)
	if err == nil {
		t.Fatal("want error when placeholders are out of order")
	}
}

func TestRestoreEmptyTokens(t *testing.T) {
	out, err := restoreProtectedTokens("你好", nil)
	if err != nil || out != "你好" {
		t.Fatalf("nil tokens should pass through: %q %v", out, err)
	}
}

func TestProtectTextKeepsParenthesesAndFullwidthBrackets(t *testing.T) {
	// ()、【】、♪♫ 不在保护范围，应保留原文交给模型翻译
	for _, s := range []string{"(whispering)", "【字幕组】", "♪ la la ♪"} {
		protected, tokens := protectText(s)
		if len(tokens) != 0 || protected != s {
			t.Errorf("%q should NOT be protected, got %q %#v", s, protected, tokens)
		}
	}
}
