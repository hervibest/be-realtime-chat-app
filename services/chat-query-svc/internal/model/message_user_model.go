package model

type MessageUserResponse struct {
	UserID    string `json:"user_id"`
	CreatedAt string `json:"created_at"`
	MessageId string `json:"message_id"`
	RoomID    string `json:"room_id"`
	Content   string `json:"content"`
	IsRead    bool   `json:"is_read"`
	ReadAt    string `json:"read_at"`
}
