package models

import "time"

type MessageResponse struct {
	ID uint `json:"id"`
	Content string `json:"content"`
	StreamTitle string `json:stream_title`
	CreatedAt time.Time `json:"created_at" example:"2025-09-30T14:48:00` 
}