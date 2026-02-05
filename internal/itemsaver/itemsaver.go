package itemsaver

import (
	"context"
	"encoding/json"
	"log"
	"os"
)

// Start 启动存储服务
// 返回值：一个用于接收数据的 channel，调用者往这里面发数据即可
func Start(ctx context.Context, filename string) (chan interface{}, error) {
	// 1. 创建文件
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}

	// 2. 创建通信管道
	// 使用带缓冲的 Channel，避免 Saver 稍微慢一点就阻塞住 Worker
	out := make(chan interface{}, 1024)

	// 3. 启动后台协程负责写文件
	go func() {
		defer file.Close()
		// 创建 JSON 编码器
		encoder := json.NewEncoder(file)

		for {
			select {
			case item := <-out:
				// 收到数据，写入文件
				// Encode 会自动添加换行符，形成 JSON Lines 格式
				if err := encoder.Encode(item); err != nil {
					log.Printf("ItemSaver: error saving item: %v", err)
				}
				// 实际项目中这里可以加计数器，每存 1000 条打印一条日志

			case <-ctx.Done():
				// Context 结束，停止存储
				log.Println("ItemSaver: context closed, stopping...")
				return
			}
		}
	}()

	return out, nil
}
