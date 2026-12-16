package downloader

import (
	"testing"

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

	t.Run("added entries append and removed entries drop", func(t *testing.T) {
		newMovies := []backend2.MovieInfoV2{
			{Name: "A", VideoFPath: "/movies/A/A.mkv"},
			{Name: "C", VideoFPath: "/movies/C/C.mkv"},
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
		if len(diff.Movies) != 2 || diff.Movies[1].VideoFPath != "/movies/C/C.mkv" {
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
