package v1

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/comozen/SubHUB/internal/backend/automation"
	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/ffmpeg_helper"
	"github.com/comozen/SubHUB/pkg/language"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_helper"
	language2 "github.com/comozen/SubHUB/pkg/types/language"
)

// translateStep 入库后自动翻译内封字幕轨
type translateStep struct {
	cb *ControllerBase
}

func (s *translateStep) Kind() string {
	return models.TaskKindTranslate
}

func (s *translateStep) Enabled() bool {
	ai := settings.Get().AiSettings
	if ai == nil || ai.Enable == false || ai.AutoTranslateOnIngest == false {
		return false
	}
	return ai.BaseUrl != "" && ai.Model != ""
}

func (s *translateStep) ShouldRun(ev automation.Event) (bool, string) {

	if ev.IsBluray {
		return false, "蓝光原盘不参与自动翻译"
	}
	if pkg.IsFile(ev.VideoFPath) == false {
		return false, "视频文件不存在"
	}

	var count int64
	if err := dao.GetDb().Model(&models.TaskRecord{}).
		Where("kind = ? AND video_f_path = ? AND status IN ?",
			models.TaskKindTranslate, ev.VideoFPath,
			[]string{models.TaskStatusPending, models.TaskStatusRunning, models.TaskStatusDone}).
		Count(&count).Error; err == nil && count > 0 {
		return false, "已有翻译任务"
	}

	if s.cb.hasChineseExternalSub(ev.VideoFPath) {
		return false, "已有外挂中文字幕"
	}

	subs, err := ffmpeg_helper.ProbeEmbeddedTextSubs(ev.VideoFPath)
	if err != nil {
		return false, "内封字幕轨探测失败：" + err.Error()
	}
	if len(subs) == 0 {
		return false, "没有内封文本字幕轨"
	}
	for _, sub := range subs {
		if isChineseSubTrack(sub) {
			return false, "已有内封中文字幕"
		}
	}
	if pickSourceStream(subs) < 0 {
		return false, "没有可翻译的非中文文本轨"
	}

	return true, ""
}

func (s *translateStep) Run(ctx context.Context, ev automation.Event) error {

	subs, err := ffmpeg_helper.ProbeEmbeddedTextSubs(ev.VideoFPath)
	if err != nil {
		return err
	}
	streamIndex := pickSourceStream(subs)
	if streamIndex < 0 {
		return errors.New("没有可翻译的非中文文本轨")
	}

	record, err := s.cb.acceptTranslate(ev.VideoFPath, streamIndex, "")
	if err != nil {
		return err
	}

	s.cb.log.Infoln("translateStep accepted", record.ID, ev.VideoFPath, "stream", streamIndex)
	return nil
}

// hasChineseExternalSub 外挂字幕里已有中文，弹幕不算
func (cb *ControllerBase) hasChineseExternalSub(videoFPath string) bool {

	subs, err := sub_helper.SearchMatchedSubFileByOneVideo(cb.log, videoFPath)
	if err != nil {
		cb.log.Errorln("hasChineseExternalSub", videoFPath, err)
		return false
	}
	for _, sub := range subs {
		if sub_helper.IsDanmakuSub(sub) {
			continue
		}
		if isChineseSubFileName(sub) {
			return true
		}
	}
	return false
}

var chineseSubTokens = map[string]struct{}{
	"chs": {}, "cht": {}, "zh": {}, "cn": {}, "tw": {}, "hk": {}, "sg": {}, "mo": {},
	"chinese": {}, "mandarin": {}, "hans": {}, "hant": {},
	"简": {}, "繁": {}, "简体": {}, "繁体": {}, "中文": {}, "中字": {}, "国语": {}, "国配": {},
}

// isChineseSubFileName 文件名里的语言标记是否表示中文字幕
func isChineseSubFileName(subFPath string) bool {

	name := strings.TrimSuffix(filepath.Base(subFPath), filepath.Ext(subFPath))
	tokens := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		switch r {
		case '.', '_', ' ', '-', '[', ']', '(', ')', '&', '+':
			return true
		}
		return false
	})
	for _, token := range tokens {
		if _, bok := chineseSubTokens[token]; bok {
			return true
		}
	}
	return false
}

// isChineseSubTrack 内封轨的语言或标题是否表示中文
func isChineseSubTrack(sub ffmpeg_helper.EmbeddedSubInfo) bool {
	return isChineseSubTrackInfo(sub.Language, sub.Title)
}

// isChineseSubTrackInfo 内封轨判中文的共用口径，翻译选源与界面胶囊都走这里
func isChineseSubTrackInfo(languageISO, title string) bool {

	if isChineseLanguage(languageISO) {
		return true
	}
	title = strings.ToLower(title)
	for _, keyword := range []string{"中文", "简体", "繁体", "简英", "中英", "国语", "中字", "chinese", "mandarin"} {
		if strings.Contains(title, keyword) {
			return true
		}
	}
	return false
}

func isChineseLanguage(iso string) bool {

	switch language.ISOString2SupportLang(iso) {
	case language2.ChineseSimple, language2.ChineseTraditional,
		language2.ChineseSimpleEnglish, language2.ChineseTraditionalEnglish,
		language2.ChineseSimpleJapanese, language2.ChineseTraditionalJapanese,
		language2.ChineseSimpleKorean, language2.ChineseTraditionalKorean:
		return true
	}
	switch strings.ToLower(strings.TrimSpace(iso)) {
	case "zh", "chi", "zho", "cmn", "yue", "cn", "tw", "hk", "sg", "mo":
		return true
	}
	return false
}

func isEnglishLanguage(iso string) bool {

	if language.ISOString2SupportLang(iso) == language2.English {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(iso)) {
	case "en", "eng":
		return true
	}
	return false
}

// pickSourceStream 在非中文文本轨里选源，英文优先，其次默认轨、强制轨
func pickSourceStream(subs []ffmpeg_helper.EmbeddedSubInfo) int {

	best := -1
	bestScore := -1
	for _, sub := range subs {
		if isChineseSubTrack(sub) {
			continue
		}
		score := 0
		if isEnglishLanguage(sub.Language) {
			score += 4
		}
		if sub.IsDefault {
			score += 2
		}
		if sub.IsForced {
			score += 1
		}
		if score > bestScore {
			best = sub.Index
			bestScore = score
		}
	}
	return best
}
