package automation

import (
	"context"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// Event 外部推送的影视入库事件
type Event struct {
	EventID    string
	VideoFPath string
	VideoType  int
	IsBluray   bool
}

// Step 一个可独立开关的后处理步骤
type Step interface {
	Kind() string
	Enabled() bool
	ShouldRun(ev Event) (bool, string)
	Run(ctx context.Context, ev Event) error
}

// IndexFunc 重建媒体库缓存，events 是本轮合并进来的事件
type IndexFunc func(ctx context.Context, events []Event) error

// Pipeline 合并窗口内的入库事件，先重建缓存，缓存就绪后再逐个事件跑下游 step
type Pipeline struct {
	log      *logrus.Logger
	index    IndexFunc
	steps    []Step
	debounce time.Duration

	mu      sync.Mutex
	pending []Event
	timer   *time.Timer
	running bool
}

func NewPipeline(log *logrus.Logger, debounce time.Duration, index IndexFunc, steps ...Step) *Pipeline {
	return &Pipeline{
		log:      log,
		index:    index,
		steps:    steps,
		debounce: debounce,
	}
}

// Publish 受理一个事件，窗口内的事件合并成一次缓存重建
func (p *Pipeline) Publish(ev Event) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.pending = append(p.pending, ev)
	if p.timer == nil && p.running == false {
		p.timer = time.AfterFunc(p.debounce, p.flush)
	}
}

func (p *Pipeline) flush() {
	p.mu.Lock()
	if p.running {
		// 上一轮缓存重建还没结束，本轮事件留到下一轮；没有待处理事件就不用再排队
		if len(p.pending) > 0 {
			p.timer = time.AfterFunc(p.debounce, p.flush)
		}
		p.mu.Unlock()
		return
	}
	events := p.pending
	p.pending = nil
	p.timer = nil
	p.running = true
	p.mu.Unlock()

	defer func() {
		p.mu.Lock()
		p.running = false
		if len(p.pending) > 0 && p.timer == nil {
			p.timer = time.AfterFunc(p.debounce, p.flush)
		}
		p.mu.Unlock()
	}()

	if len(events) == 0 {
		// 空轮次不重建缓存，避免无谓的索引和媒体服务器请求
		return
	}

	if err := p.index(context.Background(), events); err != nil {
		p.log.Errorln("pipeline index failed, skip downstream steps:", err)
		return
	}

	for _, ev := range events {
		for _, step := range p.steps {
			p.runStep(step, ev)
		}
	}
}

// runStep 判断串行执行，执行放到独立 goroutine，单个 step 崩溃不影响其他 step
func (p *Pipeline) runStep(step Step, ev Event) {
	if step.Enabled() == false {
		return
	}

	ok, reason := step.ShouldRun(ev)
	if ok == false {
		p.log.Infoln("pipeline skip", step.Kind(), ev.VideoFPath, reason)
		return
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				p.log.Errorln("pipeline step panic", step.Kind(), ev.VideoFPath, r)
			}
		}()
		if err := step.Run(context.Background(), ev); err != nil {
			p.log.Errorln("pipeline step failed", step.Kind(), ev.VideoFPath, err)
		}
	}()
}
