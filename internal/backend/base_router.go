package backend

import (
	"fmt"
	"net/http"
	"os"

	"github.com/comozen/SubHUB/internal/backend/controllers/base"
	v1 "github.com/comozen/SubHUB/internal/backend/controllers/v1"
	"github.com/comozen/SubHUB/internal/backend/middle"
	"github.com/comozen/SubHUB/pkg/downloader"
	"github.com/comozen/SubHUB/pkg/logic/file_downloader"
	"github.com/comozen/SubHUB/pkg/logic/pre_job"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/tmdb_api"
	"github.com/gin-gonic/gin"
)

func InitRouter(
	router *gin.Engine,
	fileDownloader *file_downloader.FileDownloader,
	downloader *downloader.Downloader,
	restartSignal chan interface{},
	preJob *pre_job.PreJob,
) (*base.ControllerBase, *v1.ControllerBase) {

	// ----------------------------------------------
	// 设置 TMDB API 的本地 Client，用户自己的 API Key
	var err error
	var tmdbApi *tmdb_api.TmdbApi
	if settings.Get().AdvancedSettings.TmdbApiSettings.Enable == true &&
		settings.Get().AdvancedSettings.TmdbApiSettings.ApiKey != "" {

		tmdbApi, err = tmdb_api.NewTmdbHelper(fileDownloader.Log, settings.Get().AdvancedSettings.TmdbApiSettings.ApiKey, settings.Get().AdvancedSettings.TmdbApiSettings.UseAlternateBaseURL)
		if err != nil {
			fileDownloader.Log.Panicln("NewTmdbHelper", err)
		}
	}
	fileDownloader.MediaInfoDealers.SetTmdbHelperInstance(tmdbApi)
	// ----------------------------------------------

	cbBase := base.NewControllerBase(fileDownloader, restartSignal, preJob)
	cbV1 := v1.NewControllerBase(fileDownloader, downloader, restartSignal)

	// --------------------------------------------------
	// 静态文件服务器
	// 媒体文件只接受带有效签名的 URL（视频/字幕/海报均由浏览器直接请求）
	mediaRoutes := router.Group("/", middle.CheckMediaAuth())
	// 添加电影的
	for i, path := range settings.Get().CommonSettings.MoviePaths {
		nowUrl := "/movie_dir_" + fmt.Sprintf("%d", i)
		cbV1.SetPathUrlMapItem(path, nowUrl)
		mediaRoutes.StaticFS(nowUrl, noDirListingFS{http.Dir(path)})
	}
	// 添加连续剧的
	for i, path := range settings.Get().CommonSettings.SeriesPaths {
		nowUrl := "/series_dir_" + fmt.Sprintf("%d", i)
		cbV1.SetPathUrlMapItem(path, nowUrl)
		mediaRoutes.StaticFS(nowUrl, noDirListingFS{http.Dir(path)})
	}
	// 卡片封面用的海报缩略图，签名规则和媒体文件一致
	mediaRoutes.GET("/poster_thumb/*filepath", cbV1.PosterThumb)

	// 路径映射就绪后后台补齐海报和电影字幕信息缓存，列表接口随后就能直接下发卡片数据
	cbV1.WarmUpCardCache()

	// --------------------------------------------------
	// 基础的路由
	router.GET("/system-status", cbBase.SystemStatusHandler)

	router.POST("/pre-job", cbBase.PreJobHandler)

	router.POST("/setup", cbBase.SetupHandler)

	router.POST("/login", cbBase.LoginHandler)
	router.POST("/logout", middle.CheckAuth(), cbBase.LogoutHandler)

	router.POST("/change-pwd", middle.CheckAuth(), cbBase.ChangePwdHandler)
	router.POST("/change-username", middle.CheckAuth(), cbBase.ChangeUsernameHandler)

	router.POST("/check-path", cbBase.CheckPathHandler)

	router.POST("/check-cron", cbBase.CheckCronHandler)

	router.GET("/def-settings", cbBase.DefSettingsHandler)

	router.POST("/check-media-server-settings", cbBase.CheckMediaServerSettingsHandler)

	router.POST("/check-tmdb-api-settings", cbBase.CheckTmdbApiHandler)

	router.POST("/check-ai-settings", middle.CheckAuth(), cbBase.CheckAiSettingsHandler)

	// v1路由: /v1/xxx
	GroupV1 := router.Group("/" + cbV1.GetVersion())
	{
		GroupV1.Use(middle.CheckAuth())

		GroupV1.GET("/settings", cbV1.SettingsHandler)
		GroupV1.PUT("/settings", cbV1.SettingsHandler)
		GroupV1.POST("/settings/generate-api-key", cbV1.GenerateApiKeyHandler)

		GroupV1.GET("/video/list/refresh-status", cbV1.RefreshVideoListStatusHandler)

		GroupV1.POST("/video/list/refresh_main_list", cbV1.RefreshMainList)
		GroupV1.GET("/video/list/video_main_list", cbV1.VideoMainList)
		GroupV1.POST("/video/list/movie_poster", cbV1.MoviePoster)
		GroupV1.POST("/video/list/series_poster", cbV1.SeriesPoster)
		GroupV1.POST("/video/list/one_movie_subs", cbV1.OneMovieSubs)
		GroupV1.POST("/video/list/one_series_subs", cbV1.OneSeriesSubs)

		GroupV1.GET("/library/watch/status", cbV1.LibraryWatchStatus)
		GroupV1.POST("/library/watch/toggle", cbV1.ToggleLibraryWatch)

		GroupV1.POST("/subtitles/refresh_media_server_sub_list", cbV1.RefreshMediaServerSubList)
		GroupV1.POST("/subtitles/translate_embedded", cbV1.TranslateEmbeddedSub)
		GroupV1.GET("/tasks", cbV1.ListTasks)
		GroupV1.POST("/tasks/cleanup", cbV1.CleanupTasks)
		GroupV1.DELETE("/tasks/:id", cbV1.DeleteTask)
		GroupV1.POST("/tasks/:id/cancel", cbV1.CancelTask)
		GroupV1.POST("/tasks/:id/compare", cbV1.TaskCompare)
		GroupV1.POST("/tasks/:id/regenerate-ass", cbV1.RegenerateAss)
		GroupV1.POST("/subtitles/manual_upload_2_local", cbV1.ManualUploadSubtitle2Local)
		GroupV1.POST("/subtitles/fix_timeline", cbV1.FixSubtitleTimeline)
		GroupV1.POST("/subtitles/delete_one", cbV1.DeleteSubtitle)
		GroupV1.GET("/subtitles/list_manual_upload_2_local_job", cbV1.ListManualUploadSubtitle2LocalJob)

		GroupV1.POST("/preview/search_other_web", cbV1.PreviewSearchOtherWeb)

		GroupV1.POST("/danmaku/search", cbV1.SearchDanmaku)
		GroupV1.POST("/danmaku/download", cbV1.DownloadDanmaku)
	}

	// 外部 API 路由: /api/v1/xxx，使用设置里的外部 API Token 认证
	GroupAPIV1 := router.Group("/api/v1")
	{
		GroupAPIV1.Use(middle.CheckApiAuth())

		GroupAPIV1.POST("/add-event", cbV1.AddEventHandler)
		// add-job 是旧路径，MoviePilot 插件硬编码调用，保留兼容
		GroupAPIV1.POST("/add-job", cbV1.AddEventHandler)
		GroupAPIV1.GET("/job-status", cbV1.GetJobStatusHandler)
	}

	// 媒体目录监控：本地盘生效，网络挂载自动跳过（日志里会注明原因）
	cbV1.StartLibraryWatch()

	return cbBase, cbV1
}

// noDirListingFS 只允许请求具体文件，目录请求一律 404，避免媒体库被目录浏览
type noDirListingFS struct {
	http.FileSystem
}

func (f noDirListingFS) Open(name string) (http.File, error) {
	file, err := f.FileSystem.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if info.IsDir() {
		_ = file.Close()
		return nil, os.ErrNotExist
	}
	return file, nil
}
