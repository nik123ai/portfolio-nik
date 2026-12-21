// папка models
package models

import "time"

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Account struct {
	ID      int   `json:"id"`
	UserID  int   `json:"user_id"`
	Balance int64 `json:"balance"`
}

type Transaction struct {
	ID        int       `json:"id"`
	FromID    int       `json:"from_account"`
	ToID      int       `json:"to_account"`
	Amount    int64     `json:"amount"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}
