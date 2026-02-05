package types

// Request 代表一个单独的抓取任务
type Request struct {
	Url        string     // 目标 URL
	ParserFunc ParserFunc // 拿到响应后，用哪个函数来解析它？
}

// ParseResult 代表 Worker 处理完一个 Request 后的结果
type ParseResult struct {
	Requests []Request     // 解析出的新 URL (例如从列表页发现了详情页)
	Items    []interface{} // 解析出的实际数据 (例如视频标题、用户信息)
}

// ParserFunc 定义了解析函数的签名
// 它接收网页内容 ([]byte) 和 URL，返回解析结果
type ParserFunc func(contents []byte, url string) ParseResult

// NilParser 是一个空的解析函数，用于占位或防止 nil 指针错误
func NilParser(contents []byte, url string) ParseResult {
	return ParseResult{}
}
