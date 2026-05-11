package models

import "time"

type Token struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null"`
	UserID    *uint     `json:"user_id" gorm:"index"`
	Used      bool      `json:"used" gorm:"default:false"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type CreateTokenRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}

type TokenResponse struct {
	Token     string    `json:"token"`
	Used      bool      `json:"used"`
	ExpiresAt time.Time `json:"expires_at"`
}

type RedeemTokenRequest struct {
	Token string `json:"token" binding:"required"`
}