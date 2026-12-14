package danmaku

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// MgtvSource 芒果TV弹幕源
type MgtvSource struct {
	enabled bool
	log     *logrus.Logger
	client  *resty.Client
	mu      sync.Mutex
	lastReq time.Time
}

const (
	mgtvName       = "芒果TV"
	mgtvProviderID = "MgtvID"
)

func NewMgtvSource(log *logrus.Logger) *MgtvSource {
	client := newClient(log, "https://www.mgtv.com/", "https://www.mgtv.com/")
	return &MgtvSource{enabled: true, log: log, client: client}
}

func (s *MgtvSource) Name() string       { return mgtvName }
func (s *MgtvSource) ProviderID() string { return mgtvProviderID }
func (s *MgtvSource) Enabled() bool      { return s.enabled }
func (s *MgtvSource) Close()             {}

// ---- 限速（插件 _mgtvApiMinInterval = 500ms）----

func (s *MgtvSource) rateLimit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := time.Since(s.lastReq); d < 500*time.Millisecond {
		time.Sleep(500*time.Millisecond - d)
	}
	s.lastReq = time.Now()
}

// ---- 搜索 ----

type mgtvSearchResp struct {
	Code int              `json:"code"`
	Data mgtvSearchData   `json:"data"`
}

type mgtvSearchData struct {
	Suggest []mgtvSuggestion `json:"suggest"`
}

// mgtvSuggestion 对应 MgtvSearchSuggestion。cid/id/year/type 可能是字符串或数字，
// 用 interface{} 接收后按标量值处理。
type mgtvSuggestion struct {
	Cid       interface{} `json:"cid"`
	ID        interface{} `json:"id"`
	URL       string      `json:"url"`
	Title     string      `json:"title"`
	ShowTitle string      `json:"showTitle"`
	Hit       string      `json:"hit"`
	Type      interface{} `json:"type"`
	TypeName  string      `json:"typeName"`
	JumpKind  string      `json:"jumpKind"`
	Year      interface{} `json:"year"`
	Video     interface{} `json:"video"`
	Videos    interface{} `json:"videos"`
	VideoList interface{} `json:"videoList"`
}

var (
	mgtvHTMLTagRe    = regexp.MustCompile(`<[^>]*>`)
	mgtvWhitespaceRe = regexp.MustCompile(`\s+`)
	mgtvCollectionRe = regexp.MustCompile(`(?i)^/b/(\d+)/\d+(?:[/?.]|$)`)
	mgtvHubRe        = regexp.MustCompile(`(?i)^/h/(\d+)(?:[/?.]|$)`)
)

const (
	mgtvMaxCollectionIDLen = 20
	mgtvMaxTitleLen        = 256
	mgtvMaxSuggestions     = 100
	mgtvMaxNestedURLs      = 20
)

func (s *MgtvSource) Search(ctx context.Context, keyword string) ([]SearchCandidate, error) {
	normalized := mgtvNormalizeKeyword(keyword)
	if normalized == "" {
		return nil, nil
	}
	enc := url.QueryEscape(normalized)
	searchURL := fmt.Sprintf("https://mobileso.bz.mgtv.com/pc/suggest/v1?q=%s&src=mgtv", enc)

	var resp mgtvSearchResp
	for attempt := 0; attempt < 2; attempt++ {
		s.rateLimit()
		r, err := s.client.R().
			SetContext(ctx).
			SetResult(&resp).
			Get(searchURL)
		if err != nil {
			return nil, fmt.Errorf("mgtv search: %w", err)
		}
		if r.StatusCode() != http.StatusOK {
			status := r.StatusCode()
			if attempt == 0 && mgtvIsRetryableStatus(status) {
				delay := mgtvRetryAfterDelay(r)
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(delay):
				}
				continue
			}
			return nil, fmt.Errorf("mgtv search http %d", status)
		}
		if resp.Code != 200 {
			return nil, fmt.Errorf("mgtv search code=%d", resp.Code)
		}
		break
	}

	return mgtvNormalizeSuggestions(resp.Data.Suggest), nil
}

func mgtvIsRetryableStatus(status int) bool {
	return status == 429 || status == 502 || status == 503 || status == 504
}

func mgtvRetryAfterDelay(r *resty.Response) time.Duration {
	ra := r.Header().Get("Retry-After")
	if ra == "" {
		return 0
	}
	if sec, err := strconv.Atoi(strings.TrimSpace(ra)); err == nil && sec >= 0 {
		d := time.Duration(sec) * time.Second
		if d > 2*time.Second {
			d = 2 * time.Second
		}
		return d
	}
	if t, err := http.ParseTime(ra); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0
		}
		if d > 2*time.Second {
			d = 2 * time.Second
		}
		return d
	}
	return 0
}

