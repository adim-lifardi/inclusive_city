package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Wajib login
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")
		role := session.Get("role")

		if userID == nil || role == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// simpan ke context agar bisa dipakai di handler
		c.Set("user_id", userID)
		c.Set("role", role)

		c.Next()
	}
}

// Wajib login + role admin
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "admin" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func DashboardRedirect(c *gin.Context) {
	role := c.GetString("role") // ambil dari session/login

	switch role {
	case "admin":
		c.Redirect(http.StatusFound, "/admin/dashboard")
	case "user":
		c.Redirect(http.StatusFound, "/user/dashboard")
	default:
		c.Redirect(http.StatusFound, "/dashboard") // fallback umum
	}
}
