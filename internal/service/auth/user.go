package auth

import (
	"time"
)

type User struct {
	UserName  string    `gorm:"column:username"`
	HashKey   string    `gorm:"column:password_hash"`
	ID        int       `gorm:"column:id"`
	Email     string    `gorm:"column:email"`
	CreatedAt time.Time `gorm:"column:created_at"`
}
