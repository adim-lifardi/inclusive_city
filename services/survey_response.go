package services

import (
	"database/sql"
	"errors"
	"fmt"

	"inclusive_city/database"
	"inclusive_city/models"
)

// Payload for submission
type SurveyPayload struct {
	// If you use JWT later, you can omit UserID here and fill it from claims
	UserID   int    `json:"user_id"`
	SurveyID int    `json:"survey_id"`
	Answer   string `json:"answer"`
	Comment  string `json:"comment"`
}

// Validate basic rules (you can expand as needed)
func validatePayload(p SurveyPayload) error {
	if p.UserID <= 0 {
		return errors.New("user_id is required")
	}
	if p.SurveyID <= 0 {
		return errors.New("survey_id is required")
	}
	if len(p.Answer) == 0 {
		return errors.New("answer cannot be empty")
	}
	return nil
}

// Save a single response
func SaveSurveyResponse(p SurveyPayload) error {
	if err := validatePayload(p); err != nil {
		return err
	}

	query := `
		INSERT INTO survey_responses (user_id, survey_id, answer, comment)
		VALUES (?, ?, ?, ?)
	`
	_, err := database.DB.Exec(query, p.UserID, p.SurveyID, p.Answer, p.Comment)
	if err != nil {
		return fmt.Errorf("insert survey_response error: %w", err)
	}
	return nil
}

// Get responses for a given user
func GetUserSurveyResponses(userID int) ([]models.SurveyResponse, error) {
	query := `
		SELECT response_id, user_id, survey_id, answer, comment, created_at
		FROM survey_responses
		WHERE user_id = ?
		ORDER BY created_at DESC
	`
	rows, err := database.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("query responses error: %w", err)
	}
	defer rows.Close()

	var list []models.SurveyResponse
	for rows.Next() {
		var r models.SurveyResponse
		if err := rows.Scan(&r.ResponseID, &r.UserID, &r.SurveyID, &r.Answer, &r.Comment, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan response error: %w", err)
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return list, nil
}

// Compute total score (if answers are numeric-like strings such as "1".."5")
func ComputeAccessibilityScore(responses []models.SurveyResponse) (float64, int) {
	var sum float64
	var count int

	for _, r := range responses {
		// try to parse numeric answer
		var v float64
		if _, err := fmt.Sscanf(r.Answer, "%f", &v); err == nil {
			sum += v
			count++
		}
	}

	if count == 0 {
		return 0, 0
	}
	return sum / float64(count), count
}

// Get responses filtered by survey_id (optional)
func GetUserSurveyResponsesBySurvey(userID, surveyID int) ([]models.SurveyResponse, error) {
	query := `
		SELECT response_id, user_id, survey_id, answer, comment, created_at
		FROM survey_responses
		WHERE user_id = ? AND survey_id = ?
		ORDER BY created_at DESC
	`
	rows, err := database.DB.Query(query, userID, surveyID)
	if err != nil {
		return nil, fmt.Errorf("query responses error: %w", err)
	}
	defer rows.Close()

	var list []models.SurveyResponse
	for rows.Next() {
		var r models.SurveyResponse
		if err := rows.Scan(&r.ResponseID, &r.UserID, &r.SurveyID, &r.Answer, &r.Comment, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan response error: %w", err)
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return list, nil
}

// Helper to fetch a single response (optional)
func GetResponseByID(id int) (*models.SurveyResponse, error) {
	query := `
		SELECT response_id, user_id, survey_id, answer, comment, created_at
		FROM survey_responses
		WHERE response_id = ?
		LIMIT 1
	`
	row := database.DB.QueryRow(query, id)
	var r models.SurveyResponse
	if err := row.Scan(&r.ResponseID, &r.UserID, &r.SurveyID, &r.Answer, &r.Comment, &r.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan response error: %w", err)
	}
	return &r, nil
}
