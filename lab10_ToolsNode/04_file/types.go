package main

type FileReaderParams struct {
	FilePath string `json:"filepath"`
}

type FileReaderResult struct {
	Content string `json:"content,omitempty"`
	Error   string `json:"error,omitempty"`
}

type FileWriterParams struct {
	FilePath string `json:"filepath"`
	Content  string `json:"content"`
}

type FileWriterResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
