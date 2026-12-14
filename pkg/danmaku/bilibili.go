package danmaku

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// BilibiliSource 哔哩哔哩弹幕源（PGC 番剧/影视，XML 弹幕接口）
type BilibiliSource struct {
	enabled bool
	log     *logrus.Logger
	client  *resty.Client
	mu      sync.Mutex
	lastReq time.Time
}

const (
	bilibiliName       = "哔哩哔哩"
	bilibiliProviderID = "BilibiliID"
)

func NewBilibiliSource(log *logrus.Logger) *BilibiliSource {
	client := newClient(log, "https://www.bilibili.com/", "https://www.bilibili.com")
	return &BilibiliSource{enabled: true, log: log, client: client}
}

func (s *BilibiliSource) Name() string       { return bilibiliName }
func (s *BilibiliSource) ProviderID() string { return bilibiliProviderID }
func (s *BilibiliSource) Enabled() bool      { return s.enabled }
func (s *BilibiliSource) Close()             {}

func (s *BilibiliSource) rateLimit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := time.Since(s.lastReq); d < 300*time.Millisecond {
		time.Sleep(300*time.Millisecond - d)
	}
	s.lastReq = time.Now()
}

// ensureSession 保证 buvid3 cookie（插件 EnsureSessionCookie 同款：首页 → getbuvid 兜底）
func (s *BilibiliSource) ensureSession(ctx context.Context) {
	u, _ := url.Parse("https://www.bilibili.com")
	hasBuvid := func() bool {
		for _, c := range s.client.GetClient().Jar.Cookies(u) {
			if c.Name == "buvid3" && c.Value != "" {
				return true
			}
		}
		return false
	}
	if hasBuvid() {
		return
	}
	s.client.R().SetContext(ctx).Get("https://www.bilibili.com")
	if hasBuvid() {
		return
	}
	var r struct {
		Code int `json:"code"`
		Data struct {
			Buvid string `json:"buvid"`
		} `json:"data"`
	}
	s.client.R().SetContext(ctx).SetResult(&r).Get("https://api.bilibili.com/x/web-frontend/getbuvid")
	if r.Code == 0 && r.Data.Buvid != "" {
		s.client.GetClient().Jar.SetCookies(u, []*http.Cookie{{Name: "buvid3", Value: r.Data.Buvid}})
	}
}

type biliMedia struct {
	MediaID        int64       `json:"media_id"`
	SeasonID       int64       `json:"season_id"`
	Title          string      `json:"title"`
	Pubdate        interface{} `json:"pubdate"` // 字符串日期或 unix 秒，两种都出现
	Pubtime        int64       `json:"pubtime"`
	EpisodeSize    int         `json:"episode_size"`
	SeasonTypeName string      `json:"season_type_name"`
}

type biliSearchResp struct {
	Code int `json:"code"`
	Data struct {
		Result []struct {
			ResultType string      `json:"result_type"`
			Data       []biliMedia `json:"data"`
		} `json:"result"`
	} `json:"data"`
}

func (s *BilibiliSource) Search(ctx context.Context, keyword string) ([]SearchCandidate, error) {
	s.ensureSession(ctx)
	s.rateLimit()
	var resp biliSearchResp
	_, err := s.client.R().SetContext(ctx).SetResult(&resp).
		Get("https://api.bilibili.com/x/web-interface/search/all/v2?keyword=" + url.QueryEscape(keyword) + "&platform=pc&duration=0&order=totalrank")
	if err != nil {
		return nil, fmt.Errorf("bilibili search: %w", err)
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("bilibili search code=%d", resp.Code)
	}
	var out []SearchCandidate
	for _, group := range resp.Data.Result {
		if group.ResultType != "media_ft" && group.ResultType != "media_bangumi" {
			continue
		}
		for _, m := range group.Data {
			id := m.SeasonID
			if id <= 0 {
				id = m.MediaID
			}
			if id <= 0 {
				continue
			}
			year := 0
			switch v := m.Pubdate.(type) {
			case string:
				if t, e := time.Parse("2006-01-02", v); e == nil {
					year = t.Year()
				}
			case float64:
				if v > 0 {
					year = time.Unix(int64(v), 0).Year()
				}
			}
			if year == 0 && m.Pubtime > 0 {
				year = time.Unix(m.Pubtime, 0).Year()
			}
			out = append(out, SearchCandidate{
				ID:         strconv.FormatInt(id, 10),
				Title:      htmlTagRe.ReplaceAllString(m.Title, ""),
				Year:       year,
				TypeName:   m.SeasonTypeName,
				Episodes:   m.EpisodeSize,
				ProviderID: bilibiliProviderID,
			})
		}
	}
	return out, nil
}

type biliEpisode struct {
	ID        int64  `json:"id"`
	Cid       int64  `json:"cid"`
	Aid       int64  `json:"aid"`
	Title     string `json:"title"`
	LongTitle string `json:"long_title"`
	BadgeType int    `json:"badge_type"`
}

