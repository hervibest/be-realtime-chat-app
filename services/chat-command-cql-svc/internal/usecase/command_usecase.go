package usecase

import (
	"be-realtime-chat-app/services/chat-command-cql-svc/internal/entity"
	"be-realtime-chat-app/services/chat-command-cql-svc/internal/helper/logs"
	"be-realtime-chat-app/services/chat-command-cql-svc/internal/model/event"
	"be-realtime-chat-app/services/chat-command-cql-svc/internal/repository"
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

type CommandUseCase interface {
	PersistChat(ctx context.Context, request *event.Message) error
}

type commandUseCaseImpl struct {
	messageRoomRepository repository.MessageByRoomIdRepo
	messageUserRepository repository.MessageByUserIdRepo
	log                   logs.Log
}

func NewCommandUseCase(messageRoomRepository repository.MessageByRoomIdRepo, messageUserRepository repository.MessageByUserIdRepo, log logs.Log) CommandUseCase {
	return &commandUseCaseImpl{
		messageRoomRepository: messageRoomRepository,
		messageUserRepository: messageUserRepository,
		log:                   log,
	}
}

func (uc *commandUseCaseImpl) PersistChat(ctx context.Context, request *event.Message) error {
	uc.log.Info("PersistChat called", zap.String("message_id", request.ID), zap.String("created_at", request.CreatedAt))
	createdAt, err := time.Parse(time.RFC3339Nano, request.CreatedAt)
	if err != nil {
		uc.log.Error("error parsing created_at", zap.Error(err), zap.String("created_at", request.CreatedAt))
		return fmt.Errorf("invalid created_at format: %w", err)
	}

	duration := time.Since(createdAt)
	duration.Seconds()
	uc.log.Info("Message created at", zap.String("created_at", request.CreatedAt), zap.Float64("duration_since_created", duration.Seconds()))

	message := &entity.MessageByRoom{
		ID:        request.ID,
		UUID:      request.UUID,
		RoomID:    request.RoomID,
		UserID:    request.UserID,
		Username:  request.Username,
		Content:   request.Content,
		CreatedAt: createdAt,
	}

	fmt.Println("Persisting message:", message)

	if err := uc.messageRoomRepository.Insert(message); err != nil {
		return err
	}

	messageByUser := &entity.MessageByUser{
		UserID:    request.UserID,
		CreatedAt: createdAt,
		MessageId: request.ID,
		RoomID:    request.RoomID,
		Content:   request.Content,
	}

	fmt.Println("Persisting message by user id:", message)

	if err := uc.messageUserRepository.Insert(messageByUser); err != nil {
		return err
	}

	return nil
}
