package controllers

import (
	"inclusive_city/database"
	"inclusive_city/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Dashboard survey user
func UserSurveyDashboard(c *gin.Context) {
	userID := c.GetInt("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User belum login"})
		return
	}

	if database.DB == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database belum terhubung"})
		return
	}

	rows, err := database.DB.Query(`SELECT survey_id, title, description FROM surveys ORDER BY survey_id DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var surveys []models.Survey
	for rows.Next() {
		var s models.Survey
		if err := rows.Scan(&s.ID, &s.Title, &s.Description); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		surveys = append(surveys, s)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "user_survey.html", gin.H{"surveys": surveys})
}

// Isi survey
func FillSurvey(c *gin.Context) {
	surveyID := c.Param("id")

	var s models.Survey
	row := database.DB.QueryRow(`SELECT survey_id, title, description FROM surveys WHERE survey_id=?`, surveyID)
	if err := row.Scan(&s.ID, &s.Title, &s.Description); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Survey tidak ditemukan"})
		return
	}

	qRows, err := database.DB.Query(`SELECT question_id, question_text, type FROM survey_questions WHERE survey_id=?`, surveyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer qRows.Close()

	for qRows.Next() {
		var q models.SurveyQuestion
		if err := qRows.Scan(&q.ID, &q.Text, &q.Type); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if q.Type == "choice" {
			oRows, err := database.DB.Query(`SELECT option_id, option_text FROM survey_options WHERE question_id=?`, q.ID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			for oRows.Next() {
				var o models.SurveyOption
				if err := oRows.Scan(&o.ID, &o.Text); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				q.Options = append(q.Options, o)
			}
			oRows.Close()
		}
		s.Questions = append(s.Questions, q)
	}
	if err := qRows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "fill_survey.html", gin.H{"survey": s})
}

// Submit jawaban
func SubmitSurveyResponse(c *gin.Context) {
	userID := c.GetInt("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User belum login"})
		return
	}

	surveyID := c.PostForm("survey_id")
	qRows, err := database.DB.Query(`SELECT question_id FROM survey_questions WHERE survey_id=?`, surveyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer qRows.Close()

	for qRows.Next() {
		var qid int
		if err := qRows.Scan(&qid); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		answer := c.PostForm("answer_" + strconv.Itoa(qid))
		comment := c.PostForm("comment_" + strconv.Itoa(qid))

		_, err := database.DB.Exec(`INSERT INTO survey_responses (survey_id, user_id, question_id, answer, comment, created_at)
                                    VALUES (?,?,?,?,?,?)`,
			surveyID, userID, qid, answer, comment, time.Now())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	if err := qRows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/user/survey/results")
}

// Lihat hasil survey
func UserSurveyResults(c *gin.Context) {
	userID := c.GetInt("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User belum login"})
		return
	}

	rows, err := database.DB.Query(`
        SELECT sr.response_id, s.title, q.question_text, sr.answer, sr.comment, sr.created_at
        FROM survey_responses sr
        JOIN surveys s ON sr.survey_id = s.survey_id
        JOIN survey_questions q ON sr.question_id = q.question_id
        WHERE sr.user_id=? ORDER BY sr.created_at DESC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type Result struct {
		ResponseID  int
		SurveyTitle string
		Question    string
		Answer      string
		Comment     string
		CreatedAt   string
	}

	var results []Result
	for rows.Next() {
		var r Result
		if err := rows.Scan(&r.ResponseID, &r.SurveyTitle, &r.Question, &r.Answer, &r.Comment, &r.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		results = append(results, r)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.HTML(http.StatusOK, "user_survey_results.html", gin.H{"results": results})
}

// Edit jawaban
func EditSurveyResponse(c *gin.Context) {
	id := c.Param("rid")
	row := database.DB.QueryRow(`
        SELECT sr.response_id, q.question_text, sr.answer, sr.comment
        FROM survey_responses sr
        JOIN survey_questions q ON sr.question_id = q.question_id
        WHERE sr.response_id=?`, id)

	type EditData struct {
		ResponseID int
		Question   string
		Answer     string
		Comment    string
	}
	var data EditData
	if err := row.Scan(&data.ResponseID, &data.Question, &data.Answer, &data.Comment); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Jawaban tidak ditemukan"})
		return
	}

	c.HTML(http.StatusOK, "edit_survey_response.html", gin.H{"data": data})
}

func UpdateSurveyResponse(c *gin.Context) {
	id := c.Param("rid")
	answer := c.PostForm("answer")
	comment := c.PostForm("comment")

	_, err := database.DB.Exec(`UPDATE survey_responses SET answer=?, comment=?, created_at=? WHERE response_id=?`,
		answer, comment, time.Now(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusFound, "/user/survey/results")
}

// Hapus jawaban
func DeleteSurveyResponse(c *gin.Context) {
	id := c.Param("rid")
	_, err := database.DB.Exec(`DELETE FROM survey_responses WHERE response_id=?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Redirect(http.StatusFound, "/user/survey/results")
}
