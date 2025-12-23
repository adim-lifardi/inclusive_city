package models

import "time"

type SurveyResponse struct {
	ResponseID int       `json:"response_id"`
	UserID     int       `json:"user_id"`
	SurveyID   int       `json:"survey_id"`
	Answer     string    `json:"answer"`
	Comment    string    `json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
}
