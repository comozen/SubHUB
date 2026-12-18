package library_watch

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg"
	"github.com/fsnotify/fsnotify"
	"github.com/sirupsen/logrus"
)

// 下载器落盘是多次写入，一串事件攒一下再触发一次重扫（测试里会调小）
var changeDebounce = 5 * time.Second

// 递归监听整个媒体树；目录数异常多时放弃监控并退回手动更新，避免耗尽 inotify 配额
const maxWatchDirs = 20000

type Watcher struct {
	log      *logrus.Logger
	fs       *fsnotify.Watcher
	onChange func(changedPaths []string)

	mu        sync.Mutex
	timer     *time.Timer
	changed   []string
	closeOnce sync.Once
}

// CheckResult 媒体路径的可监听性检查结果
type CheckResult struct {
	Watchable []string // 能接收可靠文件系统事件的本地目录
	Skipped   []string // 不存在或网络挂载、无法监听的路径
}

// CheckPaths 逐个检查媒体根目录能否接收文件系统事件
func CheckPaths(moviePaths, seriesPaths []string) CheckResult {

	result := CheckResult{Watchable: make([]string, 0), Skipped: make([]string, 0)}
	for _, root := range mergeRoots(moviePaths, seriesPaths) {
		if pkg.IsDir(root) == false || isNetworkMount(root) {
			result.Skipped = append(result.Skipped, root)
			continue
		}
		result.Watchable = append(result.Watchable, root)
	}
	return result
}

// Start 监听媒体根目录树下的增删改，变化在 debounce 后回调 onChange，
// 并带上这一轮 debounce 内发生变化的路径，调用方据此定向失效缓存。
// 网络挂载（SMB/NFS 等）收不到可靠的文件系统事件，这类路径会被跳过；
// 全部路径都被跳过时返回 nil，调用方按"手动更新媒体库"处理即可。
func Start(log *logrus.Logger, moviePaths, seriesPaths []string, onChange func(changedPaths []string)) *Watcher {

	check := CheckPaths(moviePaths, seriesPaths)
	for _, root := range check.Skipped {
		if pkg.IsDir(root) == false {
			log.Warningln("目录监控跳过不存在的路径:", root)
			continue
		}
		log.Warningln("目录监控跳过网络挂载路径（文件系统事件不可靠）:", root)
	}
	if len(check.Watchable) == 0 {
		log.Warningln("目录监控未启用：没有可监听的本地媒体目录，媒体库变化需手动更新")
		return nil
	}

	fsW, err := fsnotify.NewWatcher()
	if err != nil {
		log.Errorln("目录监控初始化失败:", err)
		return nil
	}

	w := &Watcher{log: log, fs: fsW, onChange: onChange}
	total := 0
	for _, root := range check.Watchable {
		count, addErr := w.walkAdd(root)
		if addErr != nil {
			log.Errorln("目录监控添加目录失败:", root, addErr)
		}
		total += count
	}
	if total == 0 {
		_ = fsW.Close()
		log.Warningln("目录监控未启用：没有可监听的目录")
		return nil
	}

	log.Infoln("目录监控已启动，监听目录数:", total)
	go w.loop()
	return w
}

func mergeRoots(pathGroups ...[]string) []string {

	seen := make(map[string]bool)
	roots := make([]string, 0, 8)
	for _, paths := range pathGroups {
		for _, one := range paths {
			if one == "" || seen[one] {
				continue
			}
			seen[one] = true
			roots = append(roots, one)
		}
	}
	return roots
}

func (w *Watcher) loop() {

	for {
		select {
		case ev, ok := <-w.fs.Events:
			if ok == false {
				return
			}
			w.handle(ev)
		case err, ok := <-w.fs.Errors:
			if ok == false {
				return
			}
			w.log.Warningln("目录监控事件错误:", err)
		}
	}
}

func (w *Watcher) handle(ev fsnotify.Event) {

	// Write/Chmod 不改变目录结构，忽略以免被大文件写入的事件淹没
	if ev.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
		return
	}
	// 新目录（新电影/新剧集/新季）要立刻纳入监听
	if ev.Op&fsnotify.Create != 0 {
		if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
			if _, addErr := w.walkAdd(ev.Name); addErr != nil {
				w.log.Warningln("目录监控补加目录失败:", ev.Name, addErr)
			}
		}
	}

	w.mu.Lock()
	w.changed = append(w.changed, ev.Name)
	w.mu.Unlock()

	w.schedule()
}

func (w *Watcher) schedule() {

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.timer != nil {
		w.timer.Stop()
	}
	w.timer = time.AfterFunc(changeDebounce, w.fire)
}

func (w *Watcher) fire() {

	w.mu.Lock()
	w.timer = nil
	changed := w.changed
	w.changed = nil
	w.mu.Unlock()

	w.onChange(changed)
}

// walkAdd 递归把 root 下所有已存在的目录加入监听；单个目录失败只记录不中断
func (w *Watcher) walkAdd(root string) (int, error) {

	count := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() == false {
			return nil
		}
		if count >= maxWatchDirs {
			w.log.Warningln("目录监控达到监听上限，之后的目录不再纳入:", maxWatchDirs)
			return filepath.SkipAll
		}
		if addErr := w.fs.Add(path); addErr != nil {
			w.log.Warningln("目录监控 watch 失败:", path, addErr)
			return nil
		}
		count++
		return nil
	})
	return count, err
}

func (w *Watcher) Close() {

	w.closeOnce.Do(func() {
		w.mu.Lock()
		if w.timer != nil {
			w.timer.Stop()
			w.timer = nil
		}
		w.mu.Unlock()
		_ = w.fs.Close()
	})
}