func mgtvNormalizeKeyword(keyword string) string {
	parts := strings.Fields(strings.TrimSpace(keyword))
	if len(parts) == 0 {
		return ""
	}
	return strings.ToLower(strings.Join(parts, " "))
}

// mgtvScalarValue 将 JSON 标量（string / number）转为字符串。
func mgtvScalarValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case json.Number:
		return val.String()
	}
	return ""
}

// mgtvNormalizePositiveID 只接受纯数字、≤20位、去前导零。
func mgtvNormalizePositiveID(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || len(trimmed) > mgtvMaxCollectionIDLen {
		return ""
	}
	for _, c := range trimmed {
		if c < '0' || c > '9' {
			return ""
		}
	}
	trimmed = strings.TrimLeft(trimmed, "0")
	if trimmed == "" {
		return ""
	}
	return trimmed
}

func mgtvParseYear(v interface{}) int {
	text := mgtvScalarValue(v)
	if len(text) != 4 {
		return 0
	}
	year, err := strconv.Atoi(text)
	if err != nil || year < 1900 || year > 2100 {
		return 0
	}
	return year
}

func mgtvToPlainText(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	plain := mgtvHTMLTagRe.ReplaceAllString(value, " ")
	plain = mgtvDecodeHTMLEntities(plain)
	// 去除控制字符
	var b strings.Builder
	for _, r := range plain {
		if r >= 32 || r == '\t' || r == '\n' || r == '\r' {
			b.WriteRune(r)
		}
	}
	plain = mgtvWhitespaceRe.ReplaceAllString(b.String(), " ")
	plain = strings.TrimSpace(plain)
	if len(plain) > mgtvMaxTitleLen {
		plain = plain[:mgtvMaxTitleLen]
	}
	return plain
}

// mgtvDecodeHTMLEntities 解码常见 HTML 实体（移植 WebUtility.HtmlDecode 的常用部分）。
func mgtvDecodeHTMLEntities(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&apos;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return s
}

func mgtvFirstPlainTitle(values ...string) string {
	for _, v := range values {
		t := mgtvToPlainText(v)
		if t != "" {
			return t
		}
	}
	return ""
}

func mgtvIsExplicitNonMedia(sug mgtvSuggestion) bool {
	kind := strings.ToLower(strings.TrimSpace(sug.TypeName))
	if kind == "" {
		kind = strings.ToLower(strings.TrimSpace(sug.JumpKind))
	}
	switch kind {
	case "person", "artist", "navigation", "nav", "keyword", "topic",
		"人物", "艺人", "导航":
		return true
	}
	return false
}

// mgtvResolveCollectionID 从 cid/id/URL/嵌套视频列表中提取 collection id。
func mgtvResolveCollectionID(sug mgtvSuggestion) string {
	if id := mgtvNormalizePositiveID(mgtvScalarValue(sug.Cid)); id != "" {
		return id
	}
	if id := mgtvNormalizePositiveID(mgtvScalarValue(sug.ID)); id != "" {
		return id
	}
	if id := mgtvCollectionIDFromURL(sug.URL); id != "" {
		return id
	}
	for _, nested := range []interface{}{sug.Video, sug.Videos, sug.VideoList} {
		for i, u := range mgtvEnumerateURLs(nested, 0) {
			if i >= mgtvMaxNestedURLs {
				break
			}
			if id := mgtvCollectionIDFromURL(u); id != "" {
				return id
			}
		}
	}
	return ""
}

func mgtvCollectionIDFromURL(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	normalized := strings.TrimSpace(value)
	if strings.HasPrefix(normalized, "//") {
		normalized = "https:" + normalized
	}
	u, err := url.Parse(normalized)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host != "mgtv.com" && !strings.HasSuffix(host, ".mgtv.com") {
		return ""
	}
	path := u.Path
	if m := mgtvCollectionRe.FindStringSubmatch(path); m != nil {
		return mgtvNormalizePositiveID(m[1])
	}
	if m := mgtvHubRe.FindStringSubmatch(path); m != nil {
		return mgtvNormalizePositiveID(m[1])
	}
	return ""
}

