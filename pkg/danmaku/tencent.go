package danmaku

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// TencentSource 腾讯视频弹幕源
type TencentSource struct {
	enabled bool
	log     *logrus.Logger
	client  *resty.Client
	mu      sync.Mutex
	lastReq time.Time
}

const (
	tencentName       = "腾讯"
	tencentProviderID = "TencentID"
)

func NewTencentSource(log *logrus.Logger) *TencentSource {
	client := newClient(log, "https://v.qq.com/", "https://v.qq.com/")
	// 固定 cookie 用于接口认证
	client.SetHeader("Cookie", "pgv_pvid=40b67e3b06027f3d; video_platform=2; vversion_name=8.2.95; video_bucketid=4; video_omgid=0a1ff6bc9407c0b1cff86ee5d359614d")
	return &TencentSource{enabled: true, log: log, client: client}
}

func (s *TencentSource) Name() string       { return tencentName }
func (s *TencentSource) ProviderID() string { return tencentProviderID }
func (s *TencentSource) Enabled() bool      { return s.enabled }
func (s *TencentSource) Close()             {}

// ---- 限速 ----

func (s *TencentSource) rateLimit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	elapsed := time.Since(s.lastReq)
	if elapsed < 1*time.Second {
		time.Sleep(1*time.Second - elapsed)
	}
	s.lastReq = time.Now()
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// ---- 搜索 ----

type tencentSearchReq struct {
	FilterValue string `json:"filterValue"`
	Retry       int    `json:"retry"`
	Query       string `json:"query"`
	PageNum     int    `json:"pagenum"`
	PageSize    int    `json:"pagesize"`
	AdRequest   string `json:"adRequestInfo"`
	SdkRequest  string `json:"sdkRequestInfo"`
}

type tencentSearchResp struct {
	Ret  int               `json:"ret"`
	Data tencentSearchData `json:"data"`
}

type tencentSearchData struct {
	NormalList  tencentSearchBox   `json:"normalList"`
	AreaBoxList []tencentSearchBox `json:"areaBoxList"`
}

type tencentSearchBox struct {
	ItemList []tencentSearchItem `json:"itemList"`
}

type tencentSearchItem struct {
	Doc       tencentSearchDoc `json:"doc"`
	VideoInfo tencentVideoInfo `json:"videoInfo"`
}

type tencentSearchDoc struct {
	ID string `json:"id"`
}

type tencentVideoInfo struct {
	Title      string              `json:"title"`
	Year       int                 `json:"year"`
	TypeName   string              `json:"typeName"`
	PlaySites  []tencentPlaySite   `json:"playSites"`
	VideoDoc   *tencentVideoDoc    `json:"videoDoc"`
	SubjectDoc *tencentSubjectDoc  `json:"subjectDoc"`
}

type tencentPlaySite struct{ EnName string `json:"enName"` }
type tencentVideoDoc struct{}
type tencentSubjectDoc struct{}

func (s *TencentSource) Search(ctx context.Context, keyword string) ([]SearchCandidate, error) {
	s.rateLimit()
	body := tencentSearchReq{Query: keyword, PageSize: 20}
	var resp tencentSearchResp
	_, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&resp).
		Post("https://pbaccess.video.qq.com/trpc.videosearch.mobile_search.MultiTerminalSearch/MbSearch?vplatform=2")
	if err != nil {
		return nil, fmt.Errorf("tencent search: %w", err)
	}
	if resp.Ret != 0 {
		return nil, fmt.Errorf("tencent search ret=%d", resp.Ret)
	}
	return tencentFilterCandidates(resp.Data), nil
}

func tencentFilterCandidates(data tencentSearchData) []SearchCandidate {
	var candidates []SearchCandidate
	for _, box := range append([]tencentSearchBox{data.NormalList}, data.AreaBoxList...) {
		for _, item := range box.ItemList {
			vi := item.VideoInfo
			if vi.Title == "" {
				continue
			}
			if vi.VideoDoc != nil || vi.Year <= 0 {
				continue
			}
			if !hasQQSite(vi.PlaySites) && len(vi.PlaySites) > 0 {
				continue
			}
			title := htmlTagRe.ReplaceAllString(vi.Title, "")
			candidates = append(candidates, SearchCandidate{
				ID:        item.Doc.ID,
				Title:     title,
				Year:      vi.Year,
				TypeName:  vi.TypeName,
				ProviderID: tencentProviderID,
			})
		}
	}
	return candidates
}

