package parser

import (
	"bytes"
	"go-spider/internal/types"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ParsePostDetail 解析文章详情
func ParsePostDetail(contents []byte, url string) types.ParseResult {
	// 1. 加载 HTML
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(contents))
	if err != nil {
		// 如果解析失败，返回空结果（或者记录日志）
		return types.ParseResult{}
	}

	result := types.ParseResult{}

	// 2. 提取数据 (这里以假想的博客结构为例)
	// 假设标题在 <h1> 中
	title := doc.Find("h1").First().Text()
	// 假设作者在 class="author" 的 span 中
	author := doc.Find(".author").Text()
	// 假设正文在 id="content" 的 div 中
	content := doc.Find("#content").Text()

	// 3. 打包 Item
	result.Items = []interface{}{
		map[string]string{
			"URL":     url,
			"Title":   strings.TrimSpace(title),
			"Author":  strings.TrimSpace(author),
			"Content": strings.TrimSpace(content[:100]) + "...", // 只存前100字预览
		},
	}

	// 详情页通常没有新的 Request，除非你要抓取评论区
	return result
}
