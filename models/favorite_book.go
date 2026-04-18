package models

import "time"

type FavoriteBook struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_book" json:"user_id"`
	BookID    uint      `gorm:"not null;uniqueIndex:idx_user_book" json:"book_id"`
	CreatedAt time.Time `json:"created_at"`
}
