package danmaku

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// YoukuSource 优酷弹幕源（移植自 danmuplus Scraper/Youku/YoukuApi.cs）。
// 搜索走 search.youku.com，剧集走 openapi.youku.com，弹幕走 acs.youku.com 的 mtop 签名接口。
type YoukuSource struct {
	enabled  bool
	log      *logrus.Logger
	client   *resty.Client
	mu       sync.Mutex
	lastReq  time.Time
	cna      string // log.mmstat.com 下发的设备标识，作为 msg.guid
	token    string // _m_h5_tk，前 32 位参与外层签名
	tokenEnc string // _m_h5_tk_enc，仅用于判断 cookie 是否齐全
}

const (
	youkuName        = "优酷"
	youkuProviderID  = "YoukuID"
	youkuAppKey      = "24679788"
	youkuClientID    = "53e6cc67237fc59a"
	youkuPackageName = "com.huawei.hwvplayer.youku"
	// youkuMsgSalt 内层 msg 签名盐（插件 generateMsgSign）
	youkuMsgSalt   = "MkmC9SoIw6xCkSKHhJ7b5D2r51kBiREr"
	youkuPageSize  = 20  // 剧集分页大小
	youkuMaxPerMat = 200 // 插件 ExtractToNumber(200)
)

var _ Source = (*YoukuSource)(nil)

func NewYoukuSource(log *logrus.Logger) *YoukuSource {
	client := newClient(log, "https://v.youku.com", "https://v.youku.com")
	return &YoukuSource{enabled: true, log: log, client: client}
}

func (s *YoukuSource) Name() string       { return youkuName }
func (s *YoukuSource) ProviderID() string { return youkuProviderID }
func (s *YoukuSource) Enabled() bool      { return s.enabled }
func (s *YoukuSource) Close()             {}

// ---- 限速 ----

func (s *YoukuSource) rateLimit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := time.Since(s.lastReq); d < 1*time.Second {
		time.Sleep(1*time.Second - d)
	}
	s.lastReq = time.Now()
}

// ---- ID 编解码 ----
// 优酷 showId/vid 是 base64，含 "="；插件对外一律换成 "_"，请求前再换回来。

func youkuEncodeID(id string) string { return strings.ReplaceAll(id, "=", "_") }
func youkuDecodeID(id string) string { return strings.ReplaceAll(id, "_", "=") }

// ---- 搜索 ----

var (
	youkuYearRe = regexp.MustCompile(`[12][890][0-9][0-9]`)
	// youkuTitleCleanRe 去掉标题里的括号补充说明（插件 unusedWordsReg）
	youkuTitleCleanRe = regexp.MustCompile(`\(.+?\)|（.+?）|【.+?】`)
)

var youkuBlockedWords = []string{"中配版", "抢先看", "非正片", "解读", "揭秘", "赏析", "《"}

type youkuSearchResp struct {
	PageComponentList []youkuSearchComponent `json:"pageComponentList"`
}

type youkuSearchComponent struct {
	CommonData *youkuSearchCommonData `json:"commonData"`
}

type youkuSearchCommonData struct {
	ShowId       string            `json:"showId"`
	EpisodeTotal int               `json:"episodeTotal"`
	Feature      string            `json:"feature"`
	IsYouku      int               `json:"isYouku"`
	HasYouku     int               `json:"hasYouku"`
	TitleDTO     *youkuSearchTitle `json:"titleDTO"`
}

type youkuSearchTitle struct {
	DisplayName string `json:"displayName"`
}

