package main

import (
	"bytes"
	"context"
	"go-spider/internal/engine"
	"go-spider/internal/itemsaver" // [引入新包]
	"go-spider/internal/scheduler"
	"go-spider/internal/types"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// 定义一个结构体，让 JSON 输出更标准
type PageData struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Size  int    `json:"size"`
}

func ParseAllLinks(contents []byte, currentUrl string) types.ParseResult {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(contents))
	if err != nil {
		return types.ParseResult{}
	}

	result := types.ParseResult{}

	// 1. 提取有用的数据 (Item)
	title := strings.TrimSpace(doc.Find("title").Text())
	data := PageData{
		Title: title,
		URL:   currentUrl,
		Size:  len(contents),
	}
	// 加入 Items 列表
	result.Items = append(result.Items, data)

	// 2. 提取链接 (Request)
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists || href == "" || href == "#" || href == "javascript:;" {
			return
		}
		fullUrl, err := fixUrl(href, currentUrl)
		if err != nil {
			return
		}
		result.Requests = append(result.Requests, types.Request{
			Url:        fullUrl,
			ParserFunc: ParseAllLinks,
		})
	})

	return result
}

func fixUrl(href, base string) (string, error) {
	u, err := url.Parse(href)
	if err != nil {
		return "", err
	}
	baseUrl, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	return baseUrl.ResolveReference(u).String(), nil
}

func main() {
	// 运行 10 秒
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. [关键步骤] 启动 ItemSaver
	// 它会返回一个 Channel，往里扔数据就会自动写入 "scraped_data.json"
	itemChan, err := itemsaver.Start(ctx, "scraped_data.json")
	if err != nil {
		panic(err)
	}

	// 2. 启动 Engine
	e := engine.ConcurrentEngine{
		Scheduler:   scheduler.NewQueuedScheduler(),
		WorkerCount: 50,
		QPS:         0,        // 全速运行
		ItemChan:    itemChan, // [关键步骤] 注入 Channel
	}

	e.Run(ctx, types.Request{
		Url:        "https://www.baidu.com", // 或者换成 "https://go.dev"
		ParserFunc: ParseAllLinks,
	})
}
