package models

import "time"

type Survey struct {
	ID          int       `json:"survey_id"`
	Title       string    `form:"title" json:"title"`
	Description string    `form:"description" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Questions   []SurveyQuestion
}

type SurveyQuestion struct {
	ID       int    `json:"question_id"`
	SurveyID int    `json:"survey_id"`
	Text     string `form:"question_text" json:"question_text"`
	Type     string `form:"type" json:"type"`
	Options  []SurveyOption
}

type SurveyOption struct {
	ID         int    `json:"option_id"`
	QuestionID int    `json:"question_id"`
	Text       string `form:"option_text" json:"option_text"`
}
