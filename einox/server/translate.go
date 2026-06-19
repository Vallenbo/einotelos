package server

import (
	"net/http"
)

// handleTranslate 翻译助手。
func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	s.handleChatWithPrompt(w, r, "翻译助手：中文翻英文，英文翻中文，只输出译文。")
}