func (s *YoukuSource) Search(ctx context.Context, keyword string) ([]SearchCandidate, error) {
	if strings.TrimSpace(keyword) == "" {
		return nil, nil
	}
	s.rateLimit()
	u := "https://search.youku.com/api/search?keyword=" + url.QueryEscape(keyword) +
		"&userAgent=" + url.QueryEscape(defaultUserAgent) +
		"&site=1&categories=0&ftype=0&ob=0&pg=1"
	var resp youkuSearchResp
	r, err := s.client.R().SetContext(ctx).SetResult(&resp).Get(u)
	if err != nil {
		return nil, fmt.Errorf("youku search: %w", err)
	}
	if r.StatusCode() != 200 {
		return nil, fmt.Errorf("youku search http %d", r.StatusCode())
	}
	var out []SearchCandidate
	for _, component := range resp.PageComponentList {
		cd := component.CommonData
		if cd == nil || cd.TitleDTO == nil || cd.ShowId == "" {
			continue
		}
		if cd.HasYouku != 1 && cd.IsYouku != 1 {
			continue
		}
		name := cd.TitleDTO.DisplayName
		if youkuBlockedTitle(name) {
			continue
		}
		year := 0
		if m := youkuYearRe.FindString(cd.Feature); m != "" {
			year, _ = strconv.Atoi(m)
		}
		typeName := "tv"
		if strings.Contains(cd.Feature, "电影") {
			typeName = "movie"
		}
		out = append(out, SearchCandidate{
			ID:         youkuEncodeID(cd.ShowId),
			Title:      strings.TrimSpace(youkuTitleCleanRe.ReplaceAllString(name, "")),
			Year:       year,
			TypeName:   typeName,
			Episodes:   cd.EpisodeTotal,
			ProviderID: youkuProviderID,
		})
	}
	return out, nil
}

func youkuBlockedTitle(name string) bool {
	for _, w := range youkuBlockedWords {
		if strings.Contains(name, w) {
			return true
		}
	}
	return false
}

// ---- 剧集列表 ----

type youkuVideosResp struct {
	Total  json.Number      `json:"total"` // API 可能返回字符串或数字
	Videos []youkuVideoItem `json:"videos"`
}

type youkuVideoItem struct {
	ID       string `json:"id"`
	Seq      string `json:"seq"`
	Title    string `json:"title"`
	RCTitle  string `json:"rc_title"`
	Category string `json:"category"`
	ShowId   string `json:"show_id"`
}

func (s *YoukuSource) Episodes(ctx context.Context, candidateID string) ([]Episode, error) {
	showID := youkuDecodeID(candidateID)
	if showID == "" {
		return nil, fmt.Errorf("youku: empty candidate id")
	}
	first, err := s.videoPage(ctx, showID, 1)
	if err != nil {
		return nil, err
	}
	videos := first.Videos
	total, _ := first.Total.Int64()
	pageCount := int(total) / youkuPageSize
	if int(total)%youkuPageSize > 0 {
		pageCount++
	}
	for pn := 2; pn <= pageCount; pn++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		page, err := s.videoPage(ctx, showID, pn)
		if err != nil {
			return nil, fmt.Errorf("youku episodes page %d: %w", pn, err)
		}
		if len(page.Videos) == 0 {
			break
		}
		videos = append(videos, page.Videos...)
	}
	out := make([]Episode, 0, len(videos))
	for _, v := range videos {
		if v.ID == "" {
			continue
		}
		out = append(out, Episode{
			ID:     youkuEncodeID(v.ID),
			Title:  v.Title,
			Number: youkuEpisodeNumber(v.Seq, v.Title),
		})
	}
	return out, nil
}

func (s *YoukuSource) videoPage(ctx context.Context, showID string, page int) (*youkuVideosResp, error) {
	s.rateLimit()
	u := fmt.Sprintf("https://openapi.youku.com/v2/shows/videos.json?client_id=%s&package=%s&ext=show&show_id=%s&page=%d&count=%d",
		youkuClientID, youkuPackageName, url.QueryEscape(showID), page, youkuPageSize)
	var resp youkuVideosResp
	r, err := s.client.R().SetContext(ctx).SetResult(&resp).Get(u)
	if err != nil {
		return nil, fmt.Errorf("youku videos: %w", err)
	}
	if r.StatusCode() != 200 {
		return nil, fmt.Errorf("youku videos http %d", r.StatusCode())
	}
	resp.Videos = youkuFilterVideos(resp.Videos)
	return &resp, nil
}

