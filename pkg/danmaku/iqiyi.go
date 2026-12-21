package danmaku

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"context"
	"crypto/md5"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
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

// IqiyiSource 爱奇艺弹幕源
type IqiyiSource struct {
	enabled bool
	log     *logrus.Logger
	client  *resty.Client
	mu      sync.Mutex
	lastReq time.Time
}

const (
	iqiyiName       = "爱奇艺"
	iqiyiProviderID = "IqiyiID"
	iqiyiMobileUA   = "Mozilla/5.0 (Linux; Android 6.0; Nexus 5 Build/MRA58N) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Mobile Safari/537.36 Edg/136.0.0.0"
	iqiyiDesktopUA  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

func NewIqiyiSource(log *logrus.Logger) *IqiyiSource {
	client := newClient(log, "https://www.iqiyi.com/", "https://www.iqiyi.com")
	return &IqiyiSource{enabled: true, log: log, client: client}
}

func (s *IqiyiSource) Name() string       { return iqiyiName }
func (s *IqiyiSource) ProviderID() string { return iqiyiProviderID }
func (s *IqiyiSource) Enabled() bool      { return s.enabled }
func (s *IqiyiSource) Close()             {}

// ---- 限速（插件 LimitRequestFrequently = 1s）----

func (s *IqiyiSource) rateLimit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := time.Since(s.lastReq); d < 1*time.Second {
		time.Sleep(1*time.Second - d)
	}
	s.lastReq = time.Now()
}

// ---- 搜索 ----

type iqiyiSearchResp struct {
	Data struct {
		DocInfos []iqiyiAlbumDoc `json:"docinfos"`
	} `json:"data"`
}

type iqiyiAlbumDoc struct {
	Score        float64          `json:"score"`
	AlbumDocInfo iqiyiSearchAlbum `json:"albumDocInfo"`
}

type iqiyiSearchAlbum struct {
	AlbumID         int64              `json:"albumId"`
	ItemTotalNumber int                `json:"itemTotalNumber"`
	SiteID          string             `json:"siteId"`
	AlbumLink       string             `json:"albumLink"`
	VideoDocType    int                `json:"videoDocType"`
	AlbumTitle      string             `json:"albumTitle"`
	Channel         string             `json:"channel"`
	ReleaseDate     string             `json:"releaseDate"`
	VideoInfos      []iqiyiSearchVideo `json:"videoinfos"`
}

type iqiyiSearchVideo struct {
	TvID     int64  `json:"tvId"`
	ItemLink string `json:"itemLink"`
}

var iqiyiLinkIDRe = regexp.MustCompile(`v_(\w+?)\.html`)

