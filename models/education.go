package models

import "time"

type Education struct {
	EduID     int       `json:"edu_id"`
	Title     string    `form:"title" 		json:"title"`
	Content   string    `form:"content" 	json:"content"`
	MediaType string    `form:"media_type" 	json:"media_type"` // contoh: "image", "video", "pdf"
	MediaPath string    `form:"media_path" 	json:"media_path"` // path atau URL file
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
