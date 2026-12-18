package downloader

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
)

var seasonDirNameRegexp = regexp.MustCompile(`(?i)^season\s*\d+$`)

// applyMainListSortKeys 主列表排序键：沿用缓存里已记的 sort_time，只给首次出现的目录
// （新电影、新剧集、新增的季目录）补记一次当前时间，之后目录里文件怎么变都不再刷新，
// 最后按 sort_time 倒序排列
func applyMainListSortKeys(oldMovies []backend2.MovieInfoV2, oldSeasons []backend2.SeasonInfoV2,
	movies []backend2.MovieInfoV2, seasons []backend2.SeasonInfoV2) ([]backend2.MovieInfoV2, []backend2.SeasonInfoV2) {

	oldMovieSortTimes := make(map[string]int64, len(oldMovies))
	for _, one := range oldMovies {
		oldMovieSortTimes[one.VideoFPath] = one.SortTime
	}
	for i := range movies {
		if sortTime, found := oldMovieSortTimes[movies[i].VideoFPath]; found && sortTime > 0 {
			movies[i].SortTime = sortTime
		} else {
			movies[i].SortTime = movieSortTime(movies[i].VideoFPath, movies[i].MainRootDirFPath)
		}
	}
	sort.SliceStable(movies, func(i, j int) bool {
		return movies[i].SortTime > movies[j].SortTime
	})

	oldSeries := make(map[string]backend2.SeasonInfoV2, len(oldSeasons))
	for _, one := range oldSeasons {
		oldSeries[one.RootDirPath] = one
	}
	for i := range seasons {
		seasonDirs := listSeasonDirs(seasons[i].RootDirPath)
		prev, found := oldSeries[seasons[i].RootDirPath]
		if found && prev.SortTime > 0 {
			seasons[i].SortTime = prev.SortTime
			// 只有之前没见过的季目录（新增季）才把排序键往上推
			for _, name := range seasonDirs {
				if containsDirName(prev.SeasonDirs, name) {
					continue
				}
				if ts := pathModTime(seasons[i].RootDirPath, name); ts > seasons[i].SortTime {
					seasons[i].SortTime = ts
				}
			}
		} else {
			// 首次见到这部剧：取已有季目录里最新的时间，没有季目录就用剧集根目录
			seasons[i].SortTime = latestSeasonModTime(seasons[i].RootDirPath, seasonDirs)
			if seasons[i].SortTime == 0 {
				seasons[i].SortTime = statModTimeNano(seasons[i].RootDirPath)
			}
		}
		seasons[i].SeasonDirs = seasonDirs
	}
	sort.SliceStable(seasons, func(i, j int) bool {
		return seasons[i].SortTime > seasons[j].SortTime
	})

	return movies, seasons
}

// movieSortTime 电影目录的修改时间；视频直接放在媒体根下时取视频文件自身
func movieSortTime(videoFPath, mainRootDirFPath string) int64 {

	dirPath := filepath.Dir(videoFPath)
	if filepath.Clean(dirPath) == filepath.Clean(mainRootDirFPath) {
		return statModTimeNano(videoFPath)
	}
	return statModTimeNano(dirPath)
}

// listSeasonDirs 剧集根目录下的 Season x 季目录名，按名字排序保证结果稳定
func listSeasonDirs(rootDirPath string) []string {

	entries, err := os.ReadDir(rootDirPath)
	if err != nil {
		return nil
	}
	dirNames := make([]string, 0, len(entries))
	for _, one := range entries {
		if one.IsDir() == false {
			continue
		}
		if seasonDirNameRegexp.MatchString(one.Name()) {
			dirNames = append(dirNames, one.Name())
		}
	}
	sort.Strings(dirNames)
	if len(dirNames) == 0 {
		// 空列表写成 nil，落盘再读回保持一致，DeepEqual 比较不会每次都判成有变化
		return nil
	}
	return dirNames
}

// latestSeasonModTime 季目录里最新的修改时间，没有季目录时为 0
func latestSeasonModTime(rootDirPath string, seasonDirs []string) int64 {

	var latest int64
	for _, name := range seasonDirs {
		if ts := pathModTime(rootDirPath, name); ts > latest {
			latest = ts
		}
	}
	return latest
}

// pathModTime 子目录的修改时间
func pathModTime(rootDirPath, dirName string) int64 {

	return statModTimeNano(filepath.Join(rootDirPath, dirName))
}

func statModTimeNano(fPath string) int64 {

	info, err := os.Stat(fPath)
	if err != nil {
		return 0
	}
	return info.ModTime().UnixNano()
}

func containsDirName(all []string, name string) bool {

	for _, one := range all {
		if one == name {
			return true
		}
	}
	return false
}