func hasQQSite(sites []tencentPlaySite) bool {
	for _, s := range sites {
		if s.EnName == "qq" {
			return true
		}
	}
	return false
}

// ---- 剧集列表 ----

type tencentEpReq struct {
	PageParams tencentPageParams `json:"page_params"`
}

type tencentPageParams struct {
	PageType    string `json:"page_type"`
	PageID      string `json:"page_id"`
	IDType      string `json:"id_type"`
	PageSize    string `json:"page_size"`
	Cid         string `json:"cid"`
	Lid         string `json:"lid"`
	ReqFrom     string `json:"req_from"`
	PageContext string `json:"page_context"`
}

type tencentEpResp struct {
	Ret  int           `json:"ret"`
	Data tencentEpData `json:"data"`
}

type tencentEpData struct {
	ModuleListDatas []tencentModuleData `json:"module_list_datas"`
}

type tencentModuleData struct {
	ModuleDatas []tencentModuleInner `json:"module_datas"`
}

type tencentModuleInner struct {
	ItemDataLists tencentItemDataLists `json:"item_data_lists"`
}

type tencentItemDataLists struct {
	ItemDatas []tencentItemData `json:"item_datas"`
}

type tencentItemData struct {
	ItemParams tencentItemParams `json:"item_params"`
}

type tencentItemParams struct {
	Vid       string `json:"vid"`
	Cid       string `json:"cid"`
	Title     string `json:"title"`
	IsTrailer string `json:"is_trailer"`
	Duration  string `json:"duration"`
}

func (s *TencentSource) Episodes(ctx context.Context, candidateID string) ([]Episode, error) {
	const pageSize = 100
	var eps []Episode
	begin, end := 1, pageSize
	lastVid := ""
	for {
		s.rateLimit()
		body := tencentEpReq{
			PageParams: tencentPageParams{
				PageType:    "detail_operation",
				PageID:      "vsite_episode_list",
				IDType:      "1",
				PageSize:    strconv.Itoa(pageSize),
				Cid:         candidateID,
				Lid:         "0",
				ReqFrom:     "web_mobile",
				PageContext: fmt.Sprintf("episode_begin=%d&episode_end=%d&episode_step=%d", begin, end, pageSize),
			},
		}
		var resp tencentEpResp
		_, err := s.client.R().
			SetContext(ctx).
			SetBody(body).
			SetResult(&resp).
			Post("https://pbaccess.video.qq.com/trpc.universal_backend_service.page_server_rpc.PageServer/GetPageData?video_appid=3000010&vplatform=2")
		if err != nil {
			return nil, fmt.Errorf("tencent episodes: %w", err)
		}
		if resp.Ret != 0 {
			return nil, fmt.Errorf("tencent episodes ret=%d", resp.Ret)
		}
		items := tencentExtractItems(resp.Data)
		if items == nil || len(items) == 0 {
			break
		}
		if items[0].Vid == lastVid {
			break
		}
		lastVid = items[len(items)-1].Vid
		for _, p := range items {
			if p.IsTrailer != "1" &&
				!strings.Contains(p.Title, "直拍") &&
				!strings.Contains(p.Title, "彩蛋") &&
				!strings.Contains(p.Title, "直播回顾") {
				n, _ := strconv.Atoi(strings.TrimSpace(p.Title))
				eps = append(eps, Episode{ID: p.Vid, Title: p.Title, Number: n})
			}
		}
		if len(items) < pageSize {
			break
		}
		begin += pageSize
		end += pageSize
		time.Sleep(300 * time.Millisecond)
	}
	return eps, nil
}

func tencentExtractItems(data tencentEpData) []tencentItemParams {
	var items []tencentItemParams
	for _, mld := range data.ModuleListDatas {
		for _, md := range mld.ModuleDatas {
			for _, id := range md.ItemDataLists.ItemDatas {
				items = append(items, id.ItemParams)
			}
		}
	}
	return items
}

// ---- 弹幕 ----

type tencentBaseResp struct {
	SegmentIndex map[string]tencentSegmentEntry `json:"segment_index"`
	SegmentStart string                         `json:"segment_start"`
	SegmentSpan  string                         `json:"segment_span"`
}

type tencentSegmentEntry struct {
	SegmentName  string `json:"segment_name"`
	SegmentStart string `json:"segment_start"`
}

type tencentSegResp struct {
	BarrageList []tencentComment `json:"barrage_list"`
}

type tencentComment struct {
	ID           string `json:"id"`
	Content      string `json:"content"`
	TimeOffset   string `json:"time_offset"`
	ContentStyle string `json:"content_style"`
	CreateTime   string `json:"create_time"`
	Nick         string `json:"nick"`
	ShowWeight   int    `json:"show_weight"`
}

