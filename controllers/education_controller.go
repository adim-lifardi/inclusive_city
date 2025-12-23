package controllers

import (
	"database/sql"
	"inclusive_city/database"
	"inclusive_city/models"
	"inclusive_city/services"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func CreateEducation(c *gin.Context) {
	title := c.PostForm("title")
	content := c.PostForm("content")
	mediaType := c.PostForm("media_type") // "article", "image", "video"

	var mediaPath string
	file, err := c.FormFile("media")
	if err == nil {
		// Validasi tipe file sesuai media_type
		ext := strings.ToLower(filepath.Ext(file.Filename))
		allowedImage := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true}
		allowedVideo := map[string]bool{".mp4": true, ".mov": true, ".avi": true}

		if mediaType == "image" && !allowedImage[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File type not allowed for image"})
			return
		}
		if mediaType == "video" && !allowedVideo[ext] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File type not allowed for video"})
			return
		}

		savePath := filepath.Join("uploads", file.Filename)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
			return
		}
		mediaPath = savePath
	}

	edu := models.Education{
		Title:     title,
		Content:   content,
		MediaType: mediaType,
		MediaPath: mediaPath,
	}

	if err := services.CreateEducation(edu); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Education content created", "file": mediaPath})
}

func GetEducations(c *gin.Context) {
	list, err := services.GetAllEducations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}
	// akses tanpa login → langsung tampilkan
	c.HTML(http.StatusOK, "education_list.html", gin.H{"educations": list})
}

func GetEducationDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)
	e, err := services.GetEducationByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	// Tentukan asal halaman
	backURL := c.Query("from") // misalnya ?from=/educations atau ?from=/educations?q=xxx
	if backURL == "" {
		// fallback ke referer atau default
		backURL = c.Request.Referer()
		if backURL == "" {
			backURL = "/educations"
		}
	}

	c.HTML(http.StatusOK, "education_detail.html", gin.H{
		"education": e,
		"backURL":   backURL,
	})
}

func UpdateEducation(c *gin.Context) {
	var e models.Education
	if err := c.ShouldBindJSON(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := services.UpdateEducation(e); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Education content updated"})
}

func DeleteEducation() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		_, err := database.DB.Exec("DELETE FROM educations WHERE edu_id=?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Education deleted"})
	}
}

func EducationList(c *gin.Context) {
	query := c.Query("q") // ambil kata kunci dari search bar

	var rows *sql.Rows
	var err error

	if query != "" {
		// filter berdasarkan judul atau isi konten
		rows, err = database.DB.Query(`
            SELECT edu_id, title, content, media_type, media_path
            FROM educations
            WHERE title LIKE ? OR content LIKE ?
            ORDER BY edu_id DESC`, "%"+query+"%", "%"+query+"%")
	} else {
		rows, err = database.DB.Query(`
            SELECT edu_id, title, content, media_type, media_path
            FROM educations
            ORDER BY edu_id DESC`)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var educations []models.Education
	for rows.Next() {
		var e models.Education
		if err := rows.Scan(&e.EduID, &e.Title, &e.Content, &e.MediaType, &e.MediaPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		educations = append(educations, e)
	}

	if query != "" {
		c.HTML(http.StatusOK, "education_list.html", gin.H{
			"educations": educations,
			"query":      query,
		})
	} else {
		c.HTML(http.StatusOK, "user_educations.html", gin.H{
			"educations": educations,
		})
	}
}
