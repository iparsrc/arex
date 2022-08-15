package model

import "time"

type User struct {
	ID        string    `json:"name"`
	CreatedAt time.Time `json:"create_time"`
	Name      string    `json:"display_name"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
}
