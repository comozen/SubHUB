package danmaku

// SearchCandidate 搜索结果里的一个可匹配条目
type SearchCandidate struct {
	ID         string  // 源站内部 ID
	Title      string  // 标题
	Year       int     // 发行年份，0 表示未知
	TypeName   string  // 类型：动漫/电影/综艺
	Episodes   int     // 总集数，0 表示未知
	ProviderID string  // 源站 ProviderId
	Score      float64 // 匹配打分（0..1），由 matcher 计算
}

// Episode 源站单集信息
type Episode struct {
	ID    string // 该集在源站的 ID（vid）
	Title string // 标题
	Number int  // 集号，0 表示无法解析
}

// DanmakuItem 单条弹幕（归一化后的中间结构）
type DanmakuItem struct {
	ID       string  // 弹幕 ID
	Progress int64   // 出现时间，毫秒
	Mode     int     // 1/2/3/6=滚动, 4=底部, 5=顶部
	FontSize int     // 字号
	Color    uint32  // 颜色
	Created  int64   // 创建时间，Unix 秒
	Pool     int     // 弹幕池
	Author   string  // 用户标识（hash）
	Content  string  // 文字内容
	SourWeight int   // 平台侧权重
}

// Danmaku 一集弹幕
type Danmaku struct {
	Items          []DanmakuItem
	ProviderID     string // 来源站
	SegmentTotal   int    // 分段总数
	SegmentFailed  int    // 失败分段数
	FailedSegments []string // 失败分段名
}

// SearchResult 搜索诊断
type SearchResult struct {
	Candidates []SearchCandidate
	Errors     map[string]string // providerID -> error
}