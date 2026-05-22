package model

import "time"

type Post struct {
	ID        uint      `gorm:"primaryKey" db:"id" json:"id"`
	UserID    uint      `gorm:"not null;index" db:"user_id" json:"user_id"`
	Title     string    `gorm:"size:200;not null" db:"title" json:"title"`
	Content   string    `gorm:"type:text;not null" db:"content" json:"content"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