func iqiyiExtractLinkID(link string) string {
	m := iqiyiLinkIDRe.FindStringSubmatch(link)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func (s *IqiyiSource) Search(ctx context.Context, keyword string) ([]SearchCandidate, error) {
	s.rateLimit()
	u := "https://search.video.iqiyi.com/o?if=html5&key=" + url.QueryEscape(keyword) + "&pageNum=1&pageSize=20"
	var resp iqiyiSearchResp
	_, err := s.client.R().SetContext(ctx).SetResult(&resp).Get(u)
	if err != nil {
		return nil, fmt.Errorf("iqiyi search: %w", err)
	}

	var out []SearchCandidate
	for _, doc := range resp.Data.DocInfos {
		if doc.Score <= 0.7 {
			continue
		}
		a := doc.AlbumDocInfo
		if a.AlbumLink == "" || !strings.Contains(a.AlbumLink, "iqiyi.com") {
			continue
		}
		if a.SiteID != "iqiyi" || a.VideoDocType != 1 {
			continue
		}
		if strings.Contains(a.Channel, "原创") || strings.Contains(a.Channel, "教育") {
			continue
		}

		// LinkId: 优先从 videoinfos[0].itemLink 提取，否则从 albumLink
		link := a.AlbumLink
		if len(a.VideoInfos) > 0 && a.VideoInfos[0].ItemLink != "" {
			link = a.VideoInfos[0].ItemLink
		}
		linkID := iqiyiExtractLinkID(link)
		if linkID == "" {
			continue
		}

		// ChannelName = channel 按逗号分割取第一段
		channelName := a.Channel
		if idx := strings.Index(channelName, ","); idx >= 0 {
			channelName = channelName[:idx]
		}

		// Year from releaseDate
		year := 0
		if len(a.ReleaseDate) >= 4 {
			year, _ = strconv.Atoi(a.ReleaseDate[:4])
		}

		out = append(out, SearchCandidate{
			ID:         linkID,
			Title:      htmlTagRe.ReplaceAllString(a.AlbumTitle, ""),
			Year:       year,
			TypeName:   channelName,
			Episodes:   a.ItemTotalNumber,
			ProviderID: iqiyiProviderID,
		})
	}
	return out, nil
}

// ---- 剧集列表 ----

// iqiyiHtmlVideoInfo 移动页 videoInfo JSON
type iqiyiHtmlVideoInfo struct {
	AlbumID     int64  `json:"albumQipuId"`
	TvID        int64  `json:"tvId"`
	VideoName   string `json:"videoName"`
	VideoURL    string `json:"videoUrl"`
	ChannelName string `json:"channelName"`
	Duration    int    `json:"duration"`
	VideoCount  int    `json:"videoCount"`
	ParentTitle string `json:"-"`
}

// iqiyiHtmlAlbumInfo 移动页 albumInfo JSON
type iqiyiHtmlAlbumInfo struct {
	AlbumID    int64  `json:"qipuId"`
	AlbumName  string `json:"albumName"`
	VideoCount int    `json:"videoCount"`
}

// iqiyiEpisode 单集
type iqiyiEpisode struct {
	TvID    int64  `json:"tvId"`
	Name    string `json:"name"`
	Order   int    `json:"order"`
	PlayURL string `json:"playUrl"`
}

var (
	iqiyiVideoInfoRe = regexp.MustCompile(`"videoInfo":(\{.+?\}),"`)
	iqiyiAlbumInfoRe = regexp.MustCompile(`"albumInfo":(\{.+?\}),"`)
)

func (s *IqiyiSource) Episodes(ctx context.Context, candidateID string) ([]Episode, error) {
	info, eps, err := s.iqiyiGetVideo(ctx, candidateID)
	if err != nil {
		return nil, err
	}
	if info == nil {
		return nil, fmt.Errorf("iqiyi: cannot resolve video for id=%s", candidateID)
	}

	// 如果 base_info 已返回完整分集
	if len(eps) > 0 {
		return iqiyiEpisodesToResult(eps), nil
	}

	switch info.ChannelName {
	case "综艺":
		eps, err = s.iqiyiGetZongyiEpisodes(ctx, info.AlbumID)
	case "电影":
		eps = []iqiyiEpisode{{TvID: info.TvID, Order: 1, Name: info.VideoName, PlayURL: info.VideoURL}}
	default:
		eps, err = s.iqiyiGetTvEpisodes(ctx, info.AlbumID, info.VideoCount)
	}
	if err != nil {
		return nil, err
	}
	return iqiyiEpisodesToResult(eps), nil
}

func iqiyiEpisodesToResult(eps []iqiyiEpisode) []Episode {
	var out []Episode
	for _, ep := range eps {
		if ep.TvID <= 0 {
			continue
		}
		out = append(out, Episode{
			ID:     strconv.FormatInt(ep.TvID, 10),
			Title:  ep.Name,
			Number: ep.Order,
		})
	}
	return out
}

// iqiyiGetVideo 获取视频基础信息+分集（移动页 → base_info 回退）
func (s *IqiyiSource) iqiyiGetVideo(ctx context.Context, id string) (*iqiyiHtmlVideoInfo, []iqiyiEpisode, error) {
	info, eps := s.iqiyiGetVideoBase(ctx, id)
	if info != nil {
		return info, eps, nil
	}
	// 回退到带签名的 base_info
	info, eps, err := s.iqiyiGetVideoFromBaseInfo(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return info, eps, nil
}

// iqiyiGetVideoBase 尝试从移动页 HTML 提取 videoInfo/albumInfo
func (s *IqiyiSource) iqiyiGetVideoBase(ctx context.Context, id string) (*iqiyiHtmlVideoInfo, []iqiyiEpisode) {
	s.rateLimit()
	u := "https://m.iqiyi.com/v_" + id + ".html"
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("User-Agent", iqiyiMobileUA).
		Get(u)
	if err != nil || resp.StatusCode() != 200 {
		return nil, nil
	}
	html := string(resp.Body())

	videoMatch := iqiyiVideoInfoRe.FindStringSubmatch(html)
	if len(videoMatch) < 2 {
		return nil, nil
	}
	var vi iqiyiHtmlVideoInfo
	if err := json.Unmarshal([]byte(videoMatch[1]), &vi); err != nil {
		return nil, nil
	}
	// 检查有效性（插件 IsLegacyVideoInfoUsable）
	linkID := iqiyiExtractLinkID(vi.VideoURL)
	if vi.AlbumID <= 0 || vi.TvID <= 0 || linkID == "" {
		return nil, nil
	}

	// 尝试 albumInfo 补充 videoCount/parentTitle
	albumMatch := iqiyiAlbumInfoRe.FindStringSubmatch(html)
	if len(albumMatch) >= 2 {
		var ai iqiyiHtmlAlbumInfo
		if json.Unmarshal([]byte(albumMatch[1]), &ai) == nil {
			if ai.VideoCount > 0 {
				vi.VideoCount = ai.VideoCount
			}
			vi.ParentTitle = ai.AlbumName
		}
	}
	return &vi, nil
}

// ---- base_info 签名回退 ----

func (s *IqiyiSource) iqiyiGetVideoFromBaseInfo(ctx context.Context, id string) (*iqiyiHtmlVideoInfo, []iqiyiEpisode, error) {
	entityID, ok := iqiyiConvertLinkIDToEntityID(id)
	if !ok {
		return nil, nil, fmt.Errorf("iqiyi: cannot convert linkId to entityId: %s", id)
	}

	params := map[string]string{
		"entity_id":   strconv.FormatUint(entityID, 10),
		"device_id":   "qd5fwuaj4hunxxdgzwkcqmefeb3ww5hx",
		"auth_cookie": "",
		"user_id":     "0",
		"vip_type":    "-1",
		"vip_status":  "0",
		"conduit_id":  "",
		"pcv":         "13.082.22866",
		"app_version": "13.082.22866",
		"ext":         "",
		"app_mode":    "standard",
		"scale":       "100",
		"timestamp":   strconv.FormatInt(time.Now().UnixMilli(), 10),
		"src":         "pca_tvg",
		"os":          "",
		"ad_ext":      `{"r":"2.2.0-ares6-pure"}`,
	}
	params["sign"] = iqiyiCreateBaseInfoSign(params)

	// 按 key 排序构建 query
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var qb strings.Builder
	for i, k := range keys {
		if i > 0 {
			qb.WriteByte('&')
		}
		qb.WriteString(url.QueryEscape(k))
		qb.WriteByte('=')
		qb.WriteString(url.QueryEscape(params[k]))
	}
	u := "https://www.iqiyi.com/prelw/tvg/v2/lw/base_info?" + qb.String()

	s.rateLimit()
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("User-Agent", iqiyiDesktopUA).
		SetHeader("Accept", "*/*").
		SetHeader("Origin", "https://www.iqiyi.com").
		SetHeader("Referer", "https://www.iqiyi.com/").
		Get(u)
	if err != nil {
		return nil, nil, fmt.Errorf("iqiyi base_info: %w", err)
	}
	if resp.StatusCode() != 200 {
		return nil, nil, fmt.Errorf("iqiyi base_info http %d", resp.StatusCode())
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(resp.Body(), &raw); err != nil {
		return nil, nil, fmt.Errorf("iqiyi base_info json: %w", err)
	}
	// status_code == 0
	if sc, ok := iqiyiJSONInt64(raw, "status_code"); !ok || sc != 0 {
		return nil, nil, fmt.Errorf("iqiyi base_info status_code != 0")
	}
	dataRaw, ok := raw["data"]
	if !ok {
		return nil, nil, fmt.Errorf("iqiyi base_info: no data")
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(dataRaw, &data); err != nil {
		return nil, nil, fmt.Errorf("iqiyi base_info data: %w", err)
	}

	info := &iqiyiHtmlVideoInfo{}
	var eps []iqiyiEpisode

	if bdRaw, ok := data["base_data"]; ok {
		var bd map[string]json.RawMessage
		if json.Unmarshal(bdRaw, &bd) == nil {
			if aid, ok := iqiyiJSONInt64(bd, "qipu_id"); ok {
				info.AlbumID = aid
			} else if aid, ok := iqiyiJSONInt64(bd, "_id"); ok {
				info.AlbumID = aid
			}
			info.VideoName = iqiyiJSONString(bd, "title")
			if info.VideoName == "" {
				info.VideoName = iqiyiJSONString(bd, "current_video_title")
			}
			info.ParentTitle = iqiyiJSONString(bd, "title")
			info.VideoURL = iqiyiJSONString(bd, "share_url")
			if info.VideoURL == "" {
				info.VideoURL = "https://www.iqiyi.com/v_" + id + ".html"
			}
			if tc, ok := iqiyiJSONInt64(bd, "total_episode"); ok {
				info.VideoCount = int(tc)
			}
			if ch, ok := iqiyiJSONInt64(bd, "channel_id"); ok {
				info.ChannelName = iqiyiChannelName(int(ch))
			}
			info.TvID = iqiyiExtractTvID(iqiyiJSONString(bd, "play_url"))
		}
	}

	// 从 template.tabs[].blocks[] 收集分集
	if tplRaw, ok := data["template"]; ok {
		var tpl map[string]json.RawMessage
		if json.Unmarshal(tplRaw, &tpl) == nil {
			if tabsRaw, ok := tpl["tabs"]; ok {
				var tabs []json.RawMessage
				if json.Unmarshal(tabsRaw, &tabs) == nil {
					for _, tabRaw := range tabs {
						var tab map[string]json.RawMessage
						if json.Unmarshal(tabRaw, &tab) != nil {
							continue
						}
						blocksRaw, ok := tab["blocks"]
						if !ok {
							continue
						}
						var blocks []json.RawMessage
						if json.Unmarshal(blocksRaw, &blocks) != nil {
							continue
						}
						for _, blockRaw := range blocks {
							var block map[string]json.RawMessage
							if json.Unmarshal(blockRaw, &block) != nil {
								continue
							}
							bkType := iqiyiJSONString(block, "bk_type")
							if bkType == "album_episodes" || (bkType == "video_list" && iqiyiHasTag(block, "episodes")) {
								eps = iqiyiCollectEpisodes(blockRaw, eps)
							}
						}
					}
				}
			}
		}
	}

	// 去重+排序
	eps = iqiyiDeduplicateEpisodes(eps)

	// 电影或仅返回当前视频时构造单集
	if len(eps) == 0 && info.TvID > 0 {
		eps = append(eps, iqiyiEpisode{TvID: info.TvID, Name: info.VideoName, Order: 1, PlayURL: info.VideoURL})
	}
	if info.VideoCount <= 0 {
		info.VideoCount = len(eps)
	}
	if info.TvID <= 0 && len(eps) == 0 {
		return nil, nil, fmt.Errorf("iqiyi base_info: no valid tvId or episodes")
	}
	return info, eps, nil
}

// iqiyiCollectEpisodes 递归收集 content_type==1 的节点
func iqiyiCollectEpisodes(raw json.RawMessage, eps []iqiyiEpisode) []iqiyiEpisode {
	// 尝试 object
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) == nil {
		if ct, ok := iqiyiJSONInt64(obj, "content_type"); ok && ct == 1 {
			pageURL := iqiyiJSONString(obj, "page_url")
			var tvID int64
			if q, ok := iqiyiJSONInt64(obj, "qipu_id"); ok {
				tvID = q
			} else {
				tvID = iqiyiExtractTvID(iqiyiJSONString(obj, "play_url"))
			}
			order := 0
			if o, ok := iqiyiJSONInt64(obj, "album_order"); ok {
				order = int(o)
			}
			if tvID > 0 && order > 0 && pageURL != "" {
				name := iqiyiJSONString(obj, "short_display_name")
				if name == "" {
					name = iqiyiJSONString(obj, "title")
				}
				if name == "" {
					name = fmt.Sprintf("第%d集", order)
				}
				eps = append(eps, iqiyiEpisode{TvID: tvID, Name: name, Order: order, PlayURL: pageURL})
			}
		}
		for _, v := range obj {
			eps = iqiyiCollectEpisodes(v, eps)
		}
		return eps
	}
	// 尝试 array
	var arr []json.RawMessage
	if json.Unmarshal(raw, &arr) == nil {
		for _, child := range arr {
			eps = iqiyiCollectEpisodes(child, eps)
		}
	}
	return eps
}

func iqiyiDeduplicateEpisodes(eps []iqiyiEpisode) []iqiyiEpisode {
	seen := make(map[int64]bool)
	var out []iqiyiEpisode
	for _, ep := range eps {
		if ep.TvID <= 0 || seen[ep.TvID] {
			continue
		}
		seen[ep.TvID] = true
		out = append(out, ep)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

func iqiyiHasTag(block map[string]json.RawMessage, tag string) bool {
	raw, ok := block["tag"]
	if !ok {
		return false
	}
	var tags []string
	if json.Unmarshal(raw, &tags) != nil {
		return false
	}
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}

func iqiyiChannelName(channelID int) string {
	switch channelID {
	case 1:
		return "电影"
	case 2:
		return "电视剧"
	case 3:
		return "纪录片"
	case 4:
		return "动漫"
	case 6:
		return "综艺"
	case 15:
		return "儿童"
	default:
		return ""
	}
}

var iqiyiTvIDRe = regexp.MustCompile(`(?i)(?:^|[^a-z0-9_])tvid=(\d+)`)

func iqiyiExtractTvID(playURL string) int64 {
	if playURL == "" {
		return 0
	}
	m := iqiyiTvIDRe.FindStringSubmatch(playURL)
	if len(m) > 1 {
		v, _ := strconv.ParseInt(m[1], 10, 64)
		return v
	}
	return 0
}

// iqiyiConvertLinkIDToEntityId 照插件 TryConvertLinkIdToEntityId
func iqiyiConvertLinkIDToEntityID(linkID string) (uint64, bool) {
	const xorKey uint64 = 0x75706971676c
	if linkID == "" {
		return 0, false
	}
	var value uint64
	for _, ch := range strings.ToLower(linkID) {
		var digit uint64
		if ch >= '0' && ch <= '9' {
			digit = uint64(ch - '0')
		} else if ch >= 'a' && ch <= 'z' {
			digit = uint64(ch-'a') + 10
		} else {
			return 0, false
		}
		if value > (^uint64(0)-digit)/36 {
			return 0, false
		}
		value = value*36 + digit
	}
	entityID := value ^ xorKey
	if entityID < 900000 {
		entityID = 100 * (entityID + 900000)
	}
	return entityID, entityID > 0
}

// iqiyiCreateBaseInfoSign 照插件 CreateBaseInfoSign
func iqiyiCreateBaseInfoSign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte('&')
		}
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(params[k])
	}
	sb.WriteString("&secret_key=howcuteitis")
	h := md5.Sum([]byte(sb.String()))
	return strings.ToUpper(fmt.Sprintf("%x", h))
}

// JSON helpers
func iqiyiJSONString(m map[string]json.RawMessage, key string) string {
	raw, ok := m[key]
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return ""
}

func iqiyiJSONInt64(m map[string]json.RawMessage, key string) (int64, bool) {
	raw, ok := m[key]
	if !ok {
		return 0, false
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil {
		return n, true
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			return v, true
		}
	}
	return 0, false
}

// ---- 电视剧分集 (avlistinfo) ----

type iqiyiVideoResult struct {
	Data struct {
		Epsodelist []iqiyiEpisode `json:"epsodelist"`
	} `json:"data"`
}

func (s *IqiyiSource) iqiyiGetTvEpisodes(ctx context.Context, albumID int64, size int) ([]iqiyiEpisode, error) {
	if albumID <= 0 {
		return nil, nil
	}
	if size <= 0 {
		size = 100
	}
	s.rateLimit()
	u := fmt.Sprintf("https://pcw-api.iqiyi.com/albums/album/avlistinfo?aid=%d&page=1&size=%d", albumID, size)
	var resp iqiyiVideoResult
	_, err := s.client.R().SetContext(ctx).SetResult(&resp).Get(u)
	if err != nil {
		return nil, fmt.Errorf("iqiyi avlistinfo: %w", err)
	}
	return resp.Data.Epsodelist, nil
}

// ---- 综艺分集（按月）----

type iqiyiAlbumResult struct {
	Data struct {
		FirstVideo  *iqiyiAlbumVideo `json:"firstVideo"`
		LatestVideo *iqiyiAlbumVideo `json:"latestVideo"`
	} `json:"data"`
}

type iqiyiAlbumVideo struct {
	PublishTime int64 `json:"publishTime"`
}

type iqiyiVideoListResult struct {
	Data struct {
		Videos []iqiyiVideoListInfo `json:"videos"`
	} `json:"data"`
}

type iqiyiVideoListInfo struct {
	ID          int64  `json:"id"`
	ShortTitle  string `json:"shortTitle"`
	PublishTime int64  `json:"publishTime"`
	Duration    string `json:"duration"`
	PageURL     string `json:"pageUrl"`
}

func (s *IqiyiSource) iqiyiGetZongyiEpisodes(ctx context.Context, albumID int64) ([]iqiyiEpisode, error) {
	if albumID <= 0 {
		return nil, nil
	}
	s.rateLimit()
	u := fmt.Sprintf("https://pcw-api.iqiyi.com/album/album/baseinfo/%d", albumID)
	var albumResp iqiyiAlbumResult
	_, err := s.client.R().SetContext(ctx).SetResult(&albumResp).Get(u)
	if err != nil {
		return nil, fmt.Errorf("iqiyi album baseinfo: %w", err)
	}
	if albumResp.Data.FirstVideo == nil || albumResp.Data.LatestVideo == nil {
		return nil, nil
	}

	startDate := time.UnixMilli(albumResp.Data.FirstVideo.PublishTime)
	endDate := time.UnixMilli(albumResp.Data.LatestVideo.PublishTime)
	if endDate.Sub(startDate).Hours()/24 > 365 {
		return nil, nil
	}

	var allVideos []iqiyiVideoListInfo
	for begin := startDate; !begin.After(endDate); begin = begin.AddDate(0, 1, 0) {
		year := begin.Year()
		month := int(begin.Month())
		s.rateLimit()
		mu := fmt.Sprintf("https://pub.m.iqiyi.com/h5/main/videoList/source/month/?sourceId=%d&year=%d&month=%02d", albumID, year, month)
		var vlResp iqiyiVideoListResult
		_, err := s.client.R().SetContext(ctx).SetResult(&vlResp).Get(mu)
		if err != nil || len(vlResp.Data.Videos) == 0 {
			break
		}
		for _, v := range vlResp.Data.Videos {
			if strings.Contains(v.ShortTitle, "精编版") || strings.Contains(v.ShortTitle, "会员版") {
				continue
			}
			allVideos = append(allVideos, v)
		}
		time.Sleep(200 * time.Millisecond)
	}

	sort.Slice(allVideos, func(i, j int) bool { return allVideos[i].PublishTime < allVideos[j].PublishTime })
	var eps []iqiyiEpisode
	for i, v := range allVideos {
		eps = append(eps, iqiyiEpisode{TvID: v.ID, Name: v.ShortTitle, Order: i + 1, PlayURL: v.PageURL})
	}
	return eps, nil
}

// ---- 弹幕 ----

// XML 结构照 Entity/IqiyiComment.cs + Core/Extensions/IqiyiCommentDocument.cs
type iqiyiCommentDocument struct {
	XMLName xml.Name            `xml:"danmu"`
	Data    []iqiyiCommentEntry `xml:"data>entry"`
}

type iqiyiCommentEntry struct {
	List []iqiyiComment `xml:"list>bulletInfo"`
}

type iqiyiComment struct {
	ContentID string           `xml:"contentId"`
	Content   string           `xml:"content"`
	Font      int              `xml:"font"`
	Color     string           `xml:"color"`
	UserInfo  iqiyiCommentUser `xml:"userInfo"`
	ShowTime  int64            `xml:"showTime"`
}

type iqiyiCommentUser struct {
	UID  string `xml:"uid"`
	UDID string `xml:"udid"`
}

func (s *IqiyiSource) Danmaku(ctx context.Context, episodeID string) (*Danmaku, error) {
	if episodeID == "" || len(episodeID) < 4 {
		return nil, fmt.Errorf("iqiyi: invalid tvId %s", episodeID)
	}
	tvID, err := strconv.ParseInt(episodeID, 10, 64)
	if err != nil || tvID <= 0 {
		return nil, fmt.Errorf("iqiyi: invalid tvId %s", episodeID)
	}

	result := &Danmaku{ProviderID: iqiyiProviderID, Items: make([]DanmakuItem, 0)}
	s1 := episodeID[len(episodeID)-4 : len(episodeID)-2]
	s2 := episodeID[len(episodeID)-2:]

	for mat := 1; mat < 1000; mat++ {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		comments, err := s.iqiyiFetchSegment(ctx, episodeID, s1, s2, mat)
		if err != nil {
			// 插件：任何异常即 break
			if mat == 1 {
				result.SegmentFailed++
				result.FailedSegments = append(result.FailedSegments, strconv.Itoa(mat))
			}
			break
		}
		if len(comments) == 0 {
			break
		}

		result.SegmentTotal++
		// ExtractToNumber(1000): step = ceil(count/limit)
		sampled := iqiyiExtractToNumber(comments, 1000)
		for _, c := range sampled {
			if item := iqiyiToDanmakuItem(c); item != nil {
				result.Items = append(result.Items, *item)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return result, nil
}

func (s *IqiyiSource) iqiyiFetchSegment(ctx context.Context, tvID, s1, s2 string, mat int) ([]iqiyiComment, error) {
	u := fmt.Sprintf("http://cmts.iqiyi.com/bullet/%s/%s/%s_300_%d.z", s1, s2, tvID, mat)
	s.rateLimit()
	resp, err := s.client.R().SetContext(ctx).Get(u)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() < 200 || resp.StatusCode() > 299 {
		return nil, fmt.Errorf("iqiyi bullet http %d", resp.StatusCode())
	}

	body := resp.Body()
	if len(body) == 0 {
		return nil, fmt.Errorf("iqiyi bullet empty body")
	}

	// 解压：插件 InflaterInputStream 跳过 2 字节 zlib header 后 raw deflate
	// Go 用 compress/zlib（完整 zlib 流），失败时回退 raw flate
	xmlData, err := iqiyiDecompress(body)
	if err != nil {
		return nil, fmt.Errorf("iqiyi decompress: %w", err)
	}

	// 昵称里出现过 &#0; 这类非法字符引用，Go 严格解析会整段报错，必须先剔除
	xmlData = iqiyiStripIllegalCharRefs(xmlData)

	var doc iqiyiCommentDocument
	if err := xml.Unmarshal(xmlData, &doc); err != nil {
		// 尝试清理非法 XML 字符后重试
		cleaned := iqiyiSanitizeXML(xmlData)
		if err2 := xml.Unmarshal(cleaned, &doc); err2 != nil {
			return nil, fmt.Errorf("iqiyi xml parse: %w", err)
		}
	}

	var comments []iqiyiComment
	for _, entry := range doc.Data {
		comments = append(comments, entry.List...)
	}
	return comments, nil
}

func iqiyiDecompress(data []byte) ([]byte, error) {
	// 首选 zlib（2-byte header + deflate + adler32）
	if r, err := zlib.NewReader(bytes.NewReader(data)); err == nil {
		out, e := io.ReadAll(r)
		r.Close()
		if e == nil {
			return out, nil
		}
	}
	// 回退：跳过 2 字节 header 后 raw deflate（与插件 InflaterInputStream 一致）
	if len(data) > 2 {
		r := flate.NewReader(bytes.NewReader(data[2:]))
		out, e := io.ReadAll(r)
		r.Close()
		if e == nil {
			return out, nil
		}
	}
	// 最后尝试完整 raw deflate
	r := flate.NewReader(bytes.NewReader(data))
	out, e := io.ReadAll(r)
	r.Close()
	return out, e
}

// iqiyiSanitizeXML 移除 XML 1.0 非法字符
func iqiyiSanitizeXML(data []byte) []byte {
	var buf bytes.Buffer
	for _, r := range string(data) {
		if iqiyiIsXMLChar(r) {
			buf.WriteRune(r)
		}
	}
	return buf.Bytes()
}

var iqiyiCharRefRe = regexp.MustCompile(`&#([xX]?[0-9a-fA-F]*);`)

// iqiyiStripIllegalCharRefs 移除指向 XML 非法字符的数值引用。
// Go 的 xml 解析器会把 &#0; 还原成 NUL 后整段报错，Strict=false 也拦不住。
func iqiyiStripIllegalCharRefs(data []byte) []byte {
	return iqiyiCharRefRe.ReplaceAllFunc(data, func(m []byte) []byte {
		body := string(m[2 : len(m)-1])
		base := 10
		if len(body) > 0 && (body[0] == 'x' || body[0] == 'X') {
			base = 16
			body = body[1:]
		}
		n, err := strconv.ParseUint(body, base, 64)
		if err != nil || n > 0x10FFFF || !iqiyiIsXMLChar(rune(n)) {
			return nil
		}
		return m
	})
}

func iqiyiIsXMLChar(r rune) bool {
	return r == 0x9 || r == 0xA || r == 0xD ||
		(r >= 0x20 && r <= 0xD7FF) ||
		(r >= 0xE000 && r <= 0xFFFD) ||
		(r >= 0x10000 && r <= 0x10FFFF)
}

// iqiyiExtractToNumber 照插件 ExtractToNumber：step=ceil(count/limit)，均匀抽样
func iqiyiExtractToNumber(comments []iqiyiComment, limit int) []iqiyiComment {
	count := len(comments)
	if count <= limit {
		return comments
	}
	step := (count + limit - 1) / limit // ceil(count/limit)
	var out []iqiyiComment
	idx := 0
	for i := 0; i < limit; i++ {
		if idx >= count {
			break
		}
		out = append(out, comments[idx])
		idx += step
	}
	return out
}

func iqiyiToDanmakuItem(c iqiyiComment) *DanmakuItem {
	if c.Content == "" {
		return nil
	}
	// Progress = ShowTime * 1000 (ms)
	progress := c.ShowTime * 1000
	// Mode = 1 (插件固定)
	mode := 1
	// Color: hex string → uint32
	color := uint32(0xFFFFFF)
	if c.Color != "" {
		if cv, err := strconv.ParseUint(c.Color, 16, 32); err == nil {
			color = uint32(cv)
		}
	}
	// Author = "[iqiyi]" + uid
	author := "[iqiyi]" + c.UserInfo.UID

	return &DanmakuItem{
		ID:         c.ContentID,
		Progress:   progress,
		Mode:       mode,
		FontSize:   25,
		Color:      color,
		Created:    0,
		Pool:       0,
		Author:     author,
		Content:    c.Content,
		SourWeight: 0,
	}
}
