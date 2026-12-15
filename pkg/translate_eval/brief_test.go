package translate_eval

import (
	"strings"
	"testing"
)

func TestSelectBriefCuesShortFile(t *testing.T) {
	cues := make([]Cue, 5)
	for i := range cues {
		cues[i].Text = "x"
	}
	samples := selectBriefCues(cues)
	if len(samples) != 5 {
		t.Fatalf("short file should be returned whole, got %d", len(samples))
	}
}

func TestSelectBriefCuesIncludesRareClusteredName(t *testing.T) {
	// 1000 条，基础采样步长 5，命中下标 0,5,10,...
	// 名字只在 311/312/313 出现，全部不在网格上；必须被首次出现 cue 并入
	cues := make([]Cue, 1000)
	for i := range cues {
		cues[i].Text = "just some dialogue here"
	}
	for _, idx := range []int{311, 312, 313} {
		cues[idx].Text = "Curtis walks in"
	}

	samples := selectBriefCues(cues)

	found := false
	for _, c := range samples {
		if strings.Contains(c.Text, "Curtis") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("recurring name Curtis should be force-included in brief samples")
	}
}

func TestSelectBriefCuesIgnoresCommonCapitalizedWords(t *testing.T) {
	// Okay 句首大写但属普通词，不应触发强制并入
	cues := make([]Cue, 1000)
	for i := range cues {
		cues[i].Text = "filler line"
	}
	for _, idx := range []int{311, 512, 713} {
		cues[idx].Text = "Okay let's go"
	}

	samples := selectBriefCues(cues)
	// 只应有基础采样，没有因 Okay 额外并入的 cue
	if len(samples) != briefSampleSize {
		t.Fatalf("common word should not add cues, want %d got %d", briefSampleSize, len(samples))
	}
}

func TestParseBriefReply(t *testing.T) {
	reply := `{"characters":[{"source":"Rick","preferredTranslation":"瑞克"}],"glossary":[]}`
	brief, err := parseBriefReply(reply)
	if err != nil {
		t.Fatalf("parseBriefReply error: %v", err)
	}
	if len(brief.Characters) != 1 || brief.Characters[0].Source != "Rick" {
		t.Fatalf("unexpected brief: %#v", brief)
	}
}

func TestParseBriefReplyWithCodeFence(t *testing.T) {
	reply := "```json\n{\"characters\":[],\"glossary\":[]}\n```"
	brief, err := parseBriefReply(reply)
	if err != nil {
		t.Fatalf("parseBriefReply error: %v", err)
	}
	if len(brief.Characters) != 0 {
		t.Fatalf("want empty, got %#v", brief)
	}
}

func TestParseBriefReplyDropsEmptyTranslations(t *testing.T) {
	reply := `{"characters":[{"source":"Rick","preferredTranslation":""},{"source":"","preferredTranslation":"莫蒂"},{"source":"Morty","preferredTranslation":"莫蒂"}],"glossary":[]}`
	brief, err := parseBriefReply(reply)
	if err != nil {
		t.Fatalf("parseBriefReply error: %v", err)
	}
	if len(brief.Characters) != 1 || brief.Characters[0].Source != "Morty" {
		t.Fatalf("empty entries should be dropped, got: %#v", brief.Characters)
	}
}

func TestParseBriefReplyInvalidJSON(t *testing.T) {
	_, err := parseBriefReply("not json at all")
	if err == nil {
		t.Fatal("want error for invalid brief JSON")
	}
}

func TestFormatBriefNil(t *testing.T) {
	s := FormatBrief(nil)
	if s != "" {
		t.Fatalf("nil brief should be empty, got %q", s)
	}
}

func TestFormatBriefEmpty(t *testing.T) {
	brief := &TranslationBrief{}
	s := FormatBrief(brief)
	if s != "" {
		t.Fatalf("empty brief should be empty, got %q", s)
	}
}

func TestFormatBriefWithCharacters(t *testing.T) {
	brief := &TranslationBrief{
		Characters: []BriefEntry{
			{Source: "Rick", PreferredTranslation: "瑞克", Aliases: []string{"里奇"}},
		},
		Glossary: []BriefEntry{
			{Source: "Sanctuary", PreferredTranslation: "庇护所"},
		},
	}
	s := FormatBrief(brief)
	if !strings.Contains(s, "瑞克") || !strings.Contains(s, "庇护所") || !strings.Contains(s, "里奇") {
		t.Fatalf("formatted brief missing expected content: %q", s)
	}
	if !strings.Contains(s, "角色译名") || !strings.Contains(s, "术语表") {
		t.Fatalf("formatted brief missing section headers: %q", s)
	}
}
