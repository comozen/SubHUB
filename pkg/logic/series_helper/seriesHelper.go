package series_helper

import (
	"path/filepath"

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

	seriesDirList := make([]string, 0, len(tvNFOs))
	for _, tvNfo := range tvNFOs {
		seriesDirList = append(seriesDirList, filepath.Dir(tvNfo))
	}

	return seriesDirList, err
}
