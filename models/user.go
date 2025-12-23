package models

import (
	"time"
)

type User struct {
	ID        int       `json:"user_id"`
	Name      string    `form:"name" json:"name"`
	Email     string    `form:"email" json:"email"`
	Password  string    `form:"password" json:"passwoard"`
	Role      string    `form:"role" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
