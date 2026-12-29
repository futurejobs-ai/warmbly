package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/warmbly/warmbly/internal/errx"
	"github.com/warmbly/warmbly/internal/models"
)

// GetEmailSendLimit returns the mailbox's own daily limit for unibox sends.
// GET /emails/:id/send-limit
func (h *Handler) GetEmailSendLimit(c *gin.Context) {
	accountID, ok := h.resolveOwnedMailbox(c)
	if !ok {
		return
	}
	limit, err := h.SendLimitRepo.Get(c.Request.Context(), accountID)
	if err != nil {
		errx.Handle(c, errx.InternalError())
		return
	}
	c.JSON(http.StatusOK, limit)
}

// UpdateEmailSendLimit sets or clears that limit.
// PUT /emails/:id/send-limit
func (h *Handler) UpdateEmailSendLimit(c *gin.Context) {
	accountID, ok := h.resolveOwnedMailbox(c)
	if !ok {
		return
	}
	var req models.UpdateMailboxSendLimit
	if err := c.ShouldBindJSON(&req); err != nil {
		errx.Handle(c, errx.InvalidBody(err))
		return
	}
	current, err := h.SendLimitRepo.Get(c.Request.Context(), accountID)
	if err != nil {
		errx.Handle(c, errx.InternalError())
		return
	}
	if req.DailyLimit != nil && (*req.DailyLimit < 1 || *req.DailyLimit > current.Max) {
		errx.Handle(c, errx.New(errx.BadRequest, fmt.Sprintf("daily_limit must be between 1 and %d for this mailbox", current.Max)))
		return
	}
	if err := h.SendLimitRepo.Set(c.Request.Context(), accountID, req.DailyLimit); err != nil {
		errx.Handle(c, errx.InternalError())
		return
	}
	h.auditOrg(c, models.AuditActionUpdate, models.AuditEntityEmailAccount, &accountID, nil, nil)
	h.GetEmailSendLimit(c)
}