// mgtvEnumerateURLs 递归提取嵌套 JSON 中的 url 字段（深度≤2）。
func mgtvEnumerateURLs(value interface{}, depth int) []string {
	if depth > 2 || value == nil {
		return nil
	}
	var urls []string
	switch v := value.(type) {
	case []interface{}:
		for _, child := range v {
			urls = append(urls, mgtvEnumerateURLs(child, depth+1)...)
		}
	case map[string]interface{}:
		for key, val := range v {
			lower := strings.ToLower(key)
			if lower == "url" {
				if s, ok := val.(string); ok {
					urls = append(urls, s)
				}
			} else if depth < 2 && (lower == "list" || lower == "video" || lower == "videos") {
				urls = append(urls, mgtvEnumerateURLs(val, depth+1)...)
			}
		}
	}
	return urls
}

// mgtvNormalizeSuggestions 移植 MgtvSuggestionNormalizer.Normalize。
func mgtvNormalizeSuggestions(suggestions []mgtvSuggestion) []SearchCandidate {
	var candidates []SearchCandidate
	byID := make(map[string]int) // id -> index in candidates
	for i, sug := range suggestions {
		if i >= mgtvMaxSuggestions {
			break
		}
		if mgtvIsExplicitNonMedia(sug) {
			continue
		}
		id := mgtvResolveCollectionID(sug)
		title := mgtvFirstPlainTitle(sug.Title, sug.ShowTitle, sug.Hit)
		if id == "" || title == "" {
			continue
		}
		category := mgtvToPlainText(sug.TypeName)
		year := mgtvParseYear(sug.Year)
		if idx, exists := byID[id]; exists {
			// 保留首次出现的位置和标题，后续重复仅补充安全元数据
			if candidates[idx].Year == 0 && year != 0 {
				candidates[idx].Year = year
			}
			if candidates[idx].TypeName == "" && category != "" {
				candidates[idx].TypeName = category
			}
			continue
		}
		c := SearchCandidate{
			ID:         id,
			Title:      title,
			Year:       year,
			TypeName:   category,
			ProviderID: mgtvProviderID,
		}
		byID[id] = len(candidates)
		candidates = append(candidates, c)
	}
	return candidates
}

// ---- 剧集列表 ----

type mgtvEpisodeListResp struct {
	Data mgtvEpisodeListData `json:"data"`
}

type mgtvEpisodeListData struct {
	Total    int               `json:"total"`
	Tabs     []mgtvEpisodeTab  `json:"tab_m"`
	PageNo   int               `json:"pageNo"`
	PageSize int               `json:"pageSize"`
	List     []mgtvEpisodeItem `json:"list"`
}

type mgtvEpisodeTab struct {
	Month string `json:"m"`
}

type mgtvEpisodeItem struct {
	SourceClipID string `json:"src_clip_id"`
	ClipID       string `json:"clip_id"`
	Title        string `json:"t1"`
	Title2       string `json:"t2"`
	Time         string `json:"time"`
	VideoID      string `json:"video_id"`
	ContentType  string `json:"contentType"`
}

func (s *MgtvSource) Episodes(ctx context.Context, candidateID string) ([]Episode, error) {
	if candidateID == "" {
		return nil, fmt.Errorf("mgtv episodes: empty candidateID")
	}
	var allItems []mgtvEpisodeItem
	month := ""
	idx := 0
	total := 0
	for {
		s.rateLimit()
		reqURL := fmt.Sprintf(
			"https://pcweb.api.mgtv.com/variety/showlist?allowedRC=1&collection_id=%s&month=%s&page=1&_support=10000000",
			candidateID, url.QueryEscape(month))
		var resp mgtvEpisodeListResp
		r, err := s.client.R().SetContext(ctx).SetResult(&resp).Get(reqURL)
		if err != nil {
			return nil, fmt.Errorf("mgtv episodes: %w", err)
		}
		if r.StatusCode() != http.StatusOK {
			return nil, fmt.Errorf("mgtv episodes http %d", r.StatusCode())
		}
		if resp.Data.List != nil {
			for _, item := range resp.Data.List {
				if item.SourceClipID == candidateID {
					allItems = append(allItems, item)
				}
			}
			total = len(resp.Data.Tabs)
			idx++
			if idx < total {
				month = resp.Data.Tabs[idx].Month
			} else {
				month = ""
			}
		}
		time.Sleep(300 * time.Millisecond)
		if idx >= total || month == "" {
			break
		}
	}

	// 按 video_id 排序（与插件 OrderBy(x => x.VideoId) 一致）
	sort.Slice(allItems, func(i, j int) bool {
		return allItems[i].VideoID < allItems[j].VideoID
	})

	var eps []Episode
	for _, item := range allItems {
		if item.VideoID == "" {
			continue
		}
		title := item.Title
		if title == "" {
			title = item.Title2
		}
		number := mgtvExtractEpisodeNumber(item.Title2)
		if number == 0 {
			number = mgtvExtractEpisodeNumber(item.Title)
		}
		// Danmaku 需要 cid+vid，编码为 "cid:vid"
		eps = append(eps, Episode{
			ID:     candidateID + ":" + item.VideoID,
			Title:  title,
			Number: number,
		})
	}
	return eps, nil
}

