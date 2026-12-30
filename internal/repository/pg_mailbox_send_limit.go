package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/warmbly/warmbly/internal/infrastructure/db"
	"github.com/warmbly/warmbly/internal/models"
)

// MailboxSendLimitRepository reads and sets a mailbox's own daily limit for unibox sends.
type MailboxSendLimitRepository interface {
	Get(ctx context.Context, mailbox uuid.UUID) (*models.MailboxSendLimit, error)
	Set(ctx context.Context, mailbox uuid.UUID, limit *int) error
}

type mailboxSendLimitRepository struct{ db *db.DB }

func NewMailboxSendLimitRepository(database *db.DB) MailboxSendLimitRepository {
	return &mailboxSendLimitRepository{db: database}
}

func (r *mailboxSendLimitRepository) Get(ctx context.Context, mailbox uuid.UUID) (*models.MailboxSendLimit, error) {
	standing, err := loadManualSendStanding(ctx, r.db, mailbox)
	if err != nil {
		return nil, err
	}
	allowance := models.ManualSendAllowanceFor(standing)
	out := &models.MailboxSendLimit{
		Max:      models.ManualSendProviderMax(standing.Provider, standing.Address),
		Today:    allowance.Daily,
		TodayNew: allowance.NewConversations,
	}
	if standing.DailyLimit > 0 {
		out.DailyLimit = &standing.DailyLimit
	}
	return out, nil
}

func (r *mailboxSendLimitRepository) Set(ctx context.Context, mailbox uuid.UUID, limit *int) error {
	_, err := r.db.Exec(ctx, `UPDATE email_accounts SET manual_daily_limit=$2 WHERE id=$1`, mailbox, limit)
	return err
}
