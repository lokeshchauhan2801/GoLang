package model

import "time"

// RefreshToken stores only the SHA-256 hash of a refresh token, never the
// token itself. Rows are deleted for real (no soft delete) when used.
type RefreshToken struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null;index"`
	TokenHash string `gorm:"size:64;not null;uniqueIndex"`
	ExpiresAt time.Time
	CreatedAt time.Time
}
