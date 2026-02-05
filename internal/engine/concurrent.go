package engine

import (
	"context"
	"go-spider/internal/types" // 引入数据结构
	"go-spider/internal/worker"
	"log"

	"golang.org/x/time/rate" // 引入执行逻辑
)

// Scheduler 接口定义更新
type Scheduler interface {
	Submit(types.Request)
	WorkerChan() chan chan types.Request
	Run()
}

type ConcurrentEngine struct {
	Scheduler   Scheduler
	WorkerCount int
	QPS         int
	ItemChan    chan interface{} // [新增] 用于传送抓取到的数据
}

func (e *ConcurrentEngine) Run(ctx context.Context, seeds ...types.Request) {
	// 1. 初始化限流器 (Rate Limiter)
	// limit: 每秒产生多少令牌 (QPS)
	// burst: 桶的大小 (允许瞬间爆发多少个请求)
	// 这里我们将 burst 设为 1，意味着严格限制速度，不允许突发流量
	e.Scheduler.Run()
	var limiter *rate.Limiter
	if e.QPS > 0 {
		limiter = rate.NewLimiter(rate.Limit(e.QPS), 1)
	}

	for i := 0; i < e.WorkerCount; i++ {
		// 2. 将限流器传递给 Worker
		e.createWorker(ctx, make(chan types.Request), limiter)
	}

	for _, r := range seeds {
		e.Scheduler.Submit(r)
	}

	<-ctx.Done()
	log.Println("Engine: Context closed, shutting down...")
}

func (e *ConcurrentEngine) createWorker(ctx context.Context, in chan types.Request, limiter *rate.Limiter) {
	go func() {
		for {
			select {
			case e.Scheduler.WorkerChan() <- in:
			case <-ctx.Done():
				return
			}

			select {
			case request := <-in:
				if limiter != nil {
					if err := limiter.Wait(ctx); err != nil {
						return
					}
				}

				result, err := worker.Process(ctx, request)
				if err != nil {
					continue
				}

				// [新增] 处理抓取到的 Items
				// 将数据发送给 ItemSaver
				// 使用 go func 防止因为 Saver 写入慢而阻塞当前的 Worker 抓取下一个任务
				for _, item := range result.Items {
					go func(i interface{}) {
						// 注意：这里需要检查 e.ItemChan 是否为 nil，防止 panic
						if e.ItemChan != nil {
							e.ItemChan <- i
						}
					}(item)
				}

				for _, req := range result.Requests {
					e.Scheduler.Submit(req)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}
