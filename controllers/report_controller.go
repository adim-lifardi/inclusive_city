package controllers

import (
	"database/sql"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"inclusive_city/database"
	"inclusive_city/models"
	"inclusive_city/services"

	"github.com/gin-gonic/gin"
)

func SubmitReport(c *gin.Context) {
	userID := c.GetInt("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not logged in"})
		return
	}

	// Ambil payload dari form
	payload := services.ReportPayload{
		UserID:      userID,
		Title:       strings.TrimSpace(c.PostForm("title")),
		Description: strings.TrimSpace(c.PostForm("description")),
		Category:    strings.TrimSpace(c.PostForm("category")),
		Location:    strings.TrimSpace(c.PostForm("location")),
	}

	// Validasi input minimal
	if payload.Title == "" || payload.Description == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title and description are required"})
		return
	}

	// Proses file upload (opsional)
	var evidencePath string
	if file, err := c.FormFile("evidence"); err == nil {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		allowed := map[string]bool{
			".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
			".mp4": true, ".mov": true, ".avi": true,
		}

		if !allowed[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File type not allowed"})
			return
		}

		savePath := filepath.Join("uploads", file.Filename)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
			return
		}
		evidencePath = file.Filename
	}

	// Simpan ke database
	if err := services.SaveReportWithEvidence(payload, evidencePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error: " + err.Error()})
		return
	}

	// Redirect ke halaman laporan user
	c.Redirect(http.StatusFound, "/user/reports")
}

func GetReportStatus(c *gin.Context) {
	idStr := c.Param("id")
	reportID, _ := strconv.Atoi(idStr)

	report, err := services.GetReportStatus(reportID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"report_id":  report.ReportID,
		"title":      report.Title,
		"status":     report.Status,
		"location":   report.Location,
		"created_at": report.CreatedAt,
	})
}

func UserReports(c *gin.Context) {
	userID := c.GetInt("user_id")
	rows, err := database.DB.Query(`SELECT report_id, title, status, created_at FROM reports WHERE user_id=? ORDER BY created_at DESC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var reports []models.Report
	for rows.Next() {
		var r models.Report
		rows.Scan(&r.ReportID, &r.Title, &r.Status, &r.CreatedAt)
		reports = append(reports, r)
	}

	c.HTML(http.StatusOK, "user_reports.html", gin.H{"reports": reports})
}

func ReportDetailUser(c *gin.Context) {
	reportID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	var rd ReportDetail
	// Ambil data laporan
	row := database.DB.QueryRow(`
        SELECT report_id, title, status, description
        FROM reports WHERE report_id=?`, reportID)
	if err := row.Scan(&rd.ReportID, &rd.Title, &rd.Status, &rd.Description); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Report tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Ambil semua balasan admin dari tabel replies
	rows, err := database.DB.Query(`
        SELECT reply_id, reply_text, created_at
        FROM report_replies WHERE report_id=? ORDER BY created_at ASC`, reportID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var r Reply
		if err := rows.Scan(&r.ReplyID, &r.ReplyText, &r.CreatedAt); err == nil {
			rd.Replies = append(rd.Replies, r)
		}
	}

	c.HTML(http.StatusOK, "report_detail.html", gin.H{"report": rd})
}
func NewReportForm(c *gin.Context) {
	c.HTML(http.StatusOK, "report_new.html", gin.H{})
}
