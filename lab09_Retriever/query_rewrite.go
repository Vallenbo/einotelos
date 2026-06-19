package main

import "strings"

// RewriteQuery：不依赖 LLM 的"轻量 rewrite"，核心目标是让检索更像"关键词+意图"
// 真实项目里你可以替换成：LLM rewrite / 多路 query 扩展 / 同义词扩展等
func RewriteQuery(q string) string {
	s := strings.TrimSpace(q)
	s = strings.ReplaceAll(s, "？", "")
	s = strings.ReplaceAll(s, "。", "")
	// 非严格示例：把"我想/我要/适合新手"这类语气词压缩成更检索友好的表达
	s = strings.ReplaceAll(s, "我想", "")
	s = strings.ReplaceAll(s, "我要", "")
	s = strings.ReplaceAll(s, "适合新手的", "新手 适合")
	s = strings.ReplaceAll(s, "有哪些", "列表")
	// 让 query 更"检索化"
	return strings.Join(strings.Fields(s), " ")
}
