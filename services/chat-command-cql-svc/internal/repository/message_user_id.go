package repository

import (
	"be-realtime-chat-app/services/chat-command-cql-svc/internal/entity"
	"fmt"
	"time"

	"github.com/gocql/gocql"
)

type messageByUserIdRepo struct {
	session DB
}

type MessageByUserIdRepo interface {
	Insert(message *entity.MessageByUser) error
	SoftDelete(id string) error
}

func NewMessageByUserIdRepo(session DB) MessageByUserIdRepo {
	return &messageByUserIdRepo{session: session}
}

func (r *messageByUserIdRepo) Insert(message *entity.MessageByUser) error {
	query := `INSERT INTO messages_by_user (user_id, created_at, message_id, room_id, content, is_read) 
	          VALUES (?, ?, ?, ?, ?, ?)`

	q := r.session.Query(query,
		message.UserID,
		gocql.TimeUUID(),
		message.MessageId,
		message.RoomID,
		message.Content,
		false,
	)

	if err := q.Exec(); err != nil {
		return fmt.Errorf("failed to insert message: %w", err)
	}
	return nil
}

func (r *messageByUserIdRepo) SoftDelete(id string) error {
	query := `UPDATE messages_by_user SET deleted_at = ? WHERE id = ?`

	q := r.session.Query(query, time.Now(), id)

	if err := q.Exec(); err != nil {
		return fmt.Errorf("failed to soft delete message: %w", err)
	}
	return nil
}
