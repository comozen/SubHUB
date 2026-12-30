package ffmpeg_helper

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/decode"
	"github.com/comozen/SubHUB/pkg/types/common"
	"github.com/tidwall/gjson"
)

// EmbeddedSubInfo 视频内封的字幕轨，文本型可导出翻译，位图型只读展示
type EmbeddedSubInfo struct {
	Index     int    `json:"index"`
	Codec     string `json:"codec"`
	Language  string `json:"language"`
	Title     string `json:"title"`
	IsDefault bool   `json:"is_default"`
	IsForced  bool   `json:"is_forced"`
	ReadOnly  bool   `json:"read_only"` // 位图字幕（PGS/VobSub）只展示，不能导出或翻译
}

// 内封字幕轨只随视频文件本身变化，用 mtime + size 判断缓存是否还有效
type embeddedSubCacheEntry struct {
	subs    []EmbeddedSubInfo
	modTime time.Time
	size    int64
}

var embeddedSubCache = struct {
	sync.RWMutex
	entries map[string]embeddedSubCacheEntry
}{entries: make(map[string]embeddedSubCacheEntry)}

// ProbeEmbeddedSubs 只读文件头，列出视频内封的字幕轨，位图字幕（PGS/VobSub）标记为只读
func ProbeEmbeddedSubs(videoFileFullPath string) ([]EmbeddedSubInfo, error) {

	// ISO 镜像和 BDMV 伪视频路径 ffprobe 识别不了，直接返回空，免得每次请求都重跑并刷警告
	if strings.EqualFold(filepath.Ext(videoFileFullPath), common.VideoExtIso) {
		return make([]EmbeddedSubInfo, 0), nil
	}
	if pkg.IsFile(videoFileFullPath) == false {
		if bok, _, _ := decode.IsFakeBDMVWorked(videoFileFullPath); bok {
			return make([]EmbeddedSubInfo, 0), nil
		}
	}

	fileInfo, err := os.Stat(videoFileFullPath)
	if err != nil {
		return nil, err
	}

	embeddedSubCache.RLock()
	entry, bok := embeddedSubCache.entries[videoFileFullPath]
	embeddedSubCache.RUnlock()
	if bok && entry.modTime.Equal(fileInfo.ModTime()) && entry.size == fileInfo.Size() {
		return entry.subs, nil
	}

	subs, err := probeEmbeddedSubs(videoFileFullPath)
	if err != nil {
		return nil, err
	}

	embeddedSubCache.Lock()
	embeddedSubCache.entries[videoFileFullPath] = embeddedSubCacheEntry{
		subs:    subs,
		modTime: fileInfo.ModTime(),
		size:    fileInfo.Size(),
	}
	embeddedSubCache.Unlock()

	return subs, nil
}

func probeEmbeddedSubs(videoFileFullPath string) ([]EmbeddedSubInfo, error) {

	const args = "-v error -select_streams s -show_entries stream=index,codec_name:stream_tags=language,title:stream_disposition=default,forced -of json"
	cmdArgs := strings.Fields(args)
	cmdArgs = append(cmdArgs, videoFileFullPath)
	ctx, cancel := context.WithTimeout(context.Background(), ffprobeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffprobe", cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("ffprobe 超时（%s）: %s", ffprobeTimeout, videoFileFullPath)
		}
		return nil, fmt.Errorf("%s %s", err.Error(), stderr.String())
	}

	out := stdout.String()
	subs := make([]EmbeddedSubInfo, 0)
	for i := 0; i < int(gjson.Get(out, "streams.#").Num); i++ {
		prefix := fmt.Sprintf("streams.%d.", i)
		codec := gjson.Get(out, prefix+"codec_name").String()
		isText := isTextSubtitleCodecName(codec)
		if isText == false && isBitmapSubtitleCodecName(codec) == false {
			continue
		}
		subs = append(subs, EmbeddedSubInfo{
			Index:     int(gjson.Get(out, prefix+"index").Num),
			Codec:     codec,
			Language:  gjson.Get(out, prefix+"tags.language").String(),
			Title:     gjson.Get(out, prefix+"tags.title").String(),
			IsDefault: gjson.Get(out, prefix+"disposition.default").Bool(),
			IsForced:  gjson.Get(out, prefix+"disposition.forced").Bool(),
			ReadOnly:  isText == false,
		})
	}

	return subs, nil
}

// ExportEmbeddedSubContent 按流索引把内封字幕导出为 SRT 文本，不落盘。
// -c copy 直接拷贝字幕包，不经过编码器，实测比走 srt 编码器快不少。
func ExportEmbeddedSubContent(videoFileFullPath string, streamIndex int) (string, error) {

	if streamIndex < 0 {
		return "", fmt.Errorf("invalid stream index %d", streamIndex)
	}

	ctx, cancel := context.WithTimeout(context.Background(), ffmpegExportTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-i", videoFileFullPath,
		"-map", fmt.Sprintf("0:%d", streamIndex), "-c", "copy", "-f", "srt", "-")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("ffmpeg 导出字幕超时（%s）: %s", ffmpegExportTimeout, videoFileFullPath)
		}
		return "", fmt.Errorf("%s %s", err.Error(), stderr.String())
	}

	return stdout.String(), nil
}

func isTextSubtitleCodecName(name string) bool {
	switch strings.ToLower(name) {
	case Subtitle_StreamCodec_subrip,
		Subtitle_StreamCodec_ass,
		Subtitle_StreamCodec_ssa,
		Subtitle_StreamCodec_srt,
		"mov_text",
		"webvtt",
		"text",
		"ttml":
		return true
	default:
		return false
	}
}

// isBitmapSubtitleCodecName 位图字幕，只能展示不能导出文本
func isBitmapSubtitleCodecName(name string) bool {
	switch strings.ToLower(name) {
	case "hdmv_pgs_subtitle",
		"dvd_subtitle",
		"dvb_subtitle",
		"xsub":
		return true
	default:
		return false
	}
}
