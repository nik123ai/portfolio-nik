package models

import "time"

type User struct {
	ID       int       `json:"id"`
	Username string    `json:"username"`
	Created  time.Time `json:"created"`
}
