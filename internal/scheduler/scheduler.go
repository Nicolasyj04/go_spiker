package scheduler

import (
	"go-spider/internal/types"
	"go-spider/pkg/dedup"
)

type QueuedScheduler struct {
	requestChan chan types.Request // 接收新任务的通道
	workerChan  chan chan types.Request
	dedup       dedup.Deduplicator // 接收空闲 Worker 的通道 (注意：通道的通道)
}

func NewQueuedScheduler() *QueuedScheduler {
	return &QueuedScheduler{
		requestChan: make(chan types.Request),
		workerChan:  make(chan chan types.Request),
		// 这里初始化 BloomFilter，预期处理 100 万个 URL
		dedup: dedup.NewBloomFilter(1000000),
	}
}

// WorkerChan 返回 workerChan，用于 Worker 注册自己
func (s *QueuedScheduler) WorkerChan() chan chan types.Request {
	return s.workerChan
}

// Submit 提交一个新的任务到调度器
func (s *QueuedScheduler) Submit(r types.Request) {
	if !s.dedup.AddIfAbsent(r.Url) {
		return
	}
	s.requestChan <- r
}

// Run 启动调度器的主循环
func (s *QueuedScheduler) Run() {
	// 生成专门的协程来处理调度逻辑
	go func() {
		// 1. 在内存中维护两个队列
		var requestQ []types.Request
		var workerQ []chan types.Request

		for {
			var activeRequest types.Request
			var activeWorker chan types.Request

			// 2. 关键逻辑：只有当既有任务又有 Worker 时，才激活“派发”动作
			if len(requestQ) > 0 && len(workerQ) > 0 {
				activeWorker = workerQ[0]
				activeRequest = requestQ[0]
			}

			// 3. Select 监听所有通道
			select {
			// Case A: 有新 Request 来了 -> 加入请求队列
			case r := <-s.requestChan:
				requestQ = append(requestQ, r)

			// Case B: 有 Worker 说它空闲了 -> 加入 Worker 队列
			case w := <-s.workerChan:
				workerQ = append(workerQ, w)

			// Case C: 既有任务又有 Worker -> 执行派发
			// 注意：如果 activeWorker 或 activeRequest 为 nil/零值，这个 case 会被 select 忽略（阻塞）
			// 这正是我们利用 Go Channel nil 特性的精髓！
			case activeWorker <- activeRequest:
				// 派发成功后，把任务和 Worker 分别从队列中移除
				requestQ = requestQ[1:]
				workerQ = workerQ[1:]
			}
		}
	}()
}
