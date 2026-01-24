package repository

import (
	"be-realtime-chat-app/services/chat-query-svc/internal/entity"
	"fmt"

	"github.com/gocql/gocql"
)

type messageUserCQLRepo struct {
	session *gocql.Session
}

type MessageUserCQLRepo interface {
	FindManyByUserID(userId string, limit int) (*[]*entity.MessageByUser, error)
}

func NewMessageUserCQLRepo(session *gocql.Session) MessageUserCQLRepo {
	return &messageUserCQLRepo{session: session}
}

func (r *messageUserCQLRepo) FindManyByUserID(userId string, limit int) (*[]*entity.MessageByUser, error) {
	var messages []*entity.MessageByUser

	query := `SELECT user_id, created_at, message_id, room_id, content, is_read, read_at 
	          FROM messages WHERE user_id = ? LIMIT ?`

	iter := r.session.Query(query, userId, limit).Iter()

	var msg entity.MessageByUser
	for iter.Scan(
		&msg.UserID,
		&msg.CreatedAt,
		&msg.MessageId,
		&msg.RoomID,
		&msg.Content,
		&msg.IsRead,
		msg.ReadAt,
	) {
		// Create a new copy of the message to avoid overwriting
		m := msg
		messages = append(messages, &m)
	}

	if err := iter.Close(); err != nil {
		return nil, fmt.Errorf("failed to find messages by room ID: %w", err)
	}

	return &messages, nil
}
