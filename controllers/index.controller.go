package controllers

import (
	"inclusive_city/database"
	"inclusive_city/models"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func IndexPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		isLoggedIn := session.Get("user_id") != nil

		// ambil edukasi untuk ditampilkan
		rows, _ := database.DB.Query("SELECT edu_id, title, content, media_type, media_path FROM educations")
		var educations []models.Education
		for rows.Next() {
			var e models.Education
			rows.Scan(&e.EduID, &e.Title, &e.Content, &e.MediaType, &e.MediaPath)
			educations = append(educations, e)
		}

		c.HTML(http.StatusOK, "index.html", gin.H{
			"educations": educations,
			"isLoggedIn": isLoggedIn,
		})
	}
}
