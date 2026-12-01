package events

import "uuid"

// UserCreated はこのドメイン固有のイベント。共通 Envelope は使わない。
type UserCreated struct {
	UserID    uuid.UUID `json:"user_id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Password  string    `json:"password"`
	Email     string    `json:"email"`
}
