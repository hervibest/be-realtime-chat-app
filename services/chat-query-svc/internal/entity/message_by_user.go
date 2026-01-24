package entity

import "time"

type MessageByUser struct {
	UserID    string     `json:"user_id"`
	CreatedAt time.Time  `json:"created_at"`
	MessageId string     `json:"message_id"`
	RoomID    string     `json:"room_id"`
	Content   string     `json:"content"`
	IsRead    bool       `json:"is_read"`
	ReadAt    *time.Time `json:"read_at"`
}
