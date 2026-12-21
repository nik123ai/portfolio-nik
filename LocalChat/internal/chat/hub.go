package chat

import (
	"context"
	"localchat/internal/models"
	"localchat/internal/storage"
)

type MessageRequest struct {
	message models.Message
	result  chan error
}

type Hub struct {
	storage  storage.Storage
	messages chan MessageRequest
}

func NewHub(store storage.Storage) *Hub {
	return &Hub{
		storage:  store,
		messages: make(chan MessageRequest),
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case request := <-h.messages:

			err := h.storage.AddMessage(request.message)

			request.result <- err

		case <-ctx.Done():
			return
		}
	}
}

func (h *Hub) Publish(ctx context.Context, message models.Message) error {
	request := MessageRequest{
		message: message,
		result:  make(chan error, 1),
	}

	select {
	case h.messages <- request:

	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-request.result:
		return err

	case <-ctx.Done():
		return ctx.Err()
	}
}
