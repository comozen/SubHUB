package downloader

import (
	"path/filepath"

	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/path_helper"
	backend2 "github.com/comozen/SubHUB/pkg/types/backend"

	"github.com/comozen/SubHUB/pkg/strcut_json"
)

func (d *Downloader) SetMovieAndSeasonInfo(movieInfos []backend2.MovieInfo, seasonInfos []backend2.SeasonInfo) {
	d.cacheLocker.Lock()
	defer d.cacheLocker.Unlock()

	d.setMovieAndSeasonInfo(movieInfos, seasonInfos)
}

func (d *Downloader) GetMovieInfoAndSeasonInfo() ([]backend2.MovieInfo, []backend2.SeasonInfo) {
	// 需要把本实例中的缓存 map 转换到 Web 传递的结构体中
	d.cacheLocker.Lock()
	defer d.cacheLocker.Unlock()
	// 全部都获取
	return d.getMovieInfoAndSeasonInfo(0)
}

func (d *Downloader) setMovieAndSeasonInfo(movieInfos []backend2.MovieInfo, seasonInfos []backend2.SeasonInfo, skip ...bool) {
	// 需要把 Web 传递的结构体 转换到 本实例中的缓存 map

	// 清空
	d.movieInfoMap = make(map[string]MovieInfo)
	d.seasonInfoMap = make(map[string]SeasonInfo)

	for _, movieInfo := range movieInfos {

		nowMovieInfo := MovieInfo{
			Name:                     movieInfo.Name,
			DirRootUrl:               movieInfo.DirRootUrl,
			VideoFPath:               movieInfo.VideoFPath,
			VideoUrl:                 movieInfo.VideoUrl,
			MediaServerInsideVideoID: movieInfo.MediaServerInsideVideoID,
			SubFPathList:             make([]string, 0),
		}
		nowMovieInfo.SubFPathList = append(nowMovieInfo.SubFPathList, movieInfo.SubFPathList...)
		d.movieInfoMap[movieInfo.VideoFPath] = nowMovieInfo
	}

	for _, seasonInfo := range seasonInfos {

		nowSeasonInfo := SeasonInfo{
			Name:            seasonInfo.Name,
			RootDirPath:     seasonInfo.RootDirPath,
			DirRootUrl:      seasonInfo.DirRootUrl,
			OneVideoInfoMap: make(map[string]OneVideoInfo),
		}

		for _, oneVideoInfo := range seasonInfo.OneVideoInfos {

			nowOneVideoInfo := OneVideoInfo{
				Name:                     oneVideoInfo.Name,
				VideoFPath:               oneVideoInfo.VideoFPath,
				VideoUrl:                 oneVideoInfo.VideoUrl,
				Season:                   oneVideoInfo.Season,
				Episode:                  oneVideoInfo.Episode,
				MediaServerInsideVideoID: oneVideoInfo.MediaServerInsideVideoID,
				SubFPathList:             make([]string, 0),
			}
			nowOneVideoInfo.SubFPathList = append(nowOneVideoInfo.SubFPathList, oneVideoInfo.SubFPathList...)

			nowSeasonInfo.OneVideoInfoMap[oneVideoInfo.VideoFPath] = nowOneVideoInfo
		}

		d.seasonInfoMap[seasonInfo.RootDirPath] = nowSeasonInfo
	}

	if len(skip) > 0 && skip[0] == true {

	} else {
		err := d.saveVideoListCache(movieInfos, seasonInfos)
		if err != nil {
			d.log.Errorln("saveVideoListCache err:", err)
			return
		}
	}
}

func (d *Downloader) getMovieInfoAndSeasonInfo(AllorFrontorEnd int) ([]backend2.MovieInfo, []backend2.SeasonInfo) {

	outMovieInfos := make([]backend2.MovieInfo, 0)
	outSeasonInfo := make([]backend2.SeasonInfo, 0)
	// AllorFrontorEnd == 0, 全部, AllorFrontorEnd == 1, MovieInfo, AllorFrontorEnd == 2, SeasonInfo
	if AllorFrontorEnd == 0 || AllorFrontorEnd == 1 {

		for _, movieInfo := range d.movieInfoMap {

			nowMovieInfo := backend2.MovieInfo{
				Name:                     movieInfo.Name,
				DirRootUrl:               movieInfo.DirRootUrl,
				VideoFPath:               movieInfo.VideoFPath,
				VideoUrl:                 movieInfo.VideoUrl,
				MediaServerInsideVideoID: movieInfo.MediaServerInsideVideoID,
				SubFPathList:             make([]string, 0),
			}
			nowMovieInfo.SubFPathList = append(nowMovieInfo.SubFPathList, movieInfo.SubFPathList...)
			outMovieInfos = append(outMovieInfos, nowMovieInfo)
		}
	}

	if AllorFrontorEnd == 0 || AllorFrontorEnd == 2 {

		for _, seasonInfo := range d.seasonInfoMap {

			nowSeasonInfo := backend2.SeasonInfo{
				Name:          seasonInfo.Name,
				RootDirPath:   seasonInfo.RootDirPath,
				DirRootUrl:    seasonInfo.DirRootUrl,
				OneVideoInfos: make([]backend2.OneVideoInfo, 0),
			}

			for _, oneVideoInfo := range seasonInfo.OneVideoInfoMap {

				nowOneVideoInfo := backend2.OneVideoInfo{

					Name:                     oneVideoInfo.Name,
					VideoFPath:               oneVideoInfo.VideoFPath,
					VideoUrl:                 oneVideoInfo.VideoUrl,
					Season:                   oneVideoInfo.Season,
					Episode:                  oneVideoInfo.Episode,
					MediaServerInsideVideoID: oneVideoInfo.MediaServerInsideVideoID,
					SubFPathList:             make([]string, 0),
				}
				nowOneVideoInfo.SubFPathList = append(nowOneVideoInfo.SubFPathList, oneVideoInfo.SubFPathList...)
				nowSeasonInfo.OneVideoInfos = append(nowSeasonInfo.OneVideoInfos, nowOneVideoInfo)
			}

			outSeasonInfo = append(outSeasonInfo, nowSeasonInfo)
		}
	}

	return outMovieInfos, outSeasonInfo
}

