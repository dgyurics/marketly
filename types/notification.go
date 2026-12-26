package types

import "time"

type NotificationType string

// Notification types:
// - notification: System/admin initiated one-way communication to notify users of events
// - support: Admin response to customer tickets, allows customer to reply back and forth
const (
	Support          NotificationType = "support"
	NotificationKind NotificationType = "notification"
)

type Notification struct {
	ID                  string           `json:"id"`
	Type                NotificationType `json:"type"`
	Subject             string           `json:"subject"`
	RecipientID         string           `json:"recipient_id"`
	RecipientLastReadAt time.Time        `json:"recipient_last_read_at"`
	Body                string           `json:"body"`
	UpdatedAt           time.Time        `json:"updated_at"`
	CreatedAt           time.Time        `json:"created_at"`
}
