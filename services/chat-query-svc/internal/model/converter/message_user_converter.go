package converter

import (
	"be-realtime-chat-app/services/chat-query-svc/internal/entity"
	"be-realtime-chat-app/services/chat-query-svc/internal/model"
)

func MessageUserToResponse(message *entity.MessageByUser) *model.MessageUserResponse {
	if message == nil {
		return nil
	}
	return &model.MessageUserResponse{
		UserID:    message.UserID,
		CreatedAt: message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		MessageId: message.MessageId,
		RoomID:    message.RoomID,
		Content:   message.Content,
		IsRead:    message.IsRead,
		ReadAt:    message.ReadAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func MessageUsersToResponses(messages *[]*entity.MessageByUser) *[]*model.MessageUserResponse {
	if *messages == nil {
		return nil
	}

	responses := make([]*model.MessageUserResponse, len(*messages))
	for i, message := range *messages {
		responses[i] = MessageUserToResponse(message)
	}
	return &responses
}
