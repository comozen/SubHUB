package danmaku

import "context"

// Source 弹幕源接口。每个实现对应一个弹幕平台。
type Source interface {
	// Name 源名称，用于用户界面展示。
	Name() string
	// ProviderID 源内部标识符，会进入落盘文件名。
	ProviderID() string
	// Enabled 是否启用。
	Enabled() bool
	// Search 关键词搜索，返回候选列表。
	Search(ctx context.Context, keyword string) ([]SearchCandidate, error)
	// Episodes 获取候选下所有剧集。
	Episodes(ctx context.Context, candidateID string) ([]Episode, error)
	// Danmaku 获取单集弹幕。
	Danmaku(ctx context.Context, episodeID string) (*Danmaku, error)
}