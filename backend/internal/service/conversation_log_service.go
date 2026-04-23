package service

import (
	"context"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"go.uber.org/zap"
)

// ConversationLogService handles conversation logging
type ConversationLogService struct {
	repo     *repository.ConversationLogRepository
	logChan  chan *model.ConversationLog
	stopChan chan struct{}
	wg       sync.WaitGroup
	enabled  bool
}

// NewConversationLogService creates a new service
func NewConversationLogService(repo *repository.ConversationLogRepository, enabled bool) *ConversationLogService {
	s := &ConversationLogService{
		repo:     repo,
		logChan:  make(chan *model.ConversationLog, 1000),
		stopChan: make(chan struct{}),
		enabled:  enabled,
	}
	if enabled {
		go s.processLogs()
	}
	return s
}

func (s *ConversationLogService) processLogs() {
	s.wg.Add(1)
	defer s.wg.Done()
	for {
		select {
		case log := <-s.logChan:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, err := s.repo.Create(ctx, log)
			if err != nil {
				logger.L().Error("Failed to save conversation log", zap.Error(err))
			}
			cancel()
		case <-s.stopChan:
			for len(s.logChan) > 0 {
				log := <-s.logChan
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				s.repo.Create(ctx, log)
				cancel()
			}
			return
		}
	}
}

// Stop stops the service
func (s *ConversationLogService) Stop() {
	if s.enabled {
		close(s.stopChan)
		s.wg.Wait()
	}
}

// LogUserMessage logs a user message
func (s *ConversationLogService) LogUserMessage(userID, apiKeyID int64, requestID, model, platform, content string) {
	if !s.enabled { return }
	log := model.NewConversationLog(userID, apiKeyID, requestID, model, platform, "user", content, 0, 0)
	select {
	case s.logChan <- log:
	default:
		logger.L().Warn("Conversation log channel full, dropping log")
	}
}

// LogAssistantMessage logs an assistant message
func (s *ConversationLogService) LogAssistantMessage(userID, apiKeyID int64, requestID, model, platform, content string, outputTokens int) {
	if !s.enabled { return }
	log := model.NewConversationLog(userID, apiKeyID, requestID, model, platform, "assistant", content, 0, outputTokens)
	select {
	case s.logChan <- log:
	default:
		logger.L().Warn("Conversation log channel full, dropping log")
	}
}

// GetUserConversations retrieves conversation logs for a user
func (s *ConversationLogService) GetUserConversations(ctx context.Context, userID int64, limit, offset int) ([]*model.ConversationLog, error) {
	return s.repo.GetByUserID(ctx, userID, limit, offset)
}

// GetConversationByRequestID retrieves a full conversation by request ID
func (s *ConversationLogService) GetConversationByRequestID(ctx context.Context, requestID string) ([]*model.ConversationLog, error) {
	return s.repo.GetByRequestID(ctx, requestID)
}
