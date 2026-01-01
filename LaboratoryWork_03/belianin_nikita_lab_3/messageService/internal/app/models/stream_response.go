package models

type StreamResponse struct {
	ID uint `json:"id"`
	Title string `json:"title"`
	StartedAt string `json:started_at`
	EndedAt *string `json:ended_at`
}