package controllers

import (
	"database/sql"
	"inclusive_city/database"
	"inclusive_city/models"
	"log"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// func verifyPassword(hashedPwd, plainPwd string) bool {
// 	return bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(plainPwd)) == nil
// }

func Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.ShouldBind(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Check email already exists
		var count int
		err := database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", user.Email).Scan(&count)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if count > 0 {
			c.HTML(http.StatusOK, "register.html", gin.H{
				"error": "Email sudah terdaftar",
			})
			return
		}

		// Hash password
		hashedPass, err := hashPassword(user.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed hashing password"})
			return
		}
		user.Password = hashedPass

		// Default role citizen jika kosong
		if user.Role == "" {
			user.Role = "user"
		}

		// Insert user
		res, err := database.DB.Exec(`
			INSERT INTO users (name, email, password, role, created_at, updated_at)
			VALUES (?, ?, ?, ?, NOW(), NOW())
		`, user.Name, user.Email, user.Password, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create new user"})
			return
		}

		id, _ := res.LastInsertId()
		user.ID = int(id)
		c.Redirect(http.StatusSeeOther, "/login")

	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		// ✅ Binding JSON dari frontend
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
			return
		}

		var dbUser models.User
		err := database.DB.QueryRow(`
            SELECT user_id, name, email, password, role
            FROM users
            WHERE email = ?
        `, input.Email).Scan(&dbUser.ID, &dbUser.Name, &dbUser.Email, &dbUser.Password, &dbUser.Role)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Email tidak ditemukan"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// ✅ Verifikasi password hash
		if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(input.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Password salah"})
			return
		}

		// Set session
		session := sessions.Default(c)
		session.Set("user_id", dbUser.ID)
		session.Set("role", dbUser.Role)
		session.Save()

		// ✅ Balas JSON agar frontend bisa redirect sesuai role
		c.JSON(http.StatusOK, gin.H{
			"message": "Login success",
			"role":    dbUser.Role,
		})
	}
}

func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		session.Clear()
		session.Save()

		c.Redirect(http.StatusFound, "/")
	}
}

func GetAllUsers() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		role := session.Get("role")
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
			return
		}

		rows, err := database.DB.Query(`
			SELECT user_id, name, email, role, created_at
			FROM users
		`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		defer rows.Close()

		var users []models.User
		for rows.Next() {
			var u models.User
			if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
				return
			}
			users = append(users, u)
		}

		c.JSON(http.StatusOK, users)
	}
}

func GetUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var user models.User
		err := database.DB.QueryRow(`
			SELECT user_id, name, email, role, created_at
			FROM users WHERE user_id = ?
		`, id).Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.CreatedAt)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		if err != nil {
			log.Println("GetUser DB error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}

func SeedAdmin() {
	email := "admin@example.com"
	password := "supersecret"

	// cek apakah admin sudah ada
	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&count)
	if err != nil {
		log.Fatal("Database error:", err)
	}
	if count > 0 {
		log.Println("Admin account already exists")
		return
	}

	// hash password
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	// insert admin
	_, err = database.DB.Exec(`
        INSERT INTO users (name, email, password, role, created_at, updated_at)
        VALUES (?, ?, ?, ?, NOW(), NOW())
    `, "Super Admin", email, string(hashedPass), "admin")
	if err != nil {
		log.Fatal("Failed to insert admin:", err)
	}

	log.Println("Admin account created successfully")
}
