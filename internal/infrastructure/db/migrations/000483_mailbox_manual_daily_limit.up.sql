-- A mailbox's own daily limit for unibox sends; NULL keeps the fair-use default.
ALTER TABLE email_accounts
    ADD COLUMN manual_daily_limit integer CHECK (manual_daily_limit > 0);
