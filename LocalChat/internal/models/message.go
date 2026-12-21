package models

import "time"

type Message struct {
	ID      int       `json:"id"`
	Sender  string    `json:"sender"`
	Text    string    `json:"text"`
	Created time.Time `json:"created"`
}
