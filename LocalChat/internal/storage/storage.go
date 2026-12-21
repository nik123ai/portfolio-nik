package storage

import "localchat/internal/models"

type Storage interface {
	AddMessage(message models.Message) error
	GetMessage() []models.Message
}
