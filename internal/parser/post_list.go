package parser

import (
	"bytes"
	"go-spider/internal/types"

	"github.com/PuerkitoBio/goquery"
)

// ParsePostList 解析文章列表
func ParsePostList(contents []byte, url string) types.ParseResult {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(contents))
	if err != nil {
		return types.ParseResult{}
	}

	result := types.ParseResult{}

	// 1. 查找列表中的所有链接
	// 假设文章链接都在 <a class="post-link"> 中
	// 注意：这里的选择器 ".post-link" 需要根据目标网站实际修改！
	// 如果是简单的测试，可以用 "a[href]" 抓取所有链接
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		// 提取 href 属性
		href, exists := s.Attr("href")
		if !exists || href == "" || href == "#" {
			return
		}

		// 2. 这是一个文章详情页吗？
		// 实际项目中通常用正则判断 URL 格式，比如 /p/12345
		// 这里简单粗暴：只要有链接就深入抓取，并用 ParsePostDetail 解析
		result.Requests = append(result.Requests, types.Request{
			Url:        fixUrl(href, url), // 处理相对路径
			ParserFunc: ParsePostDetail,   // 【关键】指定下一层由谁来处理
		})
	})

	return result
}

// fixUrl 简单的相对路径转绝对路径辅助函数
func fixUrl(href string, baseUrl string) string {
	// 实际场景需要用 net/url 包处理 ../ 等复杂情况
	// 这里做个简单演示
	if len(href) > 4 && href[:4] == "http" {
		return href
	}
	return "https://google.golang.org" + href // 假设 base 是这个
}
