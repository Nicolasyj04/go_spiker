package downloader

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/net/html/charset" // 需要: go get golang.org/x/net/html
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// 全局 Client，利用 Transport 实现连接池复用
// 避免每次请求都创建新的 TCP 连接
var client = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        100,              // 最大空闲连接数
		MaxIdleConnsPerHost: 20,               // 每个 Host 的最大空闲连接数
		IdleConnTimeout:     90 * time.Second, // 空闲超时
	},
}

// Fetch 根据 URL 获取网页内容
// 重点：接收 context 实现超时控制
func Fetch(ctx context.Context, url string) ([]byte, error) {
	// 1. 构建请求 (注入 Context)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request error: %w", err)
	}

	// 2. 伪装 User-Agent (模拟 Chrome)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	// 3. 发起请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, err // 如果 Context 超时，这里会返回 context.DeadlineExceeded
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error status code: %d", resp.StatusCode)
	}

	// 4. 读取内容 (并处理编码，将 GBK 等转为 UTF-8)
	// 这里使用 bufio.Reader 预读头部来检测编码，是比较通用的做法
	bodyReader := bufio.NewReader(resp.Body)
	e := determineEncoding(bodyReader)
	utf8Reader := transform.NewReader(bodyReader, e.NewDecoder())

	return io.ReadAll(utf8Reader)
}

// determineEncoding 自动检测网页编码
func determineEncoding(r *bufio.Reader) encoding.Encoding {
	// 预读 1024 字节用于检测
	bytes, err := r.Peek(1024)
	if err != nil {
		// 如果读不到 1024 字节，直接默认 UTF-8
		return unicode.UTF8
	}
	e, _, _ := charset.DetermineEncoding(bytes, "")
	return e
}
