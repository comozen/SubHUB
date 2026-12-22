package models

import "gorm.io/gorm"

// TaskRecord 一条后台任务记录，按 Kind 区分翻译与时间轴校准，共用状态、进度和错误字段
type TaskRecord struct {
	gorm.Model

	Kind string // translate / timeline_fix

	VideoFPath string
	VideoName  string
	// MovieDir 视频所在目录名，同一部电影换片源后仍能匹配到之前导出的源字幕
	MovieDir    string
	StreamIndex int
	// SubFPath 任务产出的字幕文件，翻译任务写入，时间轴校准任务沿用原文件
	SubFPath string
	// SourceSite 弹幕任务的来源站名（腾讯/哔哩哔哩/…），其他类型为空
	SourceSite string

	// 以下为翻译任务字段
	SourceLang       string
	TargetLang       string
	ModelName        string
	CueCount         int
	PromptTokens     int
	CompletionTokens int
	BatchSize        int
	// SourceSubContent 导出过的源字幕原文，中英对照直接读它，避免再扫一遍视频文件
	SourceSubContent string

	// 执行状态
	Status       string // pending / running / done / failed / cancelled / skipped
	Stage        string // exporting / analyzing / translating / writing / done
	TotalCues    int
	DoneCues     int
	ErrorMessage string
	// ResultMessage 任务成功后的补充说明，时间轴校准的偏移结果放这里
	ResultMessage string
}

// TableName 沿用旧表名，历史翻译记录无需迁移
func (TaskRecord) TableName() string {
	return "translate_records"
}

const (
	TaskKindTranslate   = "translate"
	TaskKindTimelineFix = "timeline_fix"
	TaskKindDanmaku     = "danmaku"
)

const (
	TaskStatusPending   = "pending"
	TaskStatusRunning   = "running"
	TaskStatusDone      = "done"
	TaskStatusFailed    = "failed"
	TaskStatusCancelled = "cancelled"
	// TaskStatusSkipped 拿到了结果但不产出文件，例如弹幕条目过少
	TaskStatusSkipped = "skipped"
)

const (
	TranslateStageExporting   = "exporting"
	TranslateStageAnalyzing   = "analyzing"
	TranslateStageTranslating = "translating"
	TranslateStageWriting     = "writing"
	TranslateStageDone        = "done"
)
