package model

import "time"

// ConversationLog represents a single message in a conversation
type ConversationLog struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	APIKeyID     int64     `json:"api_key_id"`
	RequestID    string    `json:"request_id"`
	Model        string    `json:"model"`
	Platform     string    `json:"platform"`
	Role         string    `json:"role"`
	Content      string    `json:"content"`
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewConversationLog creates a new conversation log entry
func NewConversationLog(userID, apiKeyID int64, requestID, model, platform, role, content string, inputTokens, outputTokens int) *ConversationLog {
	return &ConversationLog{
		UserID:       userID,
		APIKeyID:     apiKeyID,
		RequestID:    requestID,
		Model:        model,
		Platform:     platform,
		Role:         role,
		Content:      content,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		CreatedAt:    time.Now(),
	}
}
