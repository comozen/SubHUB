package danmaku

import "sync"

// SerialQueue 按 key 串行的任务队列：同一 key（站点）的任务排队依次执行，
// 不同 key 之间互不阻塞（各自独立 worker）。用于「同站排队、跨站并行」的下载语义。
type SerialQueue struct {
	mu     sync.Mutex
	queues map[string]chan func()
}

func NewSerialQueue() *SerialQueue {
	return &SerialQueue{queues: map[string]chan func(){}}
}

// Submit 把 job 投入 key 对应的队列；该 key 的 worker 不存在时懒启动。
func (q *SerialQueue) Submit(key string, job func()) {
	q.mu.Lock()
	ch, ok := q.queues[key]
	if !ok {
		ch = make(chan func(), 256)
		q.queues[key] = ch
		go q.worker(ch)
	}
	q.mu.Unlock()
	ch <- job
}

func (q *SerialQueue) worker(ch chan func()) {
	for job := range ch {
		job()
	}
}