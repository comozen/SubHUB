package v1

import (
	"github.com/comozen/SubHUB/pkg/mix_media_info"
)

type originInfoTarget struct {
	path    string
	isMovie bool
}

// prefetchOriginInfo 新入库条目后台逐条补齐 origin_country / original_language，
// 串行执行避免整批入库时打满 TMDB 限速；缓存里已有两个字段的条目会直接跳过
func (cb *ControllerBase) prefetchOriginInfo(targets []originInfoTarget) {

	if len(targets) == 0 {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				cb.log.Errorln("prefetchOriginInfo panic", r)
			}
		}()
		for _, target := range targets {
			if err := mix_media_info.CacheOriginInfo(cb.fileDownloader.MediaInfoDealers, target.path, target.isMovie); err != nil {
				cb.log.Warningln("prefetchOriginInfo", target.path, err)
			}
		}
	}()
}
