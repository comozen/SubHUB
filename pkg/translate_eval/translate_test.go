package translate_eval

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseTranslateReply(t *testing.T) {

	reply := `[{"i":0,"zh":"你好"},{"i":1,"zh":"世界"}]`

	texts, missing, err := parseTranslateReply(reply, 2)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(texts) != 2 || texts[0] != "你好" || texts[1] != "世界" {
		t.Fatalf("unexpected texts: %#v", texts)
	}
	if len(missing) != 0 {
		t.Fatalf("want no missing, got %v", missing)
	}
}

func TestParseTranslateReplyWithCodeFence(t *testing.T) {

	reply := "```json\n[{\"i\":0,\"zh\":\"你好\"}]\n```"

	texts, missing, err := parseTranslateReply(reply, 1)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(texts) != 1 || texts[0] != "你好" || len(missing) != 0 {
		t.Fatalf("unexpected result: %#v %v", texts, missing)
	}
}

func TestParseTranslateReplyKeepsBracketInsideText(t *testing.T) {

	reply := `[{"i":0,"zh":"数组[0]和列表[1]"}]`

	texts, _, err := parseTranslateReply(reply, 1)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(texts) != 1 || texts[0] != "数组[0]和列表[1]" {
		t.Fatalf("unexpected texts: %#v", texts)
	}
}

func TestParseTranslateReplyReportsMissing(t *testing.T) {

	reply := `[{"i":0,"zh":"你好"}]`

	texts, missing, err := parseTranslateReply(reply, 3)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if texts[0] != "你好" {
		t.Errorf("unexpected texts: %#v", texts)
	}
	if len(missing) != 2 || missing[0] != 1 || missing[1] != 2 {
		t.Fatalf("want missing [1 2], got %v", missing)
	}
}

func TestParseTranslateReplyTreatsEmptyTextAsMissing(t *testing.T) {

	reply := `[{"i":0,"zh":""},{"i":1,"zh":"世界"}]`

	_, missing, err := parseTranslateReply(reply, 2)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(missing) != 1 || missing[0] != 0 {
		t.Fatalf("want missing [0], got %v", missing)
	}
}

func TestParseTranslateReplyRejectsDuplicateIndex(t *testing.T) {

	reply := `[{"i":0,"zh":"甲"},{"i":0,"zh":"乙"}]`

	if _, _, err := parseTranslateReply(reply, 2); err == nil {
		t.Fatal("want error on duplicated index")
	}
}

func TestParseTranslateReplyRejectsOutOfRangeIndex(t *testing.T) {

	reply := `[{"i":5,"zh":"你好"}]`

	if _, _, err := parseTranslateReply(reply, 2); err == nil {
		t.Fatal("want error on out-of-range index")
	}
}

func TestParseTranslateReplyWithoutArray(t *testing.T) {

	if _, _, err := parseTranslateReply("抱歉，我无法翻译。", 1); err == nil {
		t.Fatal("want error when reply has no json array")
	}
}

func TestParseTranslateReplyRecoversTruncatedJSON(t *testing.T) {

	// 最后一条被 max_tokens 截断
	reply := `[{"i":0,"zh":"你好"},{"i":1,"zh":"世界"},{"i":2,"zh":"半截`

	texts, missing, err := parseTranslateReply(reply, 3)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if texts[0] != "你好" || texts[1] != "世界" {
		t.Errorf("recovered texts wrong: %#v", texts)
	}
	if len(missing) != 1 || missing[0] != 2 {
		t.Fatalf("want missing [2], got %v", missing)
	}
}

func TestParseTranslateReplyRecoversWhenBraceInsideString(t *testing.T) {

	// 截断点前的字符串里带 }，第一次补 ] 会失败，需要退到更早的对象边界
	reply := `[{"i":0,"zh":"甲"},{"i":1,"zh":"带}的`

	_, missing, err := parseTranslateReply(reply, 2)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(missing) != 1 || missing[0] != 1 {
		t.Fatalf("want missing [1], got %v", missing)
	}
}

func TestParseTranslateReplyFailsWithoutAnyCompleteItem(t *testing.T) {

	reply := `[{"i":0,"zh":"半截`

	if _, _, err := parseTranslateReply(reply, 1); err == nil {
		t.Fatal("want error when no complete item can be recovered")
	}
}

func TestBuildTranslateUserListsAllCues(t *testing.T) {

	source := []Cue{{Text: "Ask Rick yourself."}, {Text: "Fine."}}

	user := buildTranslateUser(source, nil)

	if strings.Contains(user, `"i":0`) == false || strings.Contains(user, `"i":1`) == false {
		t.Errorf("every cue should be listed with its index: %s", user)
	}
	if strings.Contains(user, "Ask Rick yourself.") == false || strings.Contains(user, "Fine.") == false {
		t.Errorf("cue text missing from prompt: %s", user)
	}
}

func TestBuildTranslateUserNoPlaceholderNoteOnCleanText(t *testing.T) {

	user := buildTranslateUser([]Cue{{Text: "Hello world"}}, nil)

	if strings.Contains(user, "受保护占位符") {
		t.Errorf("clean text should not get placeholder note: %s", user)
	}
}

func TestBuildTranslateUserAddsPlaceholderNote(t *testing.T) {

	user := buildTranslateUser([]Cue{{Text: "__ST_TAG_0__Hello__ST_TAG_1__"}}, nil)

	if !strings.Contains(user, "受保护占位符") {
		t.Errorf("placeholder text should get a preserve note: %s", user)
	}
}

func TestBuildTranslateUserEscapesQuotesInCue(t *testing.T) {

	target := []Cue{{Text: `He said "take the job".`}}

	user := buildTranslateUser(target, nil)

	cueLine := ""
	for _, line := range strings.Split(user, "\n") {
		if strings.Contains(line, `"en":`) {
			cueLine = line
			break
		}
	}
	if cueLine == "" {
		t.Fatalf("no cue line in prompt: %s", user)
	}

	start := strings.Index(cueLine, "{")
	end := strings.LastIndex(cueLine, "}")
	parsed := struct {
		En string `json:"en"`
	}{}
	if err := json.Unmarshal([]byte(cueLine[start:end+1]), &parsed); err != nil {
		t.Fatalf("cue line is not valid json: %v, line: %s", err, cueLine)
	}
	if parsed.En != `He said "take the job".` {
		t.Errorf("cue text not preserved through escaping: %q", parsed.En)
	}
}
