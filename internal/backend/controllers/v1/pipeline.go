package v1

import (
	"strings"
	"time"

	"github.com/comozen/SubHUB/internal/backend/automation"
	"github.com/comozen/SubHUB/pkg/settings"
)

// ingestDebounce 入库事件合并窗口，批量入库只触发一次缓存重建
const ingestDebounce = 30 * time.Second

func (cb *ControllerBase) initPipeline() {
	cb.pipeline = automation.NewPipeline(cb.log, ingestDebounce, cb.runIndexStep, &translateStep{cb: cb})
}

// publishIngestEvent 校验事件路径归属后交给流水线
func (cb *ControllerBase) publishIngestEvent(ev automation.Event) {
	if cb.isUnderMediaRoots(ev.VideoFPath) == false {
		cb.log.Infoln("ingest event ignored, path not under media roots:", ev.VideoFPath)
		return
	}
	cb.pipeline.Publish(ev)
}

func (cb *ControllerBase) isUnderMediaRoots(videoFPath string) bool {
	commonSettings := settings.Get().CommonSettings
	for _, root := range commonSettings.MoviePaths {
		if root != "" && strings.HasPrefix(videoFPath, root) {
			return true
		}
	}
	for _, root := range commonSettings.SeriesPaths {
		if root != "" && strings.HasPrefix(videoFPath, root) {
			return true
		}
	}
	return false
}
