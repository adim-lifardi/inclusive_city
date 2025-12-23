package services

import (
	"inclusive_city/database"
	"time"
)

type SurveyStat struct {
	SurveyID int     `json:"survey_id"`
	AvgScore float64 `json:"avg_score"`
	Count    int     `json:"count"`
}

type ReportStat struct {
	Status string `json:"status"`
	Total  int    `json:"total"`
}

// Ambil ringkasan survey dengan filter
func GetSurveyStats(start, end time.Time, category, appID, disability string) ([]SurveyStat, error) {
	query := `
        SELECT survey_id, AVG(CAST(answer AS DECIMAL)) AS avg_score, COUNT(*) AS total
        FROM survey_responses
        WHERE created_at BETWEEN ? AND ?`
	args := []interface{}{start, end}

	if category != "" {
		query += " AND category = ?"
		args = append(args, category)
	}
	if appID != "" {
		query += " AND survey_id = ?"
		args = append(args, appID)
	}
	if disability != "" {
		query += " AND disability_type = ?"
		args = append(args, disability)
	}

	query += " GROUP BY survey_id"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return []SurveyStat{}, err
	}
	defer rows.Close()

	stats := []SurveyStat{}
	for rows.Next() {
		var s SurveyStat
		if err := rows.Scan(&s.SurveyID, &s.AvgScore, &s.Count); err != nil {
			return []SurveyStat{}, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}

// Ambil ringkasan laporan dengan filter
func GetReportStats(start, end time.Time, category string) ([]ReportStat, error) {
	query := `SELECT status, COUNT(*) FROM reports WHERE created_at BETWEEN ? AND ?`
	args := []interface{}{start, end}

	if category != "" {
		query += " AND category = ?"
		args = append(args, category)
	}

	query += " GROUP BY status"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return []ReportStat{}, err
	}
	defer rows.Close()

	stats := []ReportStat{}
	for rows.Next() {
		var r ReportStat
		if err := rows.Scan(&r.Status, &r.Total); err != nil {
			return []ReportStat{}, err
		}
		stats = append(stats, r)
	}
	return stats, nil
}
