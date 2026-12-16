package series_helper

import (
	"io/fs"
	"path/filepath"
	"sort"

	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/search"

	"github.com/emirpasic/gods/maps/treemap"
	"github.com/sirupsen/logrus"
)

// GetSeriesListFromDirs 获取这个目录下的所有文件夹名称，默认为一个连续剧的目录的List
func GetSeriesListFromDirs(logger *logrus.Logger, dirs []string) (*treemap.Map, error) {

	defer func() {
		logger.Infoln("GetSeriesListFromDirs End")
		logger.Infoln("------------------------------------------")
	}()

	logger.Infoln("------------------------------------------")
	logger.Infoln("GetSeriesListFromDirs Start...")

	var fileFullPathMap = treemap.NewWithStringComparator()
	for _, dir := range dirs {

		seriesList, err := GetSeriesList(logger, dir)
		if err != nil {
			return nil, err
		}

		value, found := fileFullPathMap.Get(dir)
		if found == false {
			fileFullPathMap.Put(dir, seriesList)
		} else {
			value = append(value.([]string), seriesList...)
			fileFullPathMap.Put(dir, value)
		}
	}

	return fileFullPathMap, nil
}

// GetSeriesList 获取这个目录下的所有文件夹名称，默认为一个连续剧的目录的List
func GetSeriesList(log *logrus.Logger, dir string) ([]string, error) {

	// 需要把所有 tvshow.nfo 搜索出来，那么这些文件对应的目录就是目标连续剧的目录
	tvNFOs, err := search.TVNfo(log, dir)
	if err != nil {
		return nil, err
	}

	// 与电影列表同口径：最近更新的剧集排前面（按目录内最新一集视频的修改时间倒序）
	modTimes := make(map[string]int64, len(tvNFOs))
	seriesDirList := make([]string, 0, len(tvNFOs))
	for _, tvNfo := range tvNFOs {
		oneSeriesDir := filepath.Dir(tvNfo)
		seriesDirList = append(seriesDirList, oneSeriesDir)
		modTimes[oneSeriesDir] = latestVideoModTime(oneSeriesDir)
	}
	sort.SliceStable(seriesDirList, func(i, j int) bool {
		return modTimes[seriesDirList[i]] > modTimes[seriesDirList[j]]
	})

	return seriesDirList, err
}

// latestVideoModTime 返回目录内最新一集视频文件的修改时间，没有视频文件时为 0
func latestVideoModTime(rootDir string) int64 {

	var latest int64
	_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || pkg.IsWantedVideoExtDef(d.Name()) == false {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}
		if ts := info.ModTime().UnixNano(); ts > latest {
			latest = ts
		}
		return nil
	})
	return latest
}
