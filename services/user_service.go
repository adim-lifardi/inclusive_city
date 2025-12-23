package services

import (
	"database/sql"
	"errors"

	"github.com/gin-gonic/gin"
)

var DB *sql.DB

func InitializeDB(db *sql.DB) {
	DB = db
}

// Pastikan user_type sesuai dengan role yang diizinkan
func CheckUserType(c *gin.Context, role string) error {
	userType := c.GetString("user_type")
	if userType != role {
		return errors.New("Tidak dapat mengakses")
	}
	return nil
}

// Pastikan user hanya bisa akses resource miliknya sendiri
func MatchUserTypeToUid(c *gin.Context, userId string) error {
	userType := c.GetString("user_type")
	uid := c.GetString("user_id") // konsisten dengan middleware

	if userType == "USER" && uid != userId {
		return errors.New("Unauthorized to access this resource")
	}

	// Kalau role ADMIN, bisa akses semua
	if userType == "ADMIN" {
		return nil
	}

	// Default: unauthorized
	return errors.New("Tidak dapat mengakses")
}
