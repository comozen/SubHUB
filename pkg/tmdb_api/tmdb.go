package tmdb_api

import (
	"fmt"
	"strconv"

	"github.com/comozen/SubHUB/pkg/settings"

	"github.com/comozen/SubHUB/pkg"

	tmdb "github.com/cyruzin/golang-tmdb"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

type TmdbApi struct {
	l                   *logrus.Logger
	apiKey              string
	tmdbClient          *tmdb.Client
	httpClient          *resty.Client
	useAlternateBaseURL bool
}

func NewTmdbHelper(l *logrus.Logger, apiKey string, useAlternateBaseURL bool) (*TmdbApi, error) {

	tmdbClient, err := tmdb.Init(apiKey)
	if err != nil {
		err = fmt.Errorf("error initializing tmdb client: %s", err)
		return nil, err
	}
	if useAlternateBaseURL == true {
		tmdbClient.SetAlternateBaseURL()
	}
	t := TmdbApi{
		l:                   l,
		apiKey:              apiKey,
		tmdbClient:          tmdbClient,
		useAlternateBaseURL: useAlternateBaseURL,
	}
	t.setClientConfig()
	return &t, nil
}

func (t *TmdbApi) Alive() bool {

	options := make(map[string]string)
	options["language"] = "en-US"
	searchMulti, err := t.tmdbClient.GetSearchMulti("Dexter", options)
	if err != nil {
		t.l.Errorln("GetSearchMulti", err)
		return false
	}
	t.l.Infoln("Tmdb Api is Alive", searchMulti.TotalResults)
	return true
}

// GetInfo 获取视频的信息 idType: imdb_id or tmdb_id
func (t *TmdbApi) GetInfo(iD string, idType string, isMovieOrSeries, isQueryEnOrCNInfo bool) (outFindByID *tmdb.FindByID, err error) {

	// 查询的参数
	options := make(map[string]string)
	if isQueryEnOrCNInfo == true {
		options["language"] = "en-US"
	} else {
		options["language"] = "zh-CN"
	}
	if idType == ImdbID {

		options["external_source"] = "imdb_id"
		outFindByID, err = t.tmdbClient.GetFindByID(iD, options)
		if err != nil {
			return nil, fmt.Errorf("error getting tmdb info by id = %s: %s", iD, err)
		}
	} else if idType == TmdbID {

		intVar, err := strconv.Atoi(iD)
		if err != nil {
			return nil, fmt.Errorf("error converting tmdb id = %s to int: %s", iD, err)
		}

		if isMovieOrSeries == true {
			movieDetails, err := t.tmdbClient.GetMovieDetails(intVar, options)
			if err != nil {
				return nil, fmt.Errorf("error getting tmdb movie details by id = %s: %s", iD, err)
			}
			outFindByID = &tmdb.FindByID{
				MovieResults: []struct {
					Adult            bool    `json:"adult"`
					BackdropPath     string  `json:"backdrop_path"`
					GenreIDs         []int64 `json:"genre_ids"`
					ID               int64   `json:"id"`
					OriginalLanguage string  `json:"original_language"`
					OriginalTitle    string  `json:"original_title"`
					Overview         string  `json:"overview"`
					PosterPath       string  `json:"poster_path"`
					ReleaseDate      string  `json:"release_date"`
					Title            string  `json:"title"`
					Video            bool    `json:"video"`
					VoteAverage      float32 `json:"vote_average"`
					VoteCount        int64   `json:"vote_count"`
					Popularity       float32 `json:"popularity"`
				}{
					{
						Adult:            movieDetails.Adult,
						BackdropPath:     movieDetails.BackdropPath,
						ID:               movieDetails.ID,
						OriginalLanguage: movieDetails.OriginalLanguage,
						OriginalTitle:    movieDetails.OriginalTitle,
						Overview:         movieDetails.Overview,
						PosterPath:       movieDetails.PosterPath,
						ReleaseDate:      movieDetails.ReleaseDate,
						Title:            movieDetails.Title,
						Video:            movieDetails.Video,
						VoteAverage:      movieDetails.VoteAverage,
						VoteCount:        movieDetails.VoteCount,
						Popularity:       movieDetails.Popularity,
					},
				},
			}
		} else {
			tvDetails, err := t.tmdbClient.GetTVDetails(intVar, options)
			if err != nil {
				return nil, fmt.Errorf("error getting tmdb tv details by id = %s: %s", iD, err)
			}
			outFindByID = &tmdb.FindByID{
				TvResults: []struct {
					OriginalName     string   `json:"original_name"`
					ID               int64    `json:"id"`
					Name             string   `json:"name"`
					VoteCount        int64    `json:"vote_count"`
					VoteAverage      float32  `json:"vote_average"`
					FirstAirDate     string   `json:"first_air_date"`
					PosterPath       string   `json:"poster_path"`
					GenreIDs         []int64  `json:"genre_ids"`
					OriginalLanguage string   `json:"original_language"`
					BackdropPath     string   `json:"backdrop_path"`
					Overview         string   `json:"overview"`
					OriginCountry    []string `json:"origin_country"`
					Popularity       float32  `json:"popularity"`
				}{
					{
						OriginalName:     tvDetails.OriginalName,
						ID:               tvDetails.ID,
						Name:             tvDetails.Name,
						VoteCount:        tvDetails.VoteCount,
						VoteAverage:      tvDetails.VoteAverage,
						FirstAirDate:     tvDetails.FirstAirDate,
						PosterPath:       tvDetails.PosterPath,
						OriginalLanguage: tvDetails.OriginalLanguage,
						BackdropPath:     tvDetails.BackdropPath,
						Overview:         tvDetails.Overview,
						OriginCountry:    tvDetails.OriginCountry,
						Popularity:       tvDetails.Popularity,
					},
				},
			}
		}

	}

	return outFindByID, nil
}

// ConvertId 目前仅仅支持 TMDB ID 转 IMDB ID
func (t *TmdbApi) ConvertId(iD string, idType string, isMovieOrSeries bool) (convertIdResult *ConvertIdResult, err error) {

	if idType == ImdbID {
		return nil, fmt.Errorf("imdb id type is not supported")
	} else if idType == TmdbID {
		var intVar int
		intVar, err = strconv.Atoi(iD)
		if err != nil {
			return nil, fmt.Errorf("error converting tmdb id = %s to int: %s", iD, err)
		}
		options := make(map[string]string)
		if isMovieOrSeries == true {
			movieExternalIDs, err := t.tmdbClient.GetMovieExternalIDs(intVar, options)
			if err != nil {
				return nil, err
			}
			convertIdResult = &ConvertIdResult{
				ImdbID: movieExternalIDs.IMDbID,
				TmdbID: iD,
			}

			return convertIdResult, nil
		} else {
			tvExternalIDs, err := t.tmdbClient.GetTVExternalIDs(intVar, options)
			if err != nil {
				return nil, err
			}

			convertIdResult = &ConvertIdResult{
				ImdbID: tvExternalIDs.IMDbID,
				TmdbID: iD,
				TvdbID: fmt.Sprintf("%d", tvExternalIDs.TVDBID),
			}

			return convertIdResult, nil
		}
	} else {
		return nil, fmt.Errorf("id type is not supported: " + idType)
	}
}

func (t *TmdbApi) setClientConfig() {
	// 获取 http client 实例
	restyClient, err := pkg.NewHttpClient()
	if err != nil {
		t.l.Errorln("setClientConfig.NewHttpClient", err)
		return
	}
	t.httpClient = restyClient
	t.tmdbClient.SetClientConfig(*restyClient.GetClient())
	t.tmdbClient.SetClientAutoRetry()
}

const (
	tmdbDefaultBaseURL   = "https://api.themoviedb.org/3"
	tmdbAlternateBaseURL = "https://api.tmdb.org/3"
)

// GetOriginInfo 只取 origin_country 与 original_language。
// golang-tmdb v1.5.0 的 MovieDetails 没有解析 origin_country，这里自己发一次详情请求。
func (t *TmdbApi) GetOriginInfo(id string, isMovieOrSeries bool) ([]string, string, error) {

	intID, err := strconv.Atoi(id)
	if err != nil {
		return nil, "", fmt.Errorf("error converting tmdb id = %s to int: %s", id, err)
	}
	if t.httpClient == nil {
		return nil, "", fmt.Errorf("tmdb http client is not initialized")
	}

	base := tmdbDefaultBaseURL
	if t.useAlternateBaseURL {
		base = tmdbAlternateBaseURL
	}
	kind := "tv"
	if isMovieOrSeries {
		kind = "movie"
	}
	reqURL := fmt.Sprintf("%s/%s/%d?api_key=%s", base, kind, intID, t.apiKey)

	var info struct {
		OriginCountry    []string `json:"origin_country"`
		OriginalLanguage string   `json:"original_language"`
	}
	res, err := t.httpClient.R().SetResult(&info).Get(reqURL)
	if err != nil {
		return nil, "", fmt.Errorf("error getting tmdb origin info by id = %s: %s", id, err)
	}
	if res.IsError() {
		return nil, "", fmt.Errorf("error getting tmdb origin info by id = %s: status %d", id, res.StatusCode())
	}

	return info.OriginCountry, info.OriginalLanguage, nil
}

// FindTmdbIDByImdbID 通过 IMDb ID 反查 TMDB ID
func (t *TmdbApi) FindTmdbIDByImdbID(imdbID string, isMovieOrSeries bool) (string, error) {

	findByID, err := t.GetInfo(imdbID, ImdbID, isMovieOrSeries, true)
	if err != nil {
		return "", err
	}
	if findByID == nil {
		return "", fmt.Errorf("not found tmdb id from imdb id = %s", imdbID)
	}
	if isMovieOrSeries {
		if len(findByID.MovieResults) < 1 || findByID.MovieResults[0].ID == 0 {
			return "", fmt.Errorf("not found tmdb movie id from imdb id = %s", imdbID)
		}
		return strconv.FormatInt(findByID.MovieResults[0].ID, 10), nil
	}
	if len(findByID.TvResults) < 1 || findByID.TvResults[0].ID == 0 {
		return "", fmt.Errorf("not found tmdb tv id from imdb id = %s", imdbID)
	}
	return strconv.FormatInt(findByID.TvResults[0].ID, 10), nil
}

const (
	ImdbID = "imdb_id"
	TmdbID = "tmdb_id"
)

type ConvertIdResult struct {
	ImdbID string `json:"imdb_id"`
	TmdbID string `json:"tmdb_id"`
	TvdbID string `json:"tvdb_id"`
}

type Req struct {
	ProxySettings       settings.ProxySettings `json:"proxy_settings"  binding:"required"`
	ApiKey              string                 `json:"api_key"`
	UseAlternateBaseURL bool                   `json:"use_alternate_base_url"`
}
