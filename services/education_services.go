package services

import (
	"inclusive_city/database"
	"inclusive_city/models"
)

func CreateEducation(e models.Education) error {
	query := "INSERT INTO educations (title, content, media_type, media_path) VALUES (?, ?, ?, ?)"
	_, err := database.DB.Exec(query, e.Title, e.Content, e.MediaType, e.MediaPath)
	return err
}

func GetAllEducations() ([]models.Education, error) {
	rows, err := database.DB.Query("SELECT edu_id, title, content, media_type, media_path, created_at, updated_at FROM educations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Education
	for rows.Next() {
		var e models.Education
		if err := rows.Scan(&e.EduID, &e.Title, &e.Content, &e.MediaType, &e.MediaPath, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

func GetEducationByID(id int) (*models.Education, error) {
	row := database.DB.QueryRow("SELECT edu_id, title, content, media_type, media_path, created_at, updated_at FROM educations WHERE edu_id = ?", id)
	var e models.Education
	if err := row.Scan(&e.EduID, &e.Title, &e.Content, &e.MediaType, &e.MediaPath, &e.CreatedAt, &e.UpdatedAt); err != nil {
		return nil, err
	}
	return &e, nil
}

func UpdateEducation(e models.Education) error {
	query := "UPDATE educations SET title=?, content=?, media_type=?, media_path=? WHERE edu_id=?"
	_, err := database.DB.Exec(query, e.Title, e.Content, e.MediaType, e.MediaPath, e.EduID)
	return err
}

func DeleteEducation(id int) error {
	_, err := database.DB.Exec("DELETE FROM educations WHERE edu_id=?", id)
	return err
}