// youkuFilterVideos 插件同款：剔除彩蛋；综艺/娱乐只保留「上/中/下」正片。
func youkuFilterVideos(videos []youkuVideoItem) []youkuVideoItem {
	if len(videos) == 0 {
		return videos
	}
	variety := videos[0].Category == "综艺" || videos[0].Category == "娱乐"
	out := make([]youkuVideoItem, 0, len(videos))
	for _, v := range videos {
		if strings.Contains(v.Title, "彩蛋") {
			continue
		}
		if variety {
			if v.Category == "娱乐" {
				continue
			}
			if i := strings.Index(v.Title, "："); i >= 0 {
				switch strings.TrimSpace(v.Title[:i]) {
				case "上", "中", "下":
				default:
					continue
				}
			}
		}
		out = append(out, v)
	}
	return out
}

var youkuEpisodeNumberRe = regexp.MustCompile(`^\s*(?:第\s*)?(\d{1,4})(?:\s*(?:集|话|話|期))?\s*$`)

// youkuEpisodeNumber 优先 seq，其次标题里的「第N集/N话/N期」（插件 EpisodeContentClassifier）
func youkuEpisodeNumber(seq, title string) int {
	if n, err := strconv.Atoi(strings.TrimSpace(seq)); err == nil && n > 0 {
		return n
	}
	if m := youkuEpisodeNumberRe.FindStringSubmatch(title); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return n
		}
	}
	return 0
}

// ---- 弹幕 ----

type youkuEpisodeDetail struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Duration json.Number `json:"duration"` // 秒，接口可能给字符串或数字
}

// youkuTotalMat 插件 TotalMat = floor(duration/60)+1，一分钟一段
func youkuTotalMat(duration json.Number) int {
	d, err := duration.Float64()
	if err != nil || d < 0 {
		d = 0
	}
	return int(math.Floor(d/60)) + 1
}

type youkuRPCResp struct {
	Ret  []string `json:"ret"`
	Data struct {
		Result string `json:"result"` // 内层还是一段 JSON 字符串
	} `json:"data"`
}

type youkuCommentResult struct {
	Data struct {
		Result []youkuComment `json:"result"`
	} `json:"data"`
}

type youkuComment struct {
	ID         json.Number `json:"id"`
	Content    string      `json:"content"`
	Playat     json.Number `json:"playat"` // 毫秒，可能字符串
	Propertis  string      `json:"propertis"`
	Uid        string      `json:"uid"`
	CreateTime string      `json:"createtime"` // "2006-01-02 15:04:05" 日期字符串
}

type youkuCommentProperty struct {
	Size  int    `json:"size"`
	Color uint32 `json:"color"`
	Pos   int    `json:"pos"`
	Alpha int    `json:"alpha"`
}

func (s *YoukuSource) Danmaku(ctx context.Context, episodeID string) (*Danmaku, error) {
	vid := youkuDecodeID(episodeID)
	if vid == "" {
		return nil, fmt.Errorf("youku: empty episode id")
	}
	if err := s.ensureTokenCookie(ctx); err != nil {
		return nil, err
	}
	detail, err := s.episodeDetail(ctx, vid)
	if err != nil {
		return nil, err
	}
	totalMat := youkuTotalMat(detail.Duration)
	result := &Danmaku{
		ProviderID:   youkuProviderID,
		Items:        make([]DanmakuItem, 0),
		SegmentTotal: totalMat,
	}
	for mat := 0; mat < totalMat; mat++ {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		comments, err := s.fetchMat(ctx, vid, mat)
		if err != nil {
			result.SegmentFailed++
			result.FailedSegments = append(result.FailedSegments, strconv.Itoa(mat))
			s.log.Warnf("youku mat %d failed: vid=%s err=%v", mat, vid, err)
			continue
		}
		if len(comments) == 0 {
			break // 插件：空段即认为后面没有弹幕了
		}
		for _, c := range youkuExtractToNumber(comments, youkuMaxPerMat) {
			if item := youkuToDanmakuItem(c); item != nil {
				result.Items = append(result.Items, *item)
			}
		}
		time.Sleep(200 * time.Millisecond) // 段间限速，避免请求过快
	}
	return result, nil
}

