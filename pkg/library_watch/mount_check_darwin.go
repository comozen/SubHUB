//go:build darwin

package library_watch

import (
	"strings"
	"syscall"
)

// macOS 上用 Statfs 的文件系统类型名判断网络挂载
var networkFSTypes = map[string]bool{
	"smbfs":   true,
	"nfs":     true,
	"afpfs":   true,
	"webdav":  true,
	"cifs":    true,
	"fuse":    true,
	"osxfuse": true,
	"macfuse": true,
}

func isNetworkMount(path string) bool {

	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return false
	}

	name := make([]byte, 0, len(st.Fstypename))
	for _, b := range st.Fstypename {
		if b == 0 {
			break
		}
		name = append(name, byte(b))
	}

	return networkFSTypes[strings.ToLower(string(name))]
}