var mgtvEpisodeNumRe = regexp.MustCompile(`\d+`)

func mgtvExtractEpisodeNumber(title string) int {
	if title == "" {
		return 0
	}
	m := mgtvEpisodeNumRe.FindString(title)
	if m == "" {
		return 0
	}
	n, _ := strconv.Atoi(m)
	return n
}

// ---- 弹幕 ----

type mgtvCtlBarrageResp struct {
	Data mgtvCtlBarrage `json:"data"`
}

type mgtvCtlBarrage struct {
	CdnList    string `json:"cdn_list"`
	CdnVersion string `json:"cdn_version"`
}

func mgtvCdnHost(cdnList string) string {
	if cdnList == "" {
		return "bullet-ali.hitv.com"
	}
	for _, host := range strings.Split(cdnList, ",") {
		if !strings.Contains(host, "-ws") {
			return host
		}
	}
	return "bullet-ali.hitv.com"
}

type mgtvVideoInfoResp struct {
	Data mgtvVideoInfoData `json:"data"`
}

type mgtvVideoInfoData struct {
	Info mgtvVideoInfo `json:"info"`
}

type mgtvVideoInfo struct {
	VideoID string `json:"videoId"`
	Title   string `json:"title"`
	Time    string `json:"time"`
	Year    int    `json:"year"`
}

// mgtvTotalMinutes 从 "HH:MM:SS" 或 "MM:SS" 计算总分钟数（向上取整）。
func mgtvTotalMinutes(timeStr string) int {
	if timeStr == "" {
		return 0
	}
	parts := strings.Split(timeStr, ":")
	switch len(parts) {
	case 2:
		m, _ := strconv.ParseFloat(parts[0], 64)
		s, _ := strconv.ParseFloat(parts[1], 64)
		return int((m*60 + s + 59) / 60)
	case 3:
		h, _ := strconv.ParseFloat(parts[0], 64)
		m, _ := strconv.ParseFloat(parts[1], 64)
		s, _ := strconv.ParseFloat(parts[2], 64)
		return int((h*3600 + m*60 + s + 59) / 60)
	}
	return 0
}

type mgtvSegmentResp struct {
	Data mgtvSegmentData `json:"data"`
}

type mgtvSegmentData struct {
	Next     int              `json:"next"`
	Interval int              `json:"interval"`
	Items    []mgtvCommentItem `json:"items"`
}

type mgtvCommentItem struct {
	ID      int64            `json:"id"`
	Ids     string           `json:"ids"`
	Type    int              `json:"type"`
	UID     int64            `json:"uid"`
	UUID    string           `json:"uuid"`
	Content string           `json:"content"`
	Time    int64            `json:"time"`
	Color   *mgtvCommentColor `json:"v2_color"`
}

type mgtvCommentColor struct {
	ColorLeft  *mgtvColorRGB `json:"color_left"`
	ColorRight *mgtvColorRGB `json:"color_right"`
}

type mgtvColorRGB struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

func mgtvCommentToItem(c mgtvCommentItem) *DanmakuItem {
	if c.Content == "" {
		return nil
	}
	mode := 1
	switch c.Type {
	case 1:
		mode = 5 // 顶部
	case 2:
		mode = 4 // 底部
	}
	color := uint32(0xFFFFFF)
	if c.Color != nil && c.Color.ColorLeft != nil {
		cl := c.Color.ColorLeft
		color = uint32(cl.R<<16 | cl.G<<8 | cl.B)
	}
	return &DanmakuItem{
		ID:         strconv.FormatInt(c.ID, 10),
		Progress:   c.Time,
		Mode:       mode,
		FontSize:   25,
		Color:      color,
		Created:    0,
		Pool:       0,
		Author:     c.UUID,
		Content:    c.Content,
		SourWeight: 0,
	}
}

