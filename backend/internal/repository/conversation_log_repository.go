package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/model"
)

// ConversationLogRepository handles conversation log database operations
type ConversationLogRepository struct {
	db *sql.DB
}

// NewConversationLogRepository creates a new repository
func NewConversationLogRepository(db *sql.DB) *ConversationLogRepository {
	return &ConversationLogRepository{db: db}
}

// Create inserts a new conversation log
func (r *ConversationLogRepository) Create(ctx context.Context, log *model.ConversationLog) (int64, error) {
	query := `
		INSERT INTO conversation_logs (user_id, api_key_id, request_id, model, platform, role, content, input_tokens, output_tokens, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`
	var id int64
	err := r.db.QueryRowContext(ctx, query,
		log.UserID, log.APIKeyID, log.RequestID, log.Model, log.Platform,
		log.Role, log.Content, log.InputTokens, log.OutputTokens, log.CreatedAt,
	).Scan(&id)
	return id, err
}

// GetByUserID retrieves conversation logs for a user
func (r *ConversationLogRepository) GetByUserID(ctx context.Context, userID int64, limit, offset int) ([]*model.ConversationLog, error) {
	query := `
		SELECT id, user_id, api_key_id, request_id, model, platform, role, content, input_tokens, output_tokens, created_at
		FROM conversation_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*model.ConversationLog
	for rows.Next() {
		log := &model.ConversationLog{}
		err := rows.Scan(&log.ID, &log.UserID, &log.APIKeyID, &log.RequestID, &log.Model,
			&log.Platform, &log.Role, &log.Content, &log.InputTokens, &log.OutputTokens, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

// GetByRequestID retrieves a full conversation by request ID
func (r *ConversationLogRepository) GetByRequestID(ctx context.Context, requestID string) ([]*model.ConversationLog, error) {
	query := `
		SELECT id, user_id, api_key_id, request_id, model, platform, role, content, input_tokens, output_tokens, created_at
		FROM conversation_logs
		WHERE request_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*model.ConversationLog
	for rows.Next() {
		log := &model.ConversationLog{}
		err := rows.Scan(&log.ID, &log.UserID, &log.APIKeyID, &log.RequestID, &log.Model,
			&log.Platform, &log.Role, &log.Content, &log.InputTokens, &log.OutputTokens, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}
