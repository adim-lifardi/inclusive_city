package models

import "time"

type Report struct {
	ReportID     int       `json:"report_id"`
	UserID       int       `json:"user_id"`
	Title        string    `json:"title"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Category     string    `json:"category"`
	Status       string    `json:"status"`
	Location     string    `json:"location"`
	EvidencePath string    `json:"evidence_path"`
	CreatedAt    time.Time `json:"created_at"`
	Reply        string    `json:"reply"` // pesan balasan admin
}
