package downloader

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
)

func TestBuildMainListDiff(t *testing.T) {

	oldMovies := []backend2.MovieInfoV2{
		{Name: "A", VideoFPath: "/movies/A/A.mkv"},
		{Name: "B", VideoFPath: "/movies/B/B.mkv"},
	}
	oldSeasons := []backend2.SeasonInfoV2{
		{Name: "S1", RootDirPath: "/tv/S1"},
		{Name: "S2", RootDirPath: "/tv/S2"},
	}

	t.Run("no changes keeps order", func(t *testing.T) {
		diff := BuildMainListDiff(oldMovies, oldSeasons, oldMovies, oldSeasons)
		if diff.Changed() {
			t.Fatalf("unexpected change: %+v", diff)
		}
		if len(diff.Movies) != 2 || diff.Movies[0].VideoFPath != "/movies/A/A.mkv" {
			t.Fatalf("movie order changed: %+v", diff.Movies)
		}
	})

	t.Run("added and removed entries detected, list keeps scan order", func(t *testing.T) {
		newMovies := []backend2.MovieInfoV2{
			{Name: "C", VideoFPath: "/movies/C/C.mkv"},
			{Name: "A", VideoFPath: "/movies/A/A.mkv"},
		}
		newSeasons := []backend2.SeasonInfoV2{
			{Name: "S2", RootDirPath: "/tv/S2"},
		}

		diff := BuildMainListDiff(oldMovies, oldSeasons, newMovies, newSeasons)
		if diff.Changed() == false {
			t.Fatal("expected change")
		}
		if len(diff.RemovedMovies) != 1 || diff.RemovedMovies[0] != "/movies/B/B.mkv" {
			t.Fatalf("removed movies = %+v", diff.RemovedMovies)
		}
		if len(diff.AddedMovies) != 1 || diff.AddedMovies[0] != "/movies/C/C.mkv" {
			t.Fatalf("added movies = %+v", diff.AddedMovies)
		}
		if len(diff.Movies) != 2 || diff.Movies[0].VideoFPath != "/movies/C/C.mkv" {
			t.Fatalf("movies = %+v", diff.Movies)
		}
		if len(diff.RemovedSeries) != 1 || diff.RemovedSeries[0] != "/tv/S1" {
			t.Fatalf("removed series = %+v", diff.RemovedSeries)
		}
		if len(diff.Seasons) != 1 || diff.Seasons[0].RootDirPath != "/tv/S2" {
			t.Fatalf("seasons = %+v", diff.Seasons)
		}
	})

	t.Run("empty scan marks everything removed", func(t *testing.T) {
		diff := BuildMainListDiff(oldMovies, oldSeasons, nil, nil)
		if len(diff.RemovedMovies) != 2 || len(diff.RemovedSeries) != 2 {
			t.Fatalf("diff = %+v", diff)
		}
		if len(diff.Movies) != 0 || len(diff.Seasons) != 0 {
			t.Fatalf("diff = %+v", diff)
		}
	})
}

