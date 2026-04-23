package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ConversationHandler handles conversation log endpoints
type ConversationHandler struct {
	repo *repository.ConversationLogRepository
}

// NewConversationHandler creates a new handler
func NewConversationHandler(repo *repository.ConversationLogRepository) *ConversationHandler {
	return &ConversationHandler{repo: repo}
}

// GetConversations returns conversation logs for the current user
// GET /api/v1/conversations
func (h *ConversationHandler) GetConversations(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10e9)
	defer cancel()

	logs, err := h.repo.GetByUserID(ctx, subject.UserID, limit, offset)
	if err != nil {
		logger.L().Error("Failed to get conversations", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve conversations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": logs, "limit": limit, "offset": offset})
}

// GetConversationByRequest returns a full conversation by request ID
// GET /api/v1/conversations/:request_id
func (h *ConversationHandler) GetConversationByRequest(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	requestID := c.Param("request_id")
	if requestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request_id is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10e9)
	defer cancel()

	logs, err := h.repo.GetByRequestID(ctx, requestID)
	if err != nil {
		logger.L().Error("Failed to get conversation", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve conversation"})
		return
	}

	if len(logs) > 0 && logs[0].UserID != subject.UserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": logs})
}
