package server

import (
	"net/http"
)

// handleCode 代码助手。
// 本质是用代码助手的 system prompt 调普通对话，复用 handleChatWithPrompt。
func (s *Server) handleCode(w http.ResponseWriter, r *http.Request) {
	s.handleChatWithPrompt(w, r, "你是编程助手，代码用markdown代码块，解释简洁。")
}
