//go:build linux

package library_watch

import (
	"os"
	"path/filepath"
	"strings"
)

// inotify 在网络文件系统上没有可靠事件，这类挂载要降级为手动更新
var networkFSTypes = map[string]bool{
	"cifs":        true,
	"smb3":        true,
	"smbfs":       true,
	"nfs":         true,
	"nfs4":        true,
	"afs":         true,
	"9p":          true,
	"ceph":        true,
	"glusterfs":   true,
	"davfs":       true,
	"davfs2":      true,
	"fuse.sshfs":  true,
	"fuse.rclone": true,
}

// isNetworkMount 取路径所在的最长匹配挂载点，判断其文件系统类型
func isNetworkMount(path string) bool {

	content, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		return false
	}

	clean := filepath.Clean(path)
	bestMountPoint, bestFSType := "", ""
	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		mountPoint := unescapeMountPath(fields[1])
		if isUnderPath(clean, mountPoint) == false {
			continue
		}
		if len(mountPoint) > len(bestMountPoint) {
			bestMountPoint, bestFSType = mountPoint, fields[2]
		}
	}
	if bestMountPoint == "" {
		return false
	}
	return networkFSTypes[bestFSType]
}

func isUnderPath(path string, mountPoint string) bool {

	if mountPoint == "/" {
		return strings.HasPrefix(path, "/")
	}
	return path == mountPoint || strings.HasPrefix(path, mountPoint+"/")
}

// /proc/mounts 里空格、制表符等以八进制转义
func unescapeMountPath(s string) string {

	return strings.NewReplacer(
		`\040`, " ",
		`\011`, "\t",
		`\012`, "\n",
		`\134`, `\`,
	).Replace(s)
}
