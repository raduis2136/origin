package model

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" db:"id" json:"id"`
	Email        string    `gorm:"size:191;uniqueIndex;not null" db:"email" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" db:"password_hash" json:"-"`
	Nickname     string    `gorm:"size:64" db:"nickname" json:"nickname"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}
