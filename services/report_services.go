package services

import (
	"inclusive_city/database"
	"inclusive_city/models"
)

// Payload untuk submit laporan
type ReportPayload struct {
	UserID       int    `json:"user_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	Location     string `json:"location"`
	EvidencePath string `json:"evidence_path"`
}

// Simpan laporan baru
func SaveReportWithEvidence(p ReportPayload, evidencePath string) error {
	query := "INSERT INTO reports (user_id, title, description, category, location, status) VALUES (?, ?, ?, ?, ?, 'baru')"
	_, err := database.DB.Exec(query, p.UserID, p.Title, p.Description, p.Category, p.Location)
	if err != nil {
		return err
	}

	// optional: update evidence_path jika kamu tambahkan kolom di tabel
	if evidencePath != "" {
		_, err := database.DB.Exec("UPDATE reports SET evidence_path=? WHERE user_id=? AND title=? ORDER BY report_id DESC LIMIT 1",
			evidencePath, p.UserID, p.Title)
		if err != nil {
			return err
		}
	}
	return nil
}

// Ambil status laporan berdasarkan report_id

func GetReportStatus(reportID int) (*models.Report, error) {
	query := "SELECT report_id, user_id, title, description, category, status, location, evidence_path, created_at FROM reports WHERE report_id = ?"
	row := database.DB.QueryRow(query, reportID)

	var r models.Report
	if err := row.Scan(&r.ReportID, &r.UserID, &r.Title, &r.Description, &r.Category, &r.Status, &r.Location, &r.EvidencePath, &r.CreatedAt); err != nil {
		return nil, err
	}
	return &r, nil
}