type tencentStyle struct {
	Color    string `json:"color"`
	Position int    `json:"position"`
}

func (s *TencentSource) Danmaku(ctx context.Context, episodeID string) (*Danmaku, error) {
	s.rateLimit()
	baseURL := fmt.Sprintf("https://dm.video.qq.com/barrage/base/%s", episodeID)
	var base tencentBaseResp
	_, err := s.client.R().SetContext(ctx).SetResult(&base).Get(baseURL)
	if err != nil {
		return nil, fmt.Errorf("tencent barrage base: %w", err)
	}

	keys := make([]string, 0, len(base.SegmentIndex))
	for k := range base.SegmentIndex {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		ai, _ := strconv.ParseInt(keys[i], 10, 64)
		aj, _ := strconv.ParseInt(keys[j], 10, 64)
		return ai < aj
	})

	result := &Danmaku{ProviderID: tencentProviderID, Items: make([]DanmakuItem, 0)}
	for _, key := range keys {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		seg := base.SegmentIndex[key]
		comments, err := s.fetchSegment(ctx, episodeID, seg.SegmentName)
		if err != nil {
			result.SegmentFailed++
			result.FailedSegments = append(result.FailedSegments, seg.SegmentName)
			s.log.Warnf("tencent segment %s failed: %v", seg.SegmentName, err)
			continue
		}
		result.SegmentTotal++
		// 与插件 ExtractToNumber(100) 一致：每段最多取 100 条，超出时均匀抽样
		const maxPerSegment = 100
		if len(comments) > maxPerSegment {
			step := float64(len(comments)) / float64(maxPerSegment)
			for i := 0; i < maxPerSegment; i++ {
				idx := int(float64(i) * step)
				if item := tencentToDanmakuItem(comments[idx]); item != nil {
					result.Items = append(result.Items, *item)
				}
			}
		} else {
			for _, c := range comments {
				if item := tencentToDanmakuItem(c); item != nil {
					result.Items = append(result.Items, *item)
				}
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return result, nil
}

func (s *TencentSource) fetchSegment(ctx context.Context, vid, segName string) ([]tencentComment, error) {
	url := fmt.Sprintf("https://dm.video.qq.com/barrage/segment/%s/%s", vid, segName)
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		req := s.client.R().SetContext(ctx)
		if attempt > 0 {
			req.SetHeader("Connection", "close")
		}
		var seg tencentSegResp
		resp, err := req.SetResult(&seg).Get(url)
		if err != nil {
			lastErr = err
			goto retry
		}
		if resp.StatusCode() >= 500 || resp.StatusCode() == 429 {
			lastErr = fmt.Errorf("http %d", resp.StatusCode())
			goto retry
		}
		if resp.StatusCode() != 200 {
			return nil, fmt.Errorf("http %d", resp.StatusCode())
		}
		if attempt > 0 {
			s.log.Infof("tencent segment retry ok: vid=%s seg=%s attempt=%d", vid, segName, attempt+1)
		}
		return seg.BarrageList, nil
	retry:
		delay := time.Duration(500*(1<<attempt)) * time.Millisecond
		s.log.Warnf("tencent segment retry: vid=%s seg=%s attempt=%d delay=%s err=%v", vid, segName, attempt+1, delay, lastErr)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
	return nil, fmt.Errorf("tencent segment exhausted retries %s: %w", segName, lastErr)
}

func tencentToDanmakuItem(c tencentComment) *DanmakuItem {
	if c.Content == "" {
		return nil
	}
	offset, _ := strconv.ParseInt(c.TimeOffset, 10, 64)
	created, _ := strconv.ParseInt(c.CreateTime, 10, 64)
	var style tencentStyle
	_ = json.Unmarshal([]byte(c.ContentStyle), &style)

	mode := 1
	switch style.Position {
	case 4:
		mode = 4
	case 5:
		mode = 5
	}

	color := uint32(0xFFFFFF)
	if style.Color != "" {
		if cv, err := strconv.ParseUint(style.Color, 16, 32); err == nil {
			color = uint32(cv)
		}
	}

	return &DanmakuItem{
		ID:        c.ID,
		Progress:  offset,
		Mode:      mode,
		FontSize:  25,
		Color:     color,
		Created:   created,
		Pool:      0,
		Author:    c.Nick,
		Content:   c.Content,
		SourWeight: c.ShowWeight,
	}
}