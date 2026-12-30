package v1

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	backend2 "github.com/comozen/SubHUB/pkg/types/backend"
	"github.com/comozen/SubHUB/pkg/video_list_helper"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func TestMoviePosterReturnsEmptyPayloadWhenPathMapMisses(t *testing.T) {
	gin.SetMode(gin.TestMode)

	movieDir := filepath.Join(t.TempDir(), "电影")
	if err := os.MkdirAll(movieDir, 0o755); err != nil {
		t.Fatal(err)
	}
	videoPath := filepath.Join(movieDir, "示例电影.mkv")
	if err := os.WriteFile(videoPath, []byte(strings.Repeat("v", 2048)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(movieDir, "poster.jpg"), []byte(strings.Repeat("p", 2048)), 0o644); err != nil {
		t.Fatal(err)
	}

	cb := &ControllerBase{
		log:             logrus.New(),
		pathUrlMap:      map[string]string{filepath.Join(t.TempDir(), "坏路径"): "/movie_dir_0"},
		videoListHelper: video_list_helper.NewVideoListHelperWithCacheFolder(logrus.New(), t.TempDir()),
	}

	body, err := json.Marshal(backend2.MovieInfoV2{
		Name:             "示例电影",
		MainRootDirFPath: movieDir,
		VideoFPath:       videoPath,
	})
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/video/list/movie_poster", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	cb.MoviePoster(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var posterInfo backend2.PosterInfo
	if err := json.Unmarshal(recorder.Body.Bytes(), &posterInfo); err != nil {
		t.Fatal(err)
	}
	if posterInfo.Url != "" {
		t.Fatalf("expected empty poster url, got %q", posterInfo.Url)
	}
}

func TestPosterThumbRejectsPathsOutsideMediaRoots(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cb := &ControllerBase{
		log:             logrus.New(),
		pathUrlMap:      map[string]string{t.TempDir(): "/movie_dir_0"},
		videoListHelper: video_list_helper.NewVideoListHelperWithCacheFolder(logrus.New(), t.TempDir()),
	}

	// 目录穿越、媒体根之外的分享前缀、非图片扩展名一律 404
	for _, relPath := range []string{
		"/movie_dir_0/../secret.jpg",
		"/movie_dir_0/../../secret.jpg",
		"/series_dir_9/poster.jpg",
		"/movie_dir_0/movie.mkv",
	} {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/poster_thumb"+relPath, nil)
		ctx.Params = gin.Params{{Key: "filepath", Value: relPath}}

		cb.PosterThumb(ctx)

		if recorder.Code != http.StatusNotFound {
			t.Fatalf("%s: status code = %d, body = %s", relPath, recorder.Code, recorder.Body.String())
		}
	}
}

func TestPosterThumbShrinksPosterAndCachesResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	rootDir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 1200, 1800))
	for y := 0; y < 1800; y++ {
		for x := 0; x < 1200; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}
	var posterBuf bytes.Buffer
	if err := jpeg.Encode(&posterBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootDir, "poster.jpg"), posterBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	cb := &ControllerBase{
		log:             logrus.New(),
		pathUrlMap:      map[string]string{rootDir: "/movie_dir_0"},
		videoListHelper: video_list_helper.NewVideoListHelperWithCacheFolder(logrus.New(), t.TempDir()),
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/poster_thumb/movie_dir_0/poster.jpg", nil)
	ctx.Params = gin.Params{{Key: "filepath", Value: "/movie_dir_0/poster.jpg"}}

	cb.PosterThumb(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("unexpected Cache-Control: %q", got)
	}

	cfg, err := jpeg.DecodeConfig(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 480 {
		t.Fatalf("thumbnail width = %d, want 480", cfg.Width)
	}
}

func TestOneMovieSubsReturnsFileListWhenPathMapMisses(t *testing.T) {
	gin.SetMode(gin.TestMode)

	movieDir := filepath.Join(t.TempDir(), "电影")
	if err := os.MkdirAll(movieDir, 0o755); err != nil {
		t.Fatal(err)
	}
	videoPath := filepath.Join(movieDir, "示例电影.mkv")
	subPath := filepath.Join(movieDir, "示例电影.srt")
	if err := os.WriteFile(videoPath, []byte(strings.Repeat("v", 2048)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(subPath, []byte(strings.Repeat("字幕测试内容\n", 128)), 0o644); err != nil {
		t.Fatal(err)
	}

	cb := &ControllerBase{
		log:             logrus.New(),
		pathUrlMap:      map[string]string{filepath.Join(t.TempDir(), "坏路径"): "/movie_dir_0"},
		videoListHelper: video_list_helper.NewVideoListHelperWithCacheFolder(logrus.New(), t.TempDir()),
	}

	body, err := json.Marshal(backend2.MovieInfoV2{
		Name:             "示例电影",
		MainRootDirFPath: movieDir,
		VideoFPath:       videoPath,
	})
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/video/list/one_movie_subs", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	cb.OneMovieSubs(ctx)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var movieSubsInfo backend2.MovieSubsInfo
	if err := json.Unmarshal(recorder.Body.Bytes(), &movieSubsInfo); err != nil {
		t.Fatal(err)
	}
	if len(movieSubsInfo.SubFPathList) != 1 || movieSubsInfo.SubFPathList[0] != subPath {
		t.Fatalf("unexpected subtitle file list: %#v", movieSubsInfo.SubFPathList)
	}
	if len(movieSubsInfo.SubUrlList) != 0 {
		t.Fatalf("expected empty subtitle url list, got %#v", movieSubsInfo.SubUrlList)
	}
}

func TestFillEmbeddedSubDisplayParsesTitleForOldCacheEntry(t *testing.T) {
	// 旧缓存条目只有原始 language/title，读取时要现算语言展示字段和标题拆分
	subs := []backend2.EmbeddedSubInfo{
		{Index: 2, Codec: "hdmv_pgs_subtitle", Language: "chi", Title: "简英双语"},
		{Index: 3, Codec: "ass", Language: "zhs", Title: "简体中字 (SDH)"},
	}

	out := fillEmbeddedSubDisplay(subs)
	if len(out) != 2 {
		t.Fatalf("len(out) = %d, want 2", len(out))
	}
	if out[0].LanguageName != "中文" || out[0].DisplayName != "中英双语" || len(out[0].TitleVariants) != 0 {
		t.Fatalf("unexpected first sub: %+v", out[0])
	}
	if out[1].LanguageName != "中文" || out[1].DisplayName != "简体中文" ||
		reflect.DeepEqual(out[1].TitleVariants, []string{"SDH"}) == false {
		t.Fatalf("unexpected second sub: %+v", out[1])
	}
	if subs[0].DisplayName != "" || len(subs[0].TitleVariants) != 0 {
		t.Fatal("input should not be mutated")
	}
}
