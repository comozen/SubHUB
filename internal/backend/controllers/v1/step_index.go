package v1

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/comozen/SubHUB/internal/backend/automation"
	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/decode"
	mediaServerHelper "github.com/comozen/SubHUB/pkg/logic/media_server_helper"
	"github.com/comozen/SubHUB/pkg/path_helper"
	"github.com/comozen/SubHUB/pkg/search"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/sub_helper"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/comozen/SubHUB/pkg/video_list_helper"
)

// recentItemIDLimit 增量索引后合并媒体服务器最近条目数，覆盖一批入库即可
const recentItemIDLimit = 100

type ingestTarget struct {
	videoFPath   string
	mainRootPath string
}

// runIndexStep 按事件增量建立缓存；返回错误时流水线会跳过所有下游 step
func (cb *ControllerBase) runIndexStep(ctx context.Context, events []automation.Event) error {

	if cb.videoScanAndRefreshHelperLocker.Lock() == false {
		return errors.New("媒体库正在扫描，跳过本次索引")
	}
	cb.videoScanStatus.setRunning(true)
	defer func() {
		cb.videoScanStatus.setRunning(false)
		cb.videoScanAndRefreshHelperLocker.Unlock()
	}()

	startT := time.Now()
	movies, seriesRoots, skipped := cb.classifyIngestEvents(events)

	indexed := 0
	originTargets := make([]originInfoTarget, 0, len(movies)+len(seriesRoots))
	for _, target := range movies {
		if err := cb.indexOneMovie(target); err != nil {
			cb.log.Errorln("runIndexStep.indexOneMovie", target.videoFPath, err)
			skipped = append(skipped, target.videoFPath)
			continue
		}
		indexed++
		originTargets = append(originTargets, originInfoTarget{path: target.videoFPath, isMovie: true})
	}
	for seriesRoot, mainRootPath := range seriesRoots {
		if err := cb.indexOneSeries(seriesRoot, mainRootPath); err != nil {
			cb.log.Errorln("runIndexStep.indexOneSeries", seriesRoot, err)
			skipped = append(skipped, seriesRoot)
			continue
		}
		indexed++
		originTargets = append(originTargets, originInfoTarget{path: seriesRoot, isMovie: false})
	}
	cb.prefetchOriginInfo(originTargets)

	// 新入库的条目要进 item id 缓存，否则翻译完成后刷不到媒体服务器
	msSettings := settings.Get().MediaServerSettings
	if msSettings != nil && msSettings.Enable == true {
		helper := mediaServerHelper.NewMediaServerHelper(cb.fileDownloader.MediaInfoDealers)
		if err := helper.MergeRecentItemIDs(msSettings, recentItemIDLimit); err != nil {
			cb.log.Errorln("runIndexStep.MergeRecentItemIDs", err)
		}
	}

	cb.log.Infoln("runIndexStep done, events:", len(events), "indexed:", indexed,
		"skipped:", len(skipped), "cost:", time.Since(startT).Seconds(), "s")
	for _, one := range skipped {
		cb.log.Infoln("runIndexStep skipped:", one)
	}

	return nil
}

// classifyIngestEvents 按媒体库根目录把事件分成电影、剧集和跳过三类，剧集按根目录去重
func (cb *ControllerBase) classifyIngestEvents(events []automation.Event) ([]ingestTarget, map[string]string, []string) {

	movies := make([]ingestTarget, 0)
	seriesRoots := make(map[string]string)
	skipped := make([]string, 0)
	seenMovies := make(map[string]struct{})

	commonSettings := settings.Get().CommonSettings
	for _, ev := range events {
		if ev.IsBluray {
			skipped = append(skipped, ev.VideoFPath+"（蓝光原盘）")
			continue
		}
		if pkg.IsFile(ev.VideoFPath) == false {
			skipped = append(skipped, ev.VideoFPath+"（文件不存在）")
			continue
		}
		if root := matchMediaRoot(commonSettings.MoviePaths, ev.VideoFPath); root != "" {
			if _, bok := seenMovies[ev.VideoFPath]; bok {
				continue
			}
			seenMovies[ev.VideoFPath] = struct{}{}
			movies = append(movies, ingestTarget{videoFPath: ev.VideoFPath, mainRootPath: root})
			continue
		}
		if root := matchMediaRoot(commonSettings.SeriesPaths, ev.VideoFPath); root != "" {
			seriesRoot := decode.GetSeriesDirRootFPath(ev.VideoFPath)
			if seriesRoot == "" {
				skipped = append(skipped, ev.VideoFPath+"（找不到剧集根目录，缺少 tvshow.nfo）")
				continue
			}
			seriesRoots[seriesRoot] = root
			continue
		}
		skipped = append(skipped, ev.VideoFPath+"（不在媒体库目录内）")
	}

	return movies, seriesRoots, skipped
}

func matchMediaRoot(roots []string, videoFPath string) string {
	for _, root := range roots {
		if root != "" && strings.HasPrefix(videoFPath, root) {
			return root
		}
	}
	return ""
}

// indexOneMovie 追加主列表并重建这一个视频的字幕信息缓存
func (cb *ControllerBase) indexOneMovie(target ingestTarget) error {

	added, err := cb.downloader.AppendMovieToMainList(backend2.MovieInfoV2{
		Name:             path_helper.MovieDisplayName(target.videoFPath, target.mainRootPath),
		MainRootDirFPath: target.mainRootPath,
		VideoFPath:       target.videoFPath,
	})
	if err != nil {
		return err
	}
	if added {
		cb.log.Infoln("indexOneMovie appended to main list:", target.videoFPath)
	}

	matchedSubs, err := sub_helper.SearchMatchedSubFileByOneVideo(cb.log, target.videoFPath)
	if err != nil {
		return err
	}
	cb.videoListHelper.PutMovieSubCache(target.videoFPath, video_list_helper.MovieSubCacheEntry{
		SubFPathList: matchedSubs,
		EmbeddedSubs: cb.probeEmbeddedSubs(target.videoFPath),
	})

	return nil
}

// indexOneSeries 追加主列表并重扫这一部剧集的字幕信息缓存
func (cb *ControllerBase) indexOneSeries(seriesRoot, mainRootPath string) error {

	added, err := cb.downloader.AppendSeriesToMainList(backend2.SeasonInfoV2{
		Name:             filepath.Base(seriesRoot),
		MainRootDirFPath: mainRootPath,
		RootDirPath:      seriesRoot,
	})
	if err != nil {
		return err
	}
	if added {
		cb.log.Infoln("indexOneSeries appended to main list:", seriesRoot)
	}

	seasonInfo, err := search.SeriesAllEpsAndSubtitles(cb.log, seriesRoot)
	if err != nil {
		return err
	}
	cb.fillSeriesEmbeddedSubs(seasonInfo)
	cb.videoListHelper.PutSeriesSubCache(seriesRoot, seasonInfo)

	return nil
}