type biliEpListResp struct {
	Code   int `json:"code"`
	Result struct {
		Episodes []biliEpisode `json:"episodes"`
	} `json:"result"`
}

func (s *BilibiliSource) Episodes(ctx context.Context, candidateID string) ([]Episode, error) {
	s.ensureSession(ctx)
	s.rateLimit()
	var resp biliEpListResp
	_, err := s.client.R().SetContext(ctx).SetResult(&resp).
		Get("https://api.bilibili.com/pgc/view/web/ep/list?season_id=" + candidateID)
	if err != nil {
		return nil, fmt.Errorf("bilibili episodes: %w", err)
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("bilibili episodes code=%d", resp.Code)
	}
	var out []Episode
	for _, ep := range resp.Result.Episodes {
		if ep.BadgeType == 1 { // 预告
			continue
		}
		title := ep.LongTitle
		if title == "" {
			title = ep.Title
		}
		out = append(out, Episode{
			ID:     strconv.FormatInt(ep.ID, 10),
			Title:  title,
			Number: parseEpisodeNumber(title),
		})
	}
	return out, nil
}

// parseEpisodeNumber 从标题提取集号（"第N话"/"第N集"/纯数字）
func parseEpisodeNumber(title string) int {
	t := strings.TrimSpace(title)
	if n, e := strconv.Atoi(t); e == nil {
		return n
	}
	for _, prefix := range []string{"第", "EP", "Ep", "ep", "E"} {
		if strings.HasPrefix(t, prefix) {
			rest := strings.TrimPrefix(t, prefix)
			rest = strings.TrimLeft(rest, "0123456789")
			numStr := t[len(prefix) : len(t)-len(rest)]
			if n, e := strconv.Atoi(numStr); e == nil {
				return n
			}
		}
	}
	return 0
}

type biliXmlDoc struct {
	XMLName xml.Name `xml:"i"`
	D       []struct {
		P    string `xml:"p,attr"`
		Text string `xml:",chardata"`
	} `xml:"d"`
}

func (s *BilibiliSource) Danmaku(ctx context.Context, episodeID string) (*Danmaku, error) {
	s.ensureSession(ctx)
	s.rateLimit()
	// ep_id → cid
	var epResp biliEpListResp
	_, err := s.client.R().SetContext(ctx).SetResult(&epResp).
		Get("https://api.bilibili.com/pgc/view/web/ep/list?ep_id=" + episodeID)
	if err != nil {
		return nil, fmt.Errorf("bilibili ep detail: %w", err)
	}
	var cid int64
	for _, ep := range epResp.Result.Episodes {
		if strconv.FormatInt(ep.ID, 10) == episodeID {
			cid = ep.Cid
			break
		}
	}
	if cid <= 0 {
		return nil, fmt.Errorf("bilibili ep %s has no cid", episodeID)
	}
	s.rateLimit()
	raw, err := s.client.R().SetContext(ctx).
		Get("https://api.bilibili.com/x/v1/dm/list.so?oid=" + strconv.FormatInt(cid, 10))
	if err != nil {
		return nil, fmt.Errorf("bilibili danmaku xml: %w", err)
	}
	body := raw.Body()
	doc, perr := parseBiliXml(body)
	if perr != nil {
		// 可能是 zlib/deflate 压缩
		if dec, e2 := decompressBili(body); e2 == nil {
			doc, perr = parseBiliXml(dec)
		}
		if perr != nil {
			return nil, fmt.Errorf("bilibili danmaku parse: %w", perr)
		}
	}
	result := &Danmaku{ProviderID: bilibiliProviderID, Items: make([]DanmakuItem, 0, len(doc.D))}
	for _, d := range doc.D {
		p := strings.Split(d.P, ",")
		if len(p) < 8 {
			continue
		}
		sec, _ := strconv.ParseFloat(p[0], 64)
		mode, _ := strconv.Atoi(p[1])
		size, _ := strconv.Atoi(p[2])
		color, _ := strconv.ParseUint(p[3], 10, 32)
		ctime, _ := strconv.ParseInt(p[4], 10, 64)
		pool, _ := strconv.Atoi(p[5])
		weight := 0
		if len(p) > 8 {
			weight, _ = strconv.Atoi(p[8])
		}
		result.Items = append(result.Items, DanmakuItem{
			ID:         p[7],
			Progress:   int64(sec * 1000),
			Mode:       mode,
			FontSize:   size,
			Color:      uint32(color),
			Created:    ctime,
			Pool:       pool,
			Author:     p[6],
			Content:    d.Text,
			SourWeight: weight,
		})
	}
	result.SegmentTotal = 1
	return result, nil
}

func parseBiliXml(body []byte) (*biliXmlDoc, error) {
	var doc biliXmlDoc
	if err := xml.Unmarshal(body, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func decompressBili(body []byte) ([]byte, error) {
	if r, e := zlib.NewReader(bytes.NewReader(body)); e == nil {
		defer r.Close()
		return io.ReadAll(r)
	}
	r := flate.NewReader(bytes.NewReader(body))
	defer r.Close()
	return io.ReadAll(r)
}