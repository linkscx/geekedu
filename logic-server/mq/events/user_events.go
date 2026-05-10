package events

import "time"

// UserRegisteredEvent 用户注册事件
type UserRegisteredEvent struct {
	EventID      string    `json:"event_id"`
	UserID       int32     `json:"user_id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	RegisteredAt time.Time `json:"registered_at"`
}
