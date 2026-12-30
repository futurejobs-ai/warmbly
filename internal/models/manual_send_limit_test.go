package models

import (
	"testing"
	"time"
)

func TestManualSendOwnDailyLimit(t *testing.T) {
	old := 30 * 24 * time.Hour
	cases := []struct {
		name       string
		limit      int
		age        time.Duration
		daily, new int
	}{
		{"default", 0, old, 400, 100},
		{"raised", 300, old, 300, 300},
		{"lowered below the floor", 10, old, 10, 10},
		{"capped at the provider", 5000, old, 500, 500},
		{"new mailbox is still reduced", 300, time.Hour, 75, 75},
	}
	for _, tc := range cases {
		got := ManualSendAllowanceFor(ManualSendStanding{Provider: InboxProviderGoogle, Address: "a@gmail.com", ConnectedFor: tc.age, DailyLimit: tc.limit})
		if got.Daily != tc.daily || got.NewConversations != tc.new || got.Hourly > got.Daily {
			t.Errorf("%s: got %+v, want daily %d new %d", tc.name, got, tc.daily, tc.new)
		}
	}
}

func TestManualSendProviderMaxFollowsConsumerAddress(t *testing.T) {
	if got := ManualSendProviderMax(InboxProvider("smtp_imap"), "a@gmail.com"); got != ManualSendMaxConsumerG {
		t.Errorf("gmail.com on SMTP: got %d", got)
	}
	if got := ManualSendProviderMax(InboxProvider("smtp_imap"), "a@example.com"); got != ManualSendMaxSMTP {
		t.Errorf("own domain on SMTP: got %d", got)
	}
}
