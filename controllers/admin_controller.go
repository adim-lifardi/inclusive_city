package controllers

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"inclusive_city/database"
	"inclusive_city/models"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Report struct {
	ReportID int
	Title    string
	Status   string
	Name     string
}

type SurveyStat struct {
	SurveyID int    `json:"survey_id"`
	Count    int    `json:"count"`
	Title    string `json:"title"`
}

type ChartData struct {
	Labels []string  `json:"labels"`
	Data   []float64 `json:"data"`
}

type ReportDetail struct {
	ReportID     int
	Title        string
	Description  string
	EvidencePath string
	EvidenceType string
	Status       string
	Name         string
	Replies      []Reply
}

type Reply struct {
	ReplyID   int
	AdminName string
	ReplyText string
	CreatedAt string
}

func AdminDashboard(c *gin.Context) {
	// Ambil detail laporan + nama user
	rows, err := database.DB.Query(`
        SELECT r.report_id, r.title, r.status, u.name
        FROM reports r
        JOIN users u ON r.user_id = u.user_id
    `)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var reports []models.Report
	for rows.Next() {
		var r models.Report
		if err := rows.Scan(&r.ReportID, &r.Title, &r.Status, &r.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		reports = append(reports, r)
	}

	// Statistik laporan per status
	rowsStat, err := database.DB.Query(`
        SELECT status, COUNT(*) AS count
        FROM reports
        GROUP BY status
    `)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rowsStat.Close()

	var reportChart models.ChartData
	for rowsStat.Next() {
		var status string
		var count int
		if err := rowsStat.Scan(&status, &count); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		reportChart.Labels = append(reportChart.Labels, status)
		reportChart.Data = append(reportChart.Data, float64(count))
	}

	var surveyStats []models.SurveyStat
	var surveyChart models.ChartData

	rows2, err := database.DB.Query(`
    SELECT s.survey_id, s.title, COUNT(sr.response_id) AS count
    FROM surveys s
    LEFT JOIN survey_responses sr ON s.survey_id = sr.survey_id
    GROUP BY s.survey_id, s.title
`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows2.Close()

	for rows2.Next() {
		var ss models.SurveyStat
		if err := rows2.Scan(&ss.SurveyID, &ss.Title, &ss.Count); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		surveyStats = append(surveyStats, ss)

		// Chart pakai judul survey sebagai label
		surveyChart.Labels = append(surveyChart.Labels, ss.Title)
		surveyChart.Data = append(surveyChart.Data, float64(ss.Count))
	}

	// Marshal ke JSON string untuk Chart.js
	reportJSON, _ := json.Marshal(reportChart)
	surveyJSON, _ := json.Marshal(surveyChart)

	c.HTML(http.StatusOK, "admin_dashboard.html", gin.H{
		"reports":           reports,
		"survey_stats":      surveyStats,
		"report_chart_json": template.JS(string(reportJSON)), // penting: tidak di-escape
		"survey_chart_json": template.JS(string(surveyJSON)),
	})
}

// Daftar semua laporan
func AdminReportsIndex(c *gin.Context) {
	rows, err := database.DB.Query(`
        SELECT r.report_id, r.title, r.status, u.name
        FROM reports r
        JOIN users u ON r.user_id = u.user_id
        ORDER BY r.report_id DESC
    `)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var reports []Report
	for rows.Next() {
		var r Report
		if err := rows.Scan(&r.ReportID, &r.Title, &r.Status, &r.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		reports = append(reports, r)
	}

	c.HTML(http.StatusOK, "admin_reports.html", gin.H{
		"reports": reports,
	})
}

func AdminReportDetail(c *gin.Context) {
	id := c.Param("id")

	var report ReportDetail
	err := database.DB.QueryRow(`
        SELECT r.report_id, r.title, r.status, r.description, r.evidence_path, u.name
        FROM reports r
        JOIN users u ON r.user_id = u.user_id
        WHERE r.report_id = ?`, id).
		Scan(&report.ReportID, &report.Title, &report.Status, &report.Description, &report.EvidencePath, &report.Name)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "report not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Tentukan tipe evidence berdasarkan ekstensi
	if strings.HasSuffix(report.EvidencePath, ".jpg") || strings.HasSuffix(report.EvidencePath, ".jpeg") ||
		strings.HasSuffix(report.EvidencePath, ".png") || strings.HasSuffix(report.EvidencePath, ".gif") {
		report.EvidenceType = "image"
	} else if strings.HasSuffix(report.EvidencePath, ".mp4") || strings.HasSuffix(report.EvidencePath, ".mov") ||
		strings.HasSuffix(report.EvidencePath, ".avi") {
		report.EvidenceType = "video"
	} else {
		report.EvidenceType = "other"
	}

	// Ambil balasan admin
	rows, err := database.DB.Query(`
        SELECT rr.reply_id, a.name, rr.reply_text, rr.created_at
        FROM report_replies rr
        JOIN users a ON rr.user_id = a.user_id
        WHERE rr.report_id = ?
        ORDER BY rr.created_at ASC`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var rep Reply
		var createdAt sql.NullTime
		if err := rows.Scan(&rep.ReplyID, &rep.AdminName, &rep.ReplyText, &createdAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if createdAt.Valid {
			rep.CreatedAt = createdAt.Time.Format("2006-01-02 15:04:05")
		}
		report.Replies = append(report.Replies, rep)
	}

	c.HTML(http.StatusOK, "admin_report_detail.html", gin.H{
		"report": report,
	})
}

// Update status laporan
func UpdateReportStatus(c *gin.Context) {
	id := c.Param("id")
	newStatus := c.PostForm("status")

	allowed := map[string]bool{"baru": true, "ditinjau": true, "selesai": true}
	if !allowed[newStatus] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	res, err := database.DB.Exec(`
        UPDATE reports SET status = ? WHERE report_id = ?`, newStatus, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
		return
	}
	if rowsAffected, _ := res.RowsAffected(); rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "report not found"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/reports")
}

// Hapus laporan
func DeleteReport(c *gin.Context) {
	id := c.Param("id")
	res, err := database.DB.Exec(`DELETE FROM reports WHERE report_id = ?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete report"})
		return
	}
	if rowsAffected, _ := res.RowsAffected(); rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "report not found"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/reports")
}

// Balasan admin
func AdminReplyReport(c *gin.Context) {
	reportID := c.Param("id")
	userID := c.GetInt("user_id") // ambil dari session login
	role := c.GetString("role")

	if role != "admin" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	replyText := strings.TrimSpace(c.PostForm("reply_text"))
	if replyText == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Reply text cannot be empty"})
		return
	}

	_, err := database.DB.Exec(`
        INSERT INTO report_replies (report_id, user_id, reply_text)
        VALUES (?, ?, ?)`, reportID, userID, replyText)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/admin/reports/"+reportID)
}
func CreateIndicator() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		_, err := database.DB.Exec("INSERT INTO accessibility_indicators (name, description) VALUES (?, ?)", body.Name, body.Description)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Indicator created"})
	}
}

func UpdateIndicator() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var body struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		_, err := database.DB.Exec("UPDATE accessibility_indicators SET name=?, description=? WHERE indicator_id=?", body.Name, body.Description, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Indicator updated"})
	}
}

func AdminUsersIndex(c *gin.Context) {
	rows, err := database.DB.Query(`SELECT user_id, name, email, role, created_at, updated_at FROM users ORDER BY user_id DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err == nil {
			users = append(users, u)
		}
	}

	c.HTML(http.StatusOK, "manajemen_anggota.html", gin.H{"users": users})
}

// Tambah anggota
func AdminCreateUser(c *gin.Context) {
	var u models.User
	if err := c.ShouldBind(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	_, err := database.DB.Exec(`INSERT INTO users (name,email,password,role,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		u.Name, u.Email, string(hash), u.Role, time.Now(), time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

// Update anggota
func AdminUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var u models.User
	if err := c.ShouldBind(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	_, err := database.DB.Exec(`UPDATE users SET name=?, role=?, updated_at=? WHERE user_id=?`,
		u.Name, u.Role, time.Now(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

// Hapus anggota
func AdminDeleteUser(c *gin.Context) {
	id := c.Param("id")
	_, err := database.DB.Exec(`DELETE FROM users WHERE user_id=?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

// List semua edukasi
func AdminEducationsIndex(c *gin.Context) {
	rows, err := database.DB.Query(`SELECT edu_id, title, content, media_type, media_path, created_at, updated_at FROM educations ORDER BY edu_id DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var educations []models.Education
	for rows.Next() {
		var e models.Education
		rows.Scan(&e.EduID, &e.Title, &e.Content, &e.MediaType, &e.MediaPath, &e.CreatedAt, &e.UpdatedAt)
		educations = append(educations, e)
	}

	c.HTML(http.StatusOK, "admin_educations.html", gin.H{"educations": educations})
}

// Tambah edukasi
func AdminCreateEducation(c *gin.Context) {
	var e models.Education
	if err := c.ShouldBind(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	// cek apakah ada file diupload
	file, err := c.FormFile("media_file")
	if err == nil {
		// simpan file ke folder uploads/
		savePath := "uploads/" + file.Filename
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
		// simpan path dengan prefix /uploads agar bisa diakses browser
		e.MediaPath = "/uploads/" + file.Filename
	}

	_, err = database.DB.Exec(`INSERT INTO educations (title, content, media_type, media_path, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		e.Title, e.Content, e.MediaType, e.MediaPath, time.Now(), time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/educations")
}

// Update edukasi
func AdminUpdateEducation(c *gin.Context) {
	id := c.Param("id")
	var e models.Education
	if err := c.ShouldBind(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	_, err := database.DB.Exec(`UPDATE educations SET title=?, content=?, media_type=?, media_path=?, updated_at=? WHERE edu_id=?`,
		e.Title, e.Content, e.MediaType, e.MediaPath, time.Now(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/educations")
}

// Hapus edukasi
func AdminDeleteEducation(c *gin.Context) {
	id := c.Param("id")
	_, err := database.DB.Exec(`DELETE FROM educations WHERE edu_id=?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/educations")
}

func AdminSurveysIndex(c *gin.Context) {
	rows, err := database.DB.Query(`SELECT survey_id, title, description, created_at, updated_at FROM surveys ORDER BY survey_id DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var surveys []models.Survey
	for rows.Next() {
		var s models.Survey
		rows.Scan(&s.ID, &s.Title, &s.Description, &s.CreatedAt, &s.UpdatedAt)

		// ambil pertanyaan
		qRows, _ := database.DB.Query(`SELECT question_id, question_text, type FROM survey_questions WHERE survey_id=?`, s.ID)
		for qRows.Next() {
			var q models.SurveyQuestion
			qRows.Scan(&q.ID, &q.Text, &q.Type)

			// ambil opsi jika tipe choice
			if q.Type == "choice" {
				oRows, _ := database.DB.Query(`SELECT option_id, option_text FROM survey_options WHERE question_id=?`, q.ID)
				for oRows.Next() {
					var o models.SurveyOption
					oRows.Scan(&o.ID, &o.Text)
					q.Options = append(q.Options, o)
				}
				oRows.Close()
			}
			s.Questions = append(s.Questions, q)
		}
		qRows.Close()

		surveys = append(surveys, s)
	}

	c.HTML(http.StatusOK, "admin_surveys.html", gin.H{"surveys": surveys})
}

// Tambah survey
func AdminCreateSurvey(c *gin.Context) {
	var s models.Survey
	c.ShouldBind(&s)
	_, err := database.DB.Exec(`INSERT INTO surveys (title, description, created_at, updated_at) VALUES (?,?,?,?)`,
		s.Title, s.Description, time.Now(), time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Update survey
func AdminUpdateSurvey(c *gin.Context) {
	id := c.Param("id")
	var s models.Survey
	c.ShouldBind(&s)
	_, err := database.DB.Exec(`UPDATE surveys SET title=?, description=?, updated_at=? WHERE survey_id=?`,
		s.Title, s.Description, time.Now(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Hapus survey
func AdminDeleteSurvey(c *gin.Context) {
	id := c.Param("id")
	_, err := database.DB.Exec(`DELETE FROM surveys WHERE survey_id=?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Tambah pertanyaan
func AdminAddQuestion(c *gin.Context) {
	surveyID := c.Param("id")
	var q models.SurveyQuestion
	c.ShouldBind(&q)
	_, err := database.DB.Exec(`INSERT INTO survey_questions (survey_id, question_text, type) VALUES (?,?,?)`,
		surveyID, q.Text, q.Type)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Update pertanyaan
func AdminUpdateQuestion(c *gin.Context) {
	id := c.Param("qid")
	var q models.SurveyQuestion
	c.ShouldBind(&q)
	_, err := database.DB.Exec(`UPDATE survey_questions SET question_text=?, type=? WHERE question_id=?`,
		q.Text, q.Type, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Hapus pertanyaan
func AdminDeleteQuestion(c *gin.Context) {
	id := c.Param("qid")
	_, err := database.DB.Exec(`DELETE FROM survey_questions WHERE question_id=?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Tambah opsi
func AdminAddOption(c *gin.Context) {
	qid := c.Param("qid")
	var o models.SurveyOption
	c.ShouldBind(&o)
	_, err := database.DB.Exec(`INSERT INTO survey_options (question_id, option_text) VALUES (?,?)`,
		qid, o.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Update opsi
func AdminUpdateOption(c *gin.Context) {
	id := c.Param("oid")
	var o models.SurveyOption
	c.ShouldBind(&o)
	_, err := database.DB.Exec(`UPDATE survey_options SET option_text=? WHERE option_id=?`,
		o.Text, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/admin/surveys")
}

// Hapus opsi
func AdminDeleteOption(c *gin.Context) {
	idStr := c.Param("oid")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid option ID"})
		return
	}

	_, err = database.DB.Exec(`DELETE FROM survey_options WHERE option_id=?`, id)
	if err != nil {
		log.Println("Delete option error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete option"})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin/surveys")
}

func DeleteIndicator() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		_, err := database.DB.Exec("DELETE FROM accessibility_indicators WHERE indicator_id=?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Indicator deleted"})
	}
}
