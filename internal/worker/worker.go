package worker

import (
	"context"
	"go-spider/internal/downloader"
	"go-spider/internal/types"
	"log"
)

// Process 是 Worker 的核心逻辑
// 它接收一个 Request，并在给定的 Context 约束下完成工作
func Process(ctx context.Context, r types.Request) (types.ParseResult, error) {
	// 1. 下载网页
	log.Printf("Fetching %s", r.Url)
	body, err := downloader.Fetch(ctx, r.Url)
	if err != nil {
		// 这里可以区分是超时错误还是网络错误
		log.Printf("Fetcher: error fetching url %s: %v", r.Url, err)
		return types.ParseResult{}, err
	}

	// 2. 调用 Request 自带的解析函数
	// 注意：ParserFunc 应该是纯内存操作，通常不需要 Context
	result := r.ParserFunc(body, r.Url)

	log.Printf("Parsed %s, found %d requests and %d items",
		r.Url, len(result.Requests), len(result.Items))

	return result, nil
}
