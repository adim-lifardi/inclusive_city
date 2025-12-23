package main

import (
	"log"
	"net/http"
	"os"
	"text/template"

	"inclusive_city/controllers"
	"inclusive_city/database"
	"inclusive_city/middleware"
	"inclusive_city/routes"
	"inclusive_city/services"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file (kalau ada)
	if err := godotenv.Load(); err != nil {
		log.Println("Tidak menemukan file .env, pakai environment system")
	}

	// Koneksi ke database
	if err := database.Connect(); err != nil {
		log.Fatal("Gagal koneksi ke database:", err)
	}
	controllers.SeedAdmin()
	// Setup Gin
	router := gin.Default()

	secret := os.Getenv("SESSION_SECRET")
	store := cookie.NewStore([]byte(secret))
	router.Use(sessions.Sessions("mysession", store))

	router.Static("/uploads", "./uploads")

	router.Use(func(c *gin.Context) {
		if c.Request.Method == http.MethodPost {
			method := c.PostForm("_method")
			if method != "" {
				c.Request.Method = method
			}
		}
		c.Next()
	})

	router.SetFuncMap(template.FuncMap{
		"sub1": func(x int) int { return x - 1 },
	})

	router.LoadHTMLGlob("templates/*.html")
	// Inisialisasi DB di service
	services.InitializeDB(database.DB)

	// Register routes
	routes.UserRoutes(router)
	routes.RegisterIndexRoutes(router)

	auth := router.Group("/")
	auth.Use(middleware.AuthRequired())
	{
		routes.RegisterSurveyRoutes(auth)
		routes.RegisterReportRoutes(auth)
		routes.RegisterDashboardRoutes(auth)
		routes.RegisterEducationRoutes(auth)
	}

	admin := router.Group("/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminOnly())
	{
		routes.RegisterAdminRoutes(admin)
	}

	// Jalankan server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Server running on port", port)
	router.SetTrustedProxies(nil)
	router.Run(":" + port)
}