func (s *MgtvSource) Danmaku(ctx context.Context, episodeID string) (*Danmaku, error) {
	// episodeID 格式: "cid:vid"
	parts := strings.SplitN(episodeID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("mgtv danmaku: invalid episodeID %q, expected cid:vid", episodeID)
	}
	cid, vid := parts[0], parts[1]

	result := &Danmaku{ProviderID: mgtvProviderID, Items: make([]DanmakuItem, 0)}

	// 1. 获取 cdnHost / cdnVersion
	s.rateLimit()
	ctlURL := fmt.Sprintf(
		"https://galaxy.bz.mgtv.com/getctlbarrage?version=8.1.39&abroad=0&uuid=&os=10.15.7&platform=0&mac=&vid=%s&pid=&cid=%s&ticket=",
		vid, cid)
	var ctlResp mgtvCtlBarrageResp
	r, err := s.client.R().SetContext(ctx).SetResult(&ctlResp).Get(ctlURL)
	if err != nil {
		return nil, fmt.Errorf("mgtv ctlbarrage: %w", err)
	}
	if r.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("mgtv ctlbarrage http %d", r.StatusCode())
	}

	if ctlResp.Data.CdnVersion != "" {
		// 2. 获取 totalMinutes
		s.rateLimit()
		infoURL := fmt.Sprintf(
			"https://pcweb.api.mgtv.com/video/info?allowedRC=1&cid=%s&vid=%s&change=3&datatype=1&type=1&_support=10000000",
			cid, vid)
		var infoResp mgtvVideoInfoResp
		r, err = s.client.R().SetContext(ctx).SetResult(&infoResp).Get(infoURL)
		if err != nil {
			return nil, fmt.Errorf("mgtv video info: %w", err)
		}
		if r.StatusCode() != http.StatusOK {
			return nil, fmt.Errorf("mgtv video info http %d", r.StatusCode())
		}
		totalMinutes := mgtvTotalMinutes(infoResp.Data.Info.Time)
		cdnHost := mgtvCdnHost(ctlResp.Data.CdnList)

		// 3. 逐分钟拉取弹幕分段
		for t := 0; t < totalMinutes; t++ {
			select {
			case <-ctx.Done():
				return result, ctx.Err()
			default:
			}
			result.SegmentTotal++
			segURL := fmt.Sprintf("https://%s/%s/%d.json", cdnHost, ctlResp.Data.CdnVersion, t)
			comments, err := s.mgtvFetchSegment(ctx, segURL)
			if err != nil {
				result.SegmentFailed++
				result.FailedSegments = append(result.FailedSegments, strconv.Itoa(t))
				s.log.Warnf("mgtv segment %d failed: %v", t, err)
			} else {
				for _, c := range comments {
					if item := mgtvCommentToItem(c); item != nil {
						result.Items = append(result.Items, *item)
					}
				}
			}
			time.Sleep(300 * time.Millisecond)
		}
	} else {
		// 回退: 通过 galaxy CDN API 链式拉取
		s.mgtvFetchCDN(ctx, cid, vid, result)
	}

	return result, nil
}

// mgtvFetchSegment 拉取单个分段 JSON。
func (s *MgtvSource) mgtvFetchSegment(ctx context.Context, segURL string) ([]mgtvCommentItem, error) {
	var segResp mgtvSegmentResp
	r, err := s.client.R().SetContext(ctx).SetResult(&segResp).Get(segURL)
	if err != nil {
		return nil, err
	}
	if r.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("http %d", r.StatusCode())
	}
	return segResp.Data.Items, nil
}

// mgtvFetchCDN 回退方案：galaxy.bz.mgtv.com/cdn/opbarrage 链式拉取。
func (s *MgtvSource) mgtvFetchCDN(ctx context.Context, cid, vid string, result *Danmaku) {
	t := 0
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		s.rateLimit()
		result.SegmentTotal++
		segURL := fmt.Sprintf(
			"https://galaxy.bz.mgtv.com/cdn/opbarrage?vid=%s&pid=&cid=%s&ticket=&time=%d&allowedRC=1",
			vid, cid, t)
		var segResp mgtvSegmentResp
		r, err := s.client.R().SetContext(ctx).SetResult(&segResp).Get(segURL)
		if err != nil {
			s.log.Warnf("mgtv cdn segment time=%d failed: %v", t, err)
			result.SegmentFailed++
			result.FailedSegments = append(result.FailedSegments, strconv.Itoa(t))
			break
		}
		if r.StatusCode() != http.StatusOK {
			s.log.Warnf("mgtv cdn segment time=%d http %d", t, r.StatusCode())
			result.SegmentFailed++
			result.FailedSegments = append(result.FailedSegments, strconv.Itoa(t))
			break
		}
		if segResp.Data.Items == nil {
			s.log.Warnf("mgtv cdn segment time=%d empty, stopping", t)
			break
		}
		for _, c := range segResp.Data.Items {
			if item := mgtvCommentToItem(c); item != nil {
				result.Items = append(result.Items, *item)
			}
		}
		next := segResp.Data.Next
		if next <= 0 {
			break
		}
		t = next
		time.Sleep(300 * time.Millisecond)
	}
}
