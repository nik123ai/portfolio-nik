package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"localchat/internal/chat"
	"localchat/internal/models"
	"localchat/internal/storage"
)

type Handler struct {
	storage storage.Storage
	hub     *chat.Hub
}

func NewHandler(storage storage.Storage, hub *chat.Hub) *Handler {
	return &Handler{
		storage: storage,
		hub:     hub,
	}
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(
			w, "Метод не подтвержден", http.StatusMethodNotAllowed,
		)
		return
	}

	var Input struct {
		Sender string `json:"sender"`
		Text   string `json:"text"`
	}

	err := json.NewDecoder(r.Body).Decode(&Input)

	if err != nil {
		http.Error(
			w, "Неверный json", http.StatusBadRequest,
		)
		return
	}

	if Input.Sender == "" || Input.Text == "" {
		http.Error(
			w, "Отправитель или текст пустые", http.StatusBadRequest,
		)
	}

	message := models.Message{
		Sender:  Input.Sender,
		Text:    Input.Text,
		Created: time.Now(),
	}

	err = h.hub.Publish(r.Context(), message)

	if err != nil {
		http.Error(
			w, "Неудачное сохранение сообщения", http.StatusInternalServerError,
		)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(message)
}

func (h *Handler) GetMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Метод выбран не верно",
			http.StatusMethodNotAllowed,
		)
		return
	}

	messages := h.storage.GetMessage()

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(messages)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
