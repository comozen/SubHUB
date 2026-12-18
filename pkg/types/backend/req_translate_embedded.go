package backend

import "time"

type ReqTranslateEmbedded struct {
	VideoFPath   string `json:"video_f_path"`
	StreamIndex  int    `json:"stream_index"`
	OutputFormat string `json:"output_format"` // srt 单语或 ass 双语，留空按 srt
}

type ReplyTranslateEmbedded struct {
	RecordID  uint   `json:"record_id"`
	TotalCues int    `json:"total_cues"`
	Status    string `json:"status"`
}

type ReplyTaskAccepted struct {
	TaskID uint   `json:"task_id"`
	Status string `json:"status"`
}

type ReplyTaskRecord struct {
	ID               uint      `json:"id"`
	Kind             string    `json:"kind"`
	VideoName        string    `json:"video_name"`
	VideoFPath       string    `json:"video_f_path,omitempty"`
	SubFPath         string    `json:"sub_f_path,omitempty"`
	SubName          string    `json:"sub_name,omitempty"`
	SourceSite       string    `json:"source_site,omitempty"`
	PosterUrl        string    `json:"poster_url,omitempty"`
	PosterThumbUrl   string    `json:"poster_thumb_url,omitempty"`
	SourceLang       string    `json:"source_lang"`
	TargetLang       string    `json:"target_lang"`
	CueCount         int       `json:"cue_count"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	Status           string    `json:"status"`
	Stage            string    `json:"stage"`
	TotalCues        int       `json:"total_cues"`
	DoneCues         int       `json:"done_cues"`
	BatchSize        int       `json:"batch_size"`
	ErrorMessage     string    `json:"error_message,omitempty"`
	ResultMessage    string    `json:"result_message,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

const (
	CompareStatusPreparing = "preparing"
	CompareStatusReady     = "ready"
)

// ReplyTaskList 任务列表分页结果，按 id 倒序，has_more 表示还有更早的记录
type ReplyTaskList struct {
	Tasks   []ReplyTaskRecord `json:"tasks"`
	HasMore bool              `json:"has_more"`
}

// ReplyTaskCleanup 清理失效任务的结果，cleaned 为本次删除的任务记录数
type ReplyTaskCleanup struct {
	Cleaned int `json:"cleaned"`
}

type TranslateCompareCue struct {
	Start  string `json:"start"`
	End    string `json:"end"`
	Source string `json:"source"`
	Target string `json:"target"`
}

// TranslateCompareWarning 对照浮层里展示的单条质量问题（现算，不落库）
type TranslateCompareWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ReplyTaskCompare struct {
	VideoName  string                    `json:"video_name"`
	SourceLang string                    `json:"source_lang"`
	TargetLang string                    `json:"target_lang"`
	Status     string                    `json:"status"`
	Cues       []TranslateCompareCue     `json:"cues"`
	Warnings   []TranslateCompareWarning `json:"warnings"`
}
