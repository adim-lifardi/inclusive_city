package controllers

import (
	"inclusive_city/database"
	"inclusive_city/models"
	"inclusive_city/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func RenderDashboard(c *gin.Context) {
	start := time.Now().AddDate(-1, 0, 0)
	end := time.Now()

	surveyStats, err := services.GetSurveyStats(start, end, "", "", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error: " + err.Error()})
		return
	}

	reportStats, err := services.GetReportStats(start, end, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error: " + err.Error()})
		return
	}

	recommendations := []string{}
	for _, s := range surveyStats {
		if s.AvgScore < 3 {
			recommendations = append(recommendations, "Survey "+strconv.Itoa(s.SurveyID)+": Perlu perbaikan signifikan.")
		} else if s.AvgScore < 4 {
			recommendations = append(recommendations, "Survey "+strconv.Itoa(s.SurveyID)+": Ada aspek yang bisa ditingkatkan.")
		} else {
			recommendations = append(recommendations, "Survey "+strconv.Itoa(s.SurveyID)+": Sudah cukup baik.")
		}
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":           "Dashboard Aksesibilitas",
		"surveyStatsJSON": surveyStats,
		"reportStatsJSON": reportStats,
		"recommendations": recommendations,
	})
}

func UserDashboard(c *gin.Context) {
	userID := c.GetInt("user_id") // ambil dari session/login

	// Ambil survey
	rows, err := database.DB.Query(`SELECT survey_id, title, description FROM surveys ORDER BY survey_id DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var surveys []models.Survey
	for rows.Next() {
		var s models.Survey
		rows.Scan(&s.ID, &s.Title, &s.Description)
		surveys = append(surveys, s)
	}

	// Ambil laporan user
	reportRows, _ := database.DB.Query(`SELECT report_id, title, status FROM reports WHERE user_id=?`, userID)
	var reports []models.Report
	for reportRows.Next() {
		var r models.Report
		reportRows.Scan(&r.ReportID, &r.Title, &r.Status)
		reports = append(reports, r)
	}
	reportRows.Close()

	c.HTML(http.StatusOK, "user_dashboard.html", gin.H{
		"surveys": surveys,
		"reports": reports,
	})
}
