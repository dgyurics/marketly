package types

import "time"

type Notification struct {
	ID                  string    `json:"id"`
	Subject             string    `json:"subject"`
	RecipientID         string    `json:"recipient_id"`
	RecipientLastReadAt time.Time `json:"recipient_last_read_at"`
	Body                string    `json:"body"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedAt           time.Time `json:"created_at"`
}