func (s *YoukuSource) episodeDetail(ctx context.Context, vid string) (*youkuEpisodeDetail, error) {
	s.rateLimit()
	u := fmt.Sprintf("https://openapi.youku.com/v2/videos/show_basic.json?client_id=%s&package=%s&video_id=%s",
		youkuClientID, youkuPackageName, url.QueryEscape(vid))
	var detail youkuEpisodeDetail
	r, err := s.client.R().SetContext(ctx).SetResult(&detail).Get(u)
	if err != nil {
		return nil, fmt.Errorf("youku show_basic: %w", err)
	}
	if r.StatusCode() != 200 {
		return nil, fmt.Errorf("youku show_basic http %d", r.StatusCode())
	}
	return &detail, nil
}

// fetchMat 带退避重试；token 失效时清掉缓存重新取 cookie。
func (s *YoukuSource) fetchMat(ctx context.Context, vid string, mat int) ([]youkuComment, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if err := s.ensureTokenCookie(ctx); err != nil {
			return nil, err
		}
		comments, tokenBad, err := s.danmakuMat(ctx, vid, mat)
		if err == nil {
			return comments, nil
		}
		lastErr = err
		if tokenBad {
			s.token, s.tokenEnc = "", ""
		}
		delay := time.Duration(500*(1<<attempt)) * time.Millisecond
		s.log.Warnf("youku mat retry: vid=%s mat=%d attempt=%d delay=%s err=%v", vid, mat, attempt+1, delay, err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
	return nil, fmt.Errorf("youku mat %d exhausted retries: %w", mat, lastErr)
}

// danmakuMat 单次 mtop 请求。返回 (弹幕, token 是否失效, error)。
func (s *YoukuSource) danmakuMat(ctx context.Context, vid string, mat int) ([]youkuComment, bool, error) {
	if len(s.token) < 32 {
		return nil, true, fmt.Errorf("youku _m_h5_tk too short")
	}
	ctime := time.Now().UnixNano() / int64(time.Millisecond)
	msg := map[string]interface{}{
		"pid":    0,
		"ctype":  10004,
		"sver":   "3.1.0",
		"cver":   "v1.0",
		"ctime":  ctime,
		"guid":   s.cna,
		"vid":    vid,
		"mat":    mat,
		"mcount": 1,
		"type":   1,
	}
	// 内层：key 排序的紧凑 JSON（Go map 序列化天然按 key 排序）→ base64 → md5(base64+盐)
	msgJSON, err := json.Marshal(msg)
	if err != nil {
		return nil, false, err
	}
	msgEnc := base64.StdEncoding.EncodeToString(msgJSON)
	msg["msg"] = msgEnc
	msg["sign"] = youkuMD5(msgEnc + youkuMsgSalt)
	dataBytes, err := json.Marshal(msg)
	if err != nil {
		return nil, false, err
	}
	data := string(dataBytes)

	// 外层：md5(token前32位 & t & appKey & data)
	t := strconv.FormatInt(time.Now().UnixNano()/int64(time.Millisecond), 10)
	q := url.Values{}
	q.Set("jsv", "2.7.0")
	q.Set("appKey", youkuAppKey)
	q.Set("t", t)
	q.Set("sign", youkuMD5(strings.Join([]string{s.token[:32], t, youkuAppKey, data}, "&")))
	q.Set("api", "mopen.youku.danmu.list")
	q.Set("v", "1.0")
	q.Set("type", "originaljson")
	q.Set("dataType", "jsonp")
	q.Set("timeout", "20000")
	q.Set("jsonpIncPrefix", "utility")
	endpoint := "https://acs.youku.com/h5/mopen.youku.danmu.list/1.0/?" + q.Encode()

	s.rateLimit()
	r, err := s.client.R().SetContext(ctx).
		SetHeader("Referer", "https://v.youku.com").
		SetFormData(map[string]string{"data": data}).
		Post(endpoint)
	if err != nil {
		return nil, false, err
	}
	if r.StatusCode() >= 500 || r.StatusCode() == 429 {
		return nil, false, fmt.Errorf("youku danmu http %d", r.StatusCode())
	}
	if r.StatusCode() != 200 {
		return nil, false, fmt.Errorf("youku danmu http %d", r.StatusCode())
	}
	var rpc youkuRPCResp
	if err := json.Unmarshal(r.Body(), &rpc); err != nil {
		return nil, false, fmt.Errorf("youku danmu decode: %w", err)
	}
	if len(rpc.Ret) > 0 && !strings.HasPrefix(rpc.Ret[0], "SUCCESS") {
		ret := strings.Join(rpc.Ret, ",")
		return nil, strings.Contains(ret, "TOKEN"), fmt.Errorf("youku danmu ret=%s", ret)
	}
	if strings.TrimSpace(rpc.Data.Result) == "" {
		return nil, false, nil
	}
	var cr youkuCommentResult
	if err := json.Unmarshal([]byte(rpc.Data.Result), &cr); err != nil {
		return nil, false, fmt.Errorf("youku danmu result decode: %w", err)
	}
	return cr.Data.Result, false, nil
}

func youkuMD5(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// youkuExtractToNumber 插件 ListExtension.ExtractToNumber：step=ceil(count/limit)，等间隔抽样
func youkuExtractToNumber(list []youkuComment, limit int) []youkuComment {
	count := len(list)
	if count == 0 || limit <= 0 {
		return nil
	}
	step := int(math.Ceil(float64(count) / float64(limit)))
	if step < 1 {
		step = 1
	}
	out := make([]youkuComment, 0, limit)
	for i, idx := 0, 0; i < limit && idx < count; i, idx = i+1, idx+step {
		out = append(out, list[idx])
	}
	return out
}

func youkuToDanmakuItem(c youkuComment) *DanmakuItem {
	if strings.TrimSpace(c.Content) == "" {
		return nil
	}
	color := uint32(0xFFFFFF)
	if c.Propertis != "" {
		var p youkuCommentProperty
		if err := json.Unmarshal([]byte(c.Propertis), &p); err == nil {
			color = p.Color
		}
	}
	created := int64(0)
	if t, e := time.Parse("2006-01-02 15:04:05", c.CreateTime); e == nil {
		created = t.Unix()
	}
	playat, _ := c.Playat.Int64()
	return &DanmakuItem{
		ID:       c.ID.String(),
		Progress: playat,
		Mode:     1, // 插件固定滚动
		FontSize: 25,
		Color:    color,
		Created:  created,
		Pool:     0,
		Author:   "[youku]" + c.Uid,
		Content:  c.Content,
	}
}

// ---- cookie / token ----

// ensureTokenCookie 插件 EnsureTokenCookie：eg.js 拿 cna，weakget 拿 _m_h5_tk/_m_h5_tk_enc。
// cookie 由 resty 的 jar 自动保存，这里只负责在缺失时补请求并读出来。
func (s *YoukuSource) ensureTokenCookie(ctx context.Context) error {
	if s.cna == "" {
		s.cna = youkuCookieValue(s.client, "cna", "https://mmstat.com", "https://log.mmstat.com")
	}
	if s.cna == "" {
		s.rateLimit()
		if _, err := s.client.R().SetContext(ctx).Get("https://log.mmstat.com/eg.js"); err != nil {
			return fmt.Errorf("youku cna cookie: %w", err)
		}
		s.cna = youkuCookieValue(s.client, "cna", "https://mmstat.com", "https://log.mmstat.com")
	}
	if s.token == "" || s.tokenEnc == "" {
		s.rateLimit()
		// 无签名请求必然返回令牌错误，但 Set-Cookie 会下发 token，这正是我们要的
		if _, err := s.client.R().SetContext(ctx).
			Get("https://acs.youku.com/h5/mtop.com.youku.aplatform.weakget/1.0/?jsv=2.5.1&appKey=" + youkuAppKey); err != nil {
			return fmt.Errorf("youku token cookie: %w", err)
		}
		s.token = youkuCookieValue(s.client, "_m_h5_tk", "https://youku.com", "https://acs.youku.com")
		s.tokenEnc = youkuCookieValue(s.client, "_m_h5_tk_enc", "https://youku.com", "https://acs.youku.com")
	}
	if len(s.token) < 32 {
		return fmt.Errorf("youku _m_h5_tk cookie unavailable")
	}
	return nil
}

func youkuCookieValue(client *resty.Client, name string, rawURLs ...string) string {
	jar := client.GetClient().Jar
	if jar == nil {
		return ""
	}
	for _, raw := range rawURLs {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		for _, c := range jar.Cookies(u) {
			if c.Name == name && c.Value != "" {
				return c.Value
			}
		}
	}
	return ""
}
