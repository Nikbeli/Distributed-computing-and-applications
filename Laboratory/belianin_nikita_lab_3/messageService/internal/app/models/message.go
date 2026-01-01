package models

import "time"

// Предоставляет сообщения в систему 
type Message struct {
	// Id сообщения
	ID uint `gorm:"primaryKey" json:"id"`

	// Иденификатор стрима и связь с ним
	StreamID uint `json:"stream_id"`
	
	// Содержание комментария (контент)
	Content string `json:"content"`

	// Время отправки сообщения
	CreatedAt time.Time `json:"created_at example:"2025-09-30T14:46:00Z`	
}