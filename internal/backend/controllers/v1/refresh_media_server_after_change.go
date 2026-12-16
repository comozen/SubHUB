package v1

import (
	mediaServerHelper "github.com/comozen/SubHUB/pkg/logic/media_server_helper"
	"github.com/comozen/SubHUB/pkg/settings"
)

// refreshMediaServerAfterSubtitleChange 让媒体服务器识别到新增的字幕文件，只按物理路径刷新这一个视频。
// 查不到或刷新失败都只记日志，译文已经落盘，不影响翻译结果。
func (cb *ControllerBase) refreshMediaServerAfterSubtitleChange(videoFPath string) {

	msSettings := settings.Get().MediaServerSettings
	if msSettings == nil || msSettings.Enable == false {
		return
	}

	helper := mediaServerHelper.NewMediaServerHelper(cb.fileDownloader.MediaInfoDealers)

	hit, err := helper.RefreshOneVideoSubListByPhysicalPath(msSettings, videoFPath)
	if err != nil {
		cb.log.Errorln("refreshMediaServerAfterSubtitleChange.RefreshOne", videoFPath, err)
		return
	}
	if hit == false {
		cb.log.Infoln("refreshMediaServerAfterSubtitleChange, video not found in media server item id cache, skip:", videoFPath)
	}
}
