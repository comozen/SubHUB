package path_helper

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/comozen/SubHUB/pkg/mediaurl"
)

func FixShareFileProtocolsPath(orgPath string) string {

	orgPath = fixSMBPath(orgPath, smbPrefixBase, smbPrefixFull)
	orgPath = fixSMBPath(orgPath, afpPrefixBase, afpPrefixFull)
	orgPath = fixSMBPath(orgPath, nfsPrefixBase, nfsPrefixFull)

	return orgPath
}

func fixSMBPath(orgPath string, prefixBase, prefixFull string) string {

	if strings.HasPrefix(orgPath, prefixBase) == true {
		// 匹配最基本的前缀
		if strings.HasPrefix(orgPath, prefixFull) == true {
			// 完全符合
			return orgPath
		} else {
			// 被转义少了一个 '/'
			return strings.ReplaceAll(orgPath, prefixBase, prefixFull)
		}
	} else {
		// 无需调整，因为没得 smb 关键词
		return orgPath
	}
}

// MovieDisplayName 电影卡片的展示名：优先取视频所在目录名（通常带年份，如「泥面人 (2025)」）；
// 视频平铺在媒体库根下时没有独立目录，退回文件名
func MovieDisplayName(videoFullPath, mainRootDirPath string) string {

	videoDir := filepath.Dir(videoFullPath)
	if filepath.Clean(videoDir) == filepath.Clean(mainRootDirPath) {
		return filepath.Base(videoFullPath)
	}
	return filepath.Base(videoDir)
}

// ChangePhysicalPathToSharePath 从物理地址转换为静态文件服务器分享地址，并附带媒体签名参数
func ChangePhysicalPathToSharePath(physicalFullPath, pathUrlMapKey, sharePrefixPath string) string {

	dirName := strings.ReplaceAll(physicalFullPath, pathUrlMapKey, "")
	outPath := filepath.Join(sharePrefixPath, dirName)
	return mediaurl.SignedURL(outPath)

	/*
		// 首先需要判断这个需要替换的部分是否是包含关系
		if strings.HasPrefix(physicalFullPath, pathUrlMapKey) == true {
			dirName := strings.ReplaceAll(physicalFullPath, pathUrlMapKey, "")
			outPath := filepath.Join(sharePrefixPath, dirName)
			return outPath
		} else {
			return ""
		}
	*/
}

// ChangePhysicalPathToThumbPath 缩略图的分享地址：/poster_thumb + 分享路径，签名同样绑定路径。
// v 带上原图修改时间，原图替换后前端会拿到新地址，浏览器不会继续用旧缓存
func ChangePhysicalPathToThumbPath(physicalFullPath, pathUrlMapKey, sharePrefixPath string, modUnix int64) string {

	dirName := strings.ReplaceAll(physicalFullPath, pathUrlMapKey, "")
	outPath := "/poster_thumb" + filepath.ToSlash(filepath.Join(sharePrefixPath, dirName))
	return fmt.Sprintf("%s&v=%d", mediaurl.SignedURL(outPath), modUnix)
}

const (
	smbPrefixBase = "smb:/"
	smbPrefixFull = "smb://"

	afpPrefixBase = "afp:/"
	afpPrefixFull = "afp://"

	nfsPrefixBase = "nfs:/"
	nfsPrefixFull = "nfs://"
)
