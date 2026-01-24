package usecase

import (
	"be-realtime-chat-app/services/chat-query-svc/internal/adapter"
	"be-realtime-chat-app/services/chat-query-svc/internal/model"
	"be-realtime-chat-app/services/chat-query-svc/internal/model/converter"
	"be-realtime-chat-app/services/chat-query-svc/internal/repository"
	"be-realtime-chat-app/services/commoner/helper"
	"be-realtime-chat-app/services/commoner/logs"
	"context"
)

type NotificationUseCase interface {
	GetTenLatestNotification(ctx context.Context, roomID string) (*[]*model.MessageUserResponse, error)
}

type notificationUseCase struct {
	messageByUserCQLRepo     repository.MessageUserCQLRepo
	messageElasticRepository repository.MessageElasticRepo
	roomAdapter              adapter.RoomAdapter
	customValidator          helper.CustomValidator
	log                      logs.Log
}

func NewNotificationUseCase(messageByUserCQLRepo repository.MessageUserCQLRepo, messageElasticRepository repository.MessageElasticRepo,
	roomAdapter adapter.RoomAdapter, customValidator helper.CustomValidator, log logs.Log) NotificationUseCase {
	return &notificationUseCase{
		messageByUserCQLRepo:     messageByUserCQLRepo,
		messageElasticRepository: messageElasticRepository,
		roomAdapter:              roomAdapter,
		log:                      log,
	}
}

func (uc *notificationUseCase) GetTenLatestNotification(ctx context.Context, userId string) (*[]*model.MessageUserResponse, error) {
	messages, err := uc.messageByUserCQLRepo.FindManyByUserID(userId, 10)
	if err != nil {
		return nil, err
	}

	return converter.MessageUsersToResponses(messages), nil
}
