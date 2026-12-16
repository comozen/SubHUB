package middle

import (
	"compress/gzip"
	"io"
	"path"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// 文本类资源压缩收益大；woff/woff2/png/ico 本身已经压缩过，再压只会白烧 CPU
var gzipCompressibleExt = map[string]bool{
	".js":   true,
	".css":  true,
	".svg":  true,
	".json": true,
	".map":  true,
	".html": true,
}

// 产物文件名带内容哈希的目录，内容变了文件名就变，可以永久强缓存
var immutableDirs = map[string]bool{
	"/js":    true,
	"/css":   true,
	"/fonts": true,
}

const (
	immutableCacheControl = "public, max-age=31536000, immutable"
	plainCacheControl     = "public, max-age=86400"
)

// StaticAssetCache 给前端静态资源加缓存头：
// 带哈希的 js/css/fonts 永久强缓存，图标和图片没有哈希，只缓存一天
func StaticAssetCache() gin.HandlerFunc {
	return func(context *gin.Context) {
		if immutableDirs[path.Dir(context.Request.URL.Path)] {
			context.Header("Cache-Control", immutableCacheControl)
		} else {
			context.Header("Cache-Control", plainCacheControl)
		}
		context.Next()
	}
}

// StaticAssetGzip 对可压缩的静态资源做 gzip。
// 只挂在 SPA 资源路由上：媒体文件（视频/字幕/海报）在另一组路由里，需要保留 Range 分段读取
func StaticAssetGzip() gin.HandlerFunc {
	writerPool := &sync.Pool{
		New: func() interface{} {
			return gzip.NewWriter(io.Discard)
		},
	}

	return func(context *gin.Context) {
		if context.Request.Header.Get("Range") != "" ||
			gzipCompressibleExt[strings.ToLower(path.Ext(context.Request.URL.Path))] == false ||
			acceptsGzip(context.Request.Header.Get("Accept-Encoding")) == false {
			context.Next()
			return
		}

		writer := writerPool.Get().(*gzip.Writer)
		writer.Reset(context.Writer)
		defer func() {
			// Close 把缓冲刷进响应；Reset 到 io.Discard 后归还，避免池里的 writer 持有旧响应
			_ = writer.Close()
			writer.Reset(io.Discard)
			writerPool.Put(writer)
		}()

		context.Header("Content-Encoding", "gzip")
		context.Header("Vary", "Accept-Encoding")
		context.Writer = &gzipResponseWriter{ResponseWriter: context.Writer, writer: writer}
		context.Next()
	}
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	writer *gzip.Writer
}

// http.FileServer 会在写响应头之前补上原始文件的 Content-Length，
// 压缩后长度已经不对，必须在真正写头之前删掉
func (w *gzipResponseWriter) WriteHeader(code int) {
	w.ResponseWriter.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	w.ResponseWriter.Header().Del("Content-Length")
	return w.writer.Write(data)
}

func (w *gzipResponseWriter) WriteString(s string) (int, error) {
	w.ResponseWriter.Header().Del("Content-Length")
	return w.writer.Write([]byte(s))
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		fields := strings.SplitN(strings.TrimSpace(part), ";", 2)
		if strings.EqualFold(strings.TrimSpace(fields[0]), "gzip") == false {
			continue
		}
		// 显式 q=0 表示不接受压缩
		if len(fields) == 2 && strings.Contains(strings.ReplaceAll(fields[1], " ", ""), "q=0") {
			continue
		}
		return true
	}
	return false
}
