//go:build !linux && !darwin

package library_watch

// 其它平台不区分挂载类型，按本地目录处理
func isNetworkMount(path string) bool {
	return false
}
