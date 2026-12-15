// Package taskqueue 任务调度队列，提供两种语义：
//   - 全局串行：校时与翻译共用一条队列，同一时刻只跑一个任务，先进先出
//   - 按 key 并行：弹幕下载按站点分区，同站排队、跨站并行
package taskqueue

import (
	"sync"

	"github.com/sirupsen/logrus"
)

const (
	globalBuffer = 64  // 全局串行队列缓冲
	keyedBuffer  = 256 // 按 key 分区队列缓冲
)

// SerialQueue 按 key 串行的任务队列：同一 key 的任务排队依次执行，
// 不同 key 之间互不阻塞（各自独立 worker）
type SerialQueue struct {
	mu     sync.Mutex
	queues map[string]chan func()
	buffer int
}

var global = NewGlobalSerial()

// Submit 把任务放入全局串行队列（校时与翻译共用）
func Submit(job func()) {
	global.Submit("", job)
}

// NewGlobalSerial 只有一条队列的串行队列：所有任务先进先出，同一时刻只跑一个
func NewGlobalSerial() *SerialQueue {
	return newSerialQueue(globalBuffer)
}

// NewKeyed 按 key 分区的并行队列：同 key 串行、跨 key 并行
func NewKeyed() *SerialQueue {
	return newSerialQueue(keyedBuffer)
}

func newSerialQueue(buffer int) *SerialQueue {
	return &SerialQueue{queues: make(map[string]chan func()), buffer: buffer}
}

// Submit 把 job 投入 key 对应的队列；该 key 的 worker 不存在时懒启动，队列满时调用方阻塞等待
func (q *SerialQueue) Submit(key string, job func()) {
	q.mu.Lock()
	ch, ok := q.queues[key]
	if ok == false {
		ch = make(chan func(), q.buffer)
		q.queues[key] = ch
		go q.worker(ch)
	}
	q.mu.Unlock()
	ch <- job
}

func (q *SerialQueue) worker(ch chan func()) {
	for job := range ch {
		runJob(job)
	}
}

// runJob 单个任务 panic 不能带走整个队列
func runJob(job func()) {
	defer func() {
		if r := recover(); r != nil {
			logrus.StandardLogger().Errorln("taskqueue job panic:", r)
		}
	}()
	job()
}
