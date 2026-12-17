package dist

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed pwa/index.html
var IndexHtml []byte

//go:embed pwa/manifest.json
var ManifestJSON []byte

// 由 workbox 在构建时生成，是 install 事件的预缓存清单来源，必须及时更新
//
//go:embed pwa/service-worker.js
var ServiceWorkerJS []byte

//go:embed pwa/css
var CSS embed.FS

//go:embed pwa/fonts
var Fonts embed.FS

//go:embed pwa/icons
var Icons embed.FS

//go:embed pwa/images
var Images embed.FS

//go:embed pwa/js
var JS embed.FS

func Assets(dirName string, emFS embed.FS) http.FileSystem {
	// even uiAssets is empty, fs.Sub won't fail
	stripped, err := fs.Sub(emFS, dirName)
	if err != nil {
		panic(err)
	}
	return http.FS(stripped)
}

const (
	FolderName   = "pwa"
	FolderCSS    = "/css"
	FolderFonts  = "/fonts"
	FolderIcons  = "/icons"
	FolderImages = "/images"
	FolderJS     = "/js"
)
