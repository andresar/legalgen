package models

import "time"

type GeneratedDocument struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"user_id" gorm:"not null"`
	DocumentType string    `json:"document_type" gorm:"not null"`
	DocumentName string    `json:"document_name"`
	Country      string    `json:"country" gorm:"default:CL"`
	CreatedAt    time.Time `json:"created_at"`
}

type DocumentHistoryResponse struct {
	ID           uint   `json:"id"`
	DocumentType string `json:"document_type"`
	DocumentName string `json:"document_name"`
	Country      string `json:"country"`
	CreatedAt    string `json:"created_at"`
}