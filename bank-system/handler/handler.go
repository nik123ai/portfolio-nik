package handler

import (
	"bank-system/storage"
	"bank-system/worker"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type Handler struct {
	store *storage.Storage
	pool  *worker.Pool
}

func NewHandler(
	store *storage.Storage,
	pool *worker.Pool,
) *Handler {
	return &Handler{
		store: store,
		pool:  pool,
	}
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest

	switch {
	case errors.Is(err, storage.ErrAccountNotFound),
		errors.Is(err, storage.ErrUserNotFound):
		status = http.StatusNotFound

	case errors.Is(err, storage.ErrInsufficient):
		status = http.StatusConflict
	}

	writeJSON(w, status, map[string]string{
		"error": err.Error(),
	})
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("POST /accounts", h.CreateAccount)
	mux.HandleFunc("GET /accounts/{id}", h.GetAccount)
	mux.HandleFunc("GET /accounts/{id}/balance", h.GetBalance)
	mux.HandleFunc("POST /accounts/{id}/deposit", h.Deposit)
	mux.HandleFunc("POST /accounts/{id}/withdraw", h.Withdraw)
	mux.HandleFunc("POST /transfers", h.Transfer)
	mux.HandleFunc("GET /transactions/{id}", h.Transactions)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}

	if decodeJSON(r, &req) != nil || req.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "user data invalid"})
		return
	}
	user := h.store.CreateUser(req.Name)

	writeJSON(w, 201, user)
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID int `json:"user_id"`
	}

	if decodeJSON(r, &req) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	account, err := h.store.CreateAccount(req.UserID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, 201, account)
}

func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	account, ok := h.store.GetAccount(id)
	if !ok {
		writeJSON(w, 400, map[string]string{"error": "account not found"})
		return
	}
	writeJSON(w, 200, account)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	h.GetAccount(w, r)

}

func (h *Handler) Transfer(
    w http.ResponseWriter,
    r *http.Request,
) {
    var req struct {
        FromID int   `json:"from_account"`
        ToID   int   `json:"to_account"`
        Amount int64 `json:"amount"`
    }

    if err := decodeJSON(r, &req); err != nil {
        writeJSON(w, 400, map[string]string{
            "error": err.Error(),
        })
        return
    }

    if req.FromID <= 0 || req.ToID <= 0 || req.Amount <= 0 {
        writeJSON(w, 400, map[string]string{
            "error": "invalid transfer data",
        })
        return
    }

    err := h.pool.Submit(
        r.Context(),
        req.FromID,
        req.ToID,
        req.Amount,
    )

    if err != nil {
        writeError(w, err)
        return
    }

    writeJSON(w, 200, map[string]string{
        "status":  "success",
        "message": "transfer completed",
    })
}
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid account id"})
		return
	}
	var req struct {
		Amount int64 `json:"amount"`
	}

	if decodeJSON(r, &req) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}

	if err := h.store.Deposit(id, req.Amount); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{
		"message": "deposit succesfull",
	})
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid account id"})
		return
	}
	var req struct {
		Amount int64 `json:"amount"`
	}

	if decodeJSON(r, &req) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	if err := h.store.Withdraw(id, req.Amount); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{
		"message": "withdraw succesfull",
	})
}

func (h *Handler) Transactions(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid account id"})
		return
	}

	if _, ok := h.store.GetAccount(id); !ok {
		writeJSON(w, 404, map[string]string{"error": "account not found"})
		return
	}

	transaction := h.store.GetTransactions(id)
	writeJSON(w, 200, transaction)
}