func (d *Downloader) saveVideoListCache(movieInfos []backend2.MovieInfo, seasonInfos []backend2.SeasonInfo) error {

	// 缓存下来
	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return err
	}

	movieInfosFileName := filepath.Join(cacheCenterFolder, "movie_infos.json")
	seasonInfosFileName := filepath.Join(cacheCenterFolder, "season_infos.json")

	if movieInfos != nil && len(movieInfos) > 0 {
		err = strcut_json.ToFile(movieInfosFileName, movieInfos)
		if err != nil {
			return err
		}
	}

	if seasonInfos != nil && len(seasonInfos) > 0 {
		err = strcut_json.ToFile(seasonInfosFileName, seasonInfos)
		if err != nil {
			return err
		}
	}

	return nil
}

func (d *Downloader) loadVideoListCache() error {

	// 缓存下来
	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return err
	}

	movieInfosFileName := filepath.Join(cacheCenterFolder, "movie_infos.json")
	seasonInfosFileName := filepath.Join(cacheCenterFolder, "season_infos.json")

	movieInfos := make([]backend2.MovieInfo, 0)
	seasonInfos := make([]backend2.SeasonInfo, 0)

	if pkg.IsFile(movieInfosFileName) == true {
		err = strcut_json.ToStruct(movieInfosFileName, &movieInfos)
		if err != nil {
			return err
		}
	}

	if pkg.IsFile(seasonInfosFileName) == true {
		err = strcut_json.ToStruct(seasonInfosFileName, &seasonInfos)
		if err != nil {
			return err
		}
	}

	d.setMovieAndSeasonInfo(movieInfos, seasonInfos, true)

	return nil
}

// SetMovieAndSeasonInfoV2 只把第一级目录的信息给缓存下来，比如 x:\电影\壮志凌云\壮志凌云.mp4 或者是连续剧的 x:\连续剧\绝命毒师 根目录
func (d *Downloader) SetMovieAndSeasonInfoV2(mainList *backend2.NormalScanVideoResult) error {

	d.cacheLocker.Lock()
	defer d.cacheLocker.Unlock()
	// 缓存下来
	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return err
	}
	var movieInfos = make([]backend2.MovieInfoV2, 0)
	var seasonInfos = make([]backend2.SeasonInfoV2, 0)

	movieInfosFileName := filepath.Join(cacheCenterFolder, "movie_main_list.json")
	seasonInfosFileName := filepath.Join(cacheCenterFolder, "season_main_list.json")

	if mainList != nil && mainList.MoviesDirMap != nil {

		mainList.MoviesDirMap.Any(func(movieDirRootPath interface{}, moviesFPath interface{}) bool {

			oneMovieDirRootPath := movieDirRootPath.(string)
			for _, movieFPath := range moviesFPath.([]string) {
				movieInfos = append(movieInfos, backend2.MovieInfoV2{
					Name:             path_helper.MovieDisplayName(movieFPath, oneMovieDirRootPath),
					MainRootDirFPath: oneMovieDirRootPath,
					VideoFPath:       movieFPath,
				})
			}
			return false
		})

		err = strcut_json.ToFile(movieInfosFileName, movieInfos)
		if err != nil {
			return err
		}
	}

	if mainList != nil && mainList.SeriesDirMap != nil {

		mainList.SeriesDirMap.Any(func(seriesRootPathName interface{}, seriesNames interface{}) bool {

			oneSeriesRootPathName := seriesRootPathName.(string)
			for _, oneSeriesRootDir := range seriesNames.([]string) {
				seasonInfos = append(seasonInfos, backend2.SeasonInfoV2{
					Name:             filepath.Base(oneSeriesRootDir),
					MainRootDirFPath: oneSeriesRootPathName,
					RootDirPath:      oneSeriesRootDir,
				})
			}
			return false
		})

		err = strcut_json.ToFile(seasonInfosFileName, seasonInfos)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetMovieInfoAndSeasonInfoV2 只把第一级目录的信息给缓存下来，比如 x:\电影\壮志凌云\壮志凌云.mp4 或者是连续剧的 x:\连续剧\绝命毒师 根目录
func (d *Downloader) GetMovieInfoAndSeasonInfoV2() ([]backend2.MovieInfoV2, []backend2.SeasonInfoV2, error) {
	// 需要把本实例中的缓存 map 转换到 Web 传递的结构体中
	d.cacheLocker.Lock()
	defer d.cacheLocker.Unlock()

	// 缓存下来
	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return nil, nil, err
	}

	movieInfosFileName := filepath.Join(cacheCenterFolder, "movie_main_list.json")
	seasonInfosFileName := filepath.Join(cacheCenterFolder, "season_main_list.json")

	movieInfos := make([]backend2.MovieInfoV2, 0)
	seasonInfos := make([]backend2.SeasonInfoV2, 0)

	if pkg.IsFile(movieInfosFileName) == true {
		err = strcut_json.ToStruct(movieInfosFileName, &movieInfos)
		if err != nil {
			return nil, nil, err
		}
	}

	if pkg.IsFile(seasonInfosFileName) == true {
		err = strcut_json.ToStruct(seasonInfosFileName, &seasonInfos)
		if err != nil {
			return nil, nil, err
		}
	}

	return movieInfos, seasonInfos, nil
}

