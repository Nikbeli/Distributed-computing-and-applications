package models

import "time"

// Предоставляет стрим в системе
type Stream struct {
	// Id стрима
	ID uint `gorm:"primaryKey" json:"id"`

	// Название стрима
	Title string `json:"title"`

	// Время запуска стрима
	StartedAt time.Time `json:"started_at" example:"2025-09-30T14:48:00Z"`

	// Время окончания стрима
	EndedAt *time.Time `json:"ended_at" example:"2025-09-30T15:48:00Z"`
}