package v1

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/comozen/SubHUB/internal/dao"
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg/translate_eval"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// RegenerateAss 用现有的源字幕与译文重新拼一份双语 ASS，不重新调用 AI。
// 原字幕文件保留，记录改为指向新的 .zh.ass。
func (cb *ControllerBase) RegenerateAss(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "RegenerateAss", err)
	}()

	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return
	}

	var record models.TaskRecord
	err = dao.GetDb().First(&record, recordID).Error
	if err != nil {
		return
	}

	// 老翻译记录没有 kind 字段，只排除明确的时间轴校准任务
	if record.Kind == models.TaskKindTimelineFix {
		err = errors.New("只有翻译任务可以重新生成 ASS")
		return
	}
	if record.SourceSubContent == "" {
		err = errors.New("缺少源字幕缓存，请先打开一次双语对照")
		return
	}

	var sourceCues []translate_eval.Cue
	sourceCues, err = translate_eval.ParseSrt(record.SourceSubContent)
	if err != nil {
		return
	}

	var subBytes []byte
	subBytes, err = os.ReadFile(record.SubFPath)
	if err != nil {
		return
	}
	if translate_eval.HasSubHubMarker(string(subBytes)) == false {
		err = errors.New("字幕文件不是本程序生成的，可能已被替换，无法重新生成双语 ASS")
		return
	}

	var chineseTexts []string
	chineseTexts, err = parseChineseTexts(record.SubFPath, subBytes)
	if err != nil {
		return
	}

	// 译文文件被替换成别的版本时条数会变，逐条配对会错位，直接拒绝
	if len(chineseTexts) != len(sourceCues) {
		err = fmt.Errorf("译文字幕 %d 条与源字幕 %d 条不一致，文件可能已被替换，无法生成双语 ASS",
			len(chineseTexts), len(sourceCues))
		return
	}

	translated := make([]translate_eval.Cue, len(sourceCues))
	for i := range sourceCues {
		translated[i] = sourceCues[i]
		if i < len(chineseTexts) {
			translated[i].Text = chineseTexts[i]
		}
	}

	var assContent string
	assContent, err = translate_eval.ToAss(sourceCues, translated)
	if err != nil {
		return
	}

	videoDir := filepath.Dir(record.VideoFPath)
	videoName := strings.TrimSuffix(filepath.Base(record.VideoFPath), filepath.Ext(record.VideoFPath))
	assFPath := filepath.Join(videoDir, videoName+".zh.ass")

	if err = os.WriteFile(assFPath, []byte(assContent), 0644); err != nil {
		return
	}

	if err = dao.GetDb().Model(&models.TaskRecord{}).Where("id = ?", recordID).
		Update("sub_f_path", assFPath).Error; err != nil {
		return
	}

	cb.log.Infoln("RegenerateAss", recordID, assFPath, len(translated), "cues")

	// 字幕文件变了，刷新该视频的本地缓存，再通知媒体服务器
	cb.videoListHelper.RefreshOneVideoSubs(record.VideoFPath)
	cb.refreshMediaServerAfterSubtitleChange(record.VideoFPath)

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}

// parseChineseTexts 从现有译文字幕里取中文行，SRT 和双语 ASS 都支持
func parseChineseTexts(subFPath string, content []byte) ([]string, error) {

	if strings.HasSuffix(strings.ToLower(subFPath), ".ass") {
		cues, err := translate_eval.ParseBilingualAss(string(content))
		if err != nil {
			return nil, err
		}
		texts := make([]string, len(cues))
		for i, oneCue := range cues {
			texts[i] = oneCue.Chinese
		}
		return texts, nil
	}

	cues, err := translate_eval.ParseSrt(string(content))
	if err != nil {
		return nil, err
	}
	texts := make([]string, len(cues))
	for i, oneCue := range cues {
		texts[i] = oneCue.Text
	}
	return texts, nil
}