// readMainListFiles 不加锁读取主列表缓存文件，调用方需自行持有 cacheLocker
func (d *Downloader) readMainListFiles() ([]backend2.MovieInfoV2, []backend2.SeasonInfoV2, error) {

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return nil, nil, err
	}

	movieInfos := make([]backend2.MovieInfoV2, 0)
	seasonInfos := make([]backend2.SeasonInfoV2, 0)

	movieInfosFileName := filepath.Join(cacheCenterFolder, "movie_main_list.json")
	seasonInfosFileName := filepath.Join(cacheCenterFolder, "season_main_list.json")

	if pkg.IsFile(movieInfosFileName) == true {
		if err = strcut_json.ToStruct(movieInfosFileName, &movieInfos); err != nil {
			return nil, nil, err
		}
	}
	if pkg.IsFile(seasonInfosFileName) == true {
		if err = strcut_json.ToStruct(seasonInfosFileName, &seasonInfos); err != nil {
			return nil, nil, err
		}
	}

	return movieInfos, seasonInfos, nil
}

// AppendMovieToMainList 增量追加一部电影到主列表缓存，已存在则跳过；返回是否真的追加了
func (d *Downloader) AppendMovieToMainList(info backend2.MovieInfoV2) (bool, error) {

	d.cacheLocker.Lock()
	defer d.cacheLocker.Unlock()

	movieInfos, _, err := d.readMainListFiles()
	if err != nil {
		return false, err
	}
	for _, one := range movieInfos {
		if one.VideoFPath == info.VideoFPath {
			return false, nil
		}
	}
	movieInfos = append(movieInfos, info)

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return false, err
	}
	if err = strcut_json.ToFile(filepath.Join(cacheCenterFolder, "movie_main_list.json"), movieInfos); err != nil {
		return false, err
	}

	return true, nil
}

// AppendSeriesToMainList 增量追加一部剧集根目录到主列表缓存，已存在则跳过；返回是否真的追加了
func (d *Downloader) AppendSeriesToMainList(info backend2.SeasonInfoV2) (bool, error) {

	d.cacheLocker.Lock()
	defer d.cacheLocker.Unlock()

	_, seasonInfos, err := d.readMainListFiles()
	if err != nil {
		return false, err
	}
	for _, one := range seasonInfos {
		if one.RootDirPath == info.RootDirPath {
			return false, nil
		}
	}
	seasonInfos = append(seasonInfos, info)

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return false, err
	}
	if err = strcut_json.ToFile(filepath.Join(cacheCenterFolder, "season_main_list.json"), seasonInfos); err != nil {
		return false, err
	}

	return true, nil
}

type MovieInfo struct {
	Name                     string   `json:"name"`
	DirRootUrl               string   `json:"dir_root_url"`
	VideoFPath               string   `json:"video_f_path"`
	VideoUrl                 string   `json:"video_url"`
	MediaServerInsideVideoID string   `json:"media_server_inside_video_id"`
	SubFPathList             []string `json:"sub_f_path_list"`
}

type SeasonInfo struct {
	Name            string                  `json:"name"`
	RootDirPath     string                  `json:"root_dir_path"`
	DirRootUrl      string                  `json:"dir_root_url"`
	OneVideoInfoMap map[string]OneVideoInfo `json:"one_video_info"` // Key VideoFPath
}

type OneVideoInfo struct {
	Name                     string   `json:"name"`
	VideoFPath               string   `json:"video_f_path"`
	VideoUrl                 string   `json:"video_url"`
	Season                   int      `json:"season"`
	Episode                  int      `json:"episode"`
	SubFPathList             []string `json:"sub_f_path_list"`
	MediaServerInsideVideoID string   `json:"media_server_inside_video_id"`
}
