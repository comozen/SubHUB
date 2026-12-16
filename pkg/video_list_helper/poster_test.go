package video_list_helper

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestVideoListHelper_GetMoviePoster(t *testing.T) {

	movieFPath := "X:\\movie\\The King's Man (2021)\\The King's Man (2021) WEBDL-1080p.mkv"
	v := NewVideoListHelperWithCacheFolder(logrus.New(), t.TempDir())
	posterFPath, modUnix := v.GetMoviePoster(movieFPath)
	println("Poster:", posterFPath, modUnix)
}

func TestVideoListHelper_GetSeriesPoster(t *testing.T) {

	seriesDir := "X:\\连续剧\\良医 (2017)"
	v := NewVideoListHelperWithCacheFolder(logrus.New(), t.TempDir())
	posterFPath, modUnix := v.GetSeriesPoster(seriesDir)
	println("Poster:", posterFPath, modUnix)
}