// 排序键只在首次见到目录时记一次：文件怎么变都不刷新，新增季目录才把剧集往上推
func TestApplyMainListSortKeys(t *testing.T) {

	root := t.TempDir()
	movieRoot := filepath.Join(root, "Movie")
	seriesRoot := filepath.Join(root, "TV")

	makeMovie := func(name string, modTime time.Time) backend2.MovieInfoV2 {
		t.Helper()
		dirPath := filepath.Join(movieRoot, name)
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			t.Fatal(err)
		}
		videoPath := filepath.Join(dirPath, name+".mkv")
		if err := os.WriteFile(videoPath, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dirPath, modTime, modTime); err != nil {
			t.Fatal(err)
		}
		return backend2.MovieInfoV2{Name: name, MainRootDirFPath: movieRoot, VideoFPath: videoPath}
	}

	makeSeries := func(name string, seasonDirs map[string]time.Time) backend2.SeasonInfoV2 {
		t.Helper()
		dirPath := filepath.Join(seriesRoot, name)
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			t.Fatal(err)
		}
		for seasonDir, modTime := range seasonDirs {
			seasonPath := filepath.Join(dirPath, seasonDir)
			if err := os.MkdirAll(seasonPath, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(seasonPath, modTime, modTime); err != nil {
				t.Fatal(err)
			}
		}
		return backend2.SeasonInfoV2{Name: name, MainRootDirFPath: seriesRoot, RootDirPath: dirPath}
	}

	day := func(d int) time.Time {
		return time.Date(2026, 12, d, 10, 0, 0, 0, time.UTC)
	}

	t.Run("现有电影沿用缓存键，新电影按目录时间排进来", func(t *testing.T) {
		oldA := makeMovie("A", day(3))
		oldA.SortTime = day(1).UnixNano() // 缓存里记的旧键，和目录现在的 mtime 不同
		oldB := makeMovie("B", day(5))
		oldB.SortTime = day(2).UnixNano()
		scannedA := oldA
		scannedA.SortTime = 0
		scannedB := oldB
		scannedB.SortTime = 0
		fresh := makeMovie("C", day(4))

		movies, _ := applyMainListSortKeys(
			[]backend2.MovieInfoV2{oldA, oldB}, nil,
			[]backend2.MovieInfoV2{scannedB, scannedA, fresh}, nil)

		if len(movies) != 3 || movies[0].Name != "C" || movies[1].Name != "B" || movies[2].Name != "A" {
			t.Fatalf("movies = %+v", movies)
		}
		if movies[1].SortTime != oldB.SortTime || movies[2].SortTime != oldA.SortTime {
			t.Fatalf("缓存键不该被刷新: %+v", movies)
		}
	})

	t.Run("剧集里文件变化不动键，新增季目录才上移", func(t *testing.T) {
		eve := makeSeries("S1", map[string]time.Time{"Season 1": day(2)})
		oldEve := eve
		oldEve.SortTime = day(2).UnixNano()
		oldEve.SeasonDirs = []string{"Season 1"}
		// 往已记过键的季目录里加文件，目录 mtime 变新
		if err := os.WriteFile(filepath.Join(eve.RootDirPath, "Season 1", "E01.mkv"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		scannedEve := eve
		scannedEve.SortTime = 0
		scannedEve.SeasonDirs = nil

		_, seasons := applyMainListSortKeys(nil, []backend2.SeasonInfoV2{oldEve}, nil, []backend2.SeasonInfoV2{scannedEve})
		if seasons[0].SortTime != oldEve.SortTime {
			t.Fatalf("已有季目录里的文件变化不该改键: %+v", seasons[0])
		}

		// 同一部剧多出一个没见过的季目录
		newSeasonDir := filepath.Join(eve.RootDirPath, "Season 2")
		if err := os.MkdirAll(newSeasonDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(newSeasonDir, day(6), day(6)); err != nil {
			t.Fatal(err)
		}
		other := makeSeries("S2", map[string]time.Time{"Season 1": day(3)})
		otherOld := other
		otherOld.SortTime = day(3).UnixNano()
		otherOld.SeasonDirs = []string{"Season 1"}

		scannedEve = eve
		scannedEve.SortTime = 0
		scannedEve.SeasonDirs = nil
		scannedOther := other
		scannedOther.SortTime = 0
		scannedOther.SeasonDirs = nil
		_, seasons = applyMainListSortKeys(nil,
			[]backend2.SeasonInfoV2{otherOld, oldEve},
			nil, []backend2.SeasonInfoV2{scannedOther, scannedEve})

		if len(seasons) != 2 || seasons[0].Name != "S1" || seasons[1].Name != "S2" {
			t.Fatalf("seasons = %+v", seasons)
		}
		if seasons[0].SortTime != day(6).UnixNano() {
			t.Fatalf("新增季目录应该把键推到季目录时间: %+v", seasons[0])
		}
		if len(seasons[0].SeasonDirs) != 2 {
			t.Fatalf("SeasonDirs = %+v", seasons[0].SeasonDirs)
		}
	})

	t.Run("新剧集首次出现按已有季目录记键，没有季目录用根目录", func(t *testing.T) {
		withSeason := makeSeries("S3", map[string]time.Time{"Season 1": day(7)})
		withoutSeason := makeSeries("S4", map[string]time.Time{})
		if err := os.Chtimes(withoutSeason.RootDirPath, day(8), day(8)); err != nil {
			t.Fatal(err)
		}

		_, seasons := applyMainListSortKeys(nil, nil, nil,
			[]backend2.SeasonInfoV2{withSeason, withoutSeason})

		if len(seasons) != 2 || seasons[0].Name != "S4" || seasons[1].Name != "S3" {
			t.Fatalf("seasons = %+v", seasons)
		}
		if seasons[0].SortTime != day(8).UnixNano() || seasons[1].SortTime != day(7).UnixNano() {
			t.Fatalf("seasons = %+v", seasons)
		}
	})
}
