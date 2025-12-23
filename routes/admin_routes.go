package routes

import (
	"inclusive_city/controllers"

	"github.com/gin-gonic/gin"
)

// Semua route admin harus pakai *gin.RouterGroup
func RegisterAdminRoutes(admin *gin.RouterGroup) {
	// Dashboard admin → /admin/dashboard
	admin.GET("/dashboard", controllers.AdminDashboard)

	// Manajemen user → /admin/users
	// admin.GET("/users", controllers.GetAllUsers())
	admin.GET("/users/:id", controllers.GetUser())
	admin.GET("/users", controllers.AdminUsersIndex)
	admin.POST("/users", controllers.AdminCreateUser)
	admin.POST("/users/:id/update", controllers.AdminUpdateUser)
	admin.POST("/users/:id/delete", controllers.AdminDeleteUser)

	// Manajemen laporan → /admin/reports/:id
	admin.GET("/reports", controllers.AdminReportsIndex)
	admin.GET("/reports/:id", controllers.AdminReportDetail)
	admin.POST("/reports/:id/reply", controllers.AdminReplyReport)
	admin.POST("/reports/:id/status", controllers.UpdateReportStatus)
	admin.POST("/reports/:id/delete", controllers.DeleteReport)

	// Manajemen edukasi → /admin/educations/:id
	admin.DELETE("/educations/:id", controllers.DeleteEducation())
	admin.GET("/educations", controllers.AdminEducationsIndex)
	admin.POST("/educations", controllers.AdminCreateEducation)
	admin.POST("/educations/:id/update", controllers.AdminUpdateEducation)
	admin.POST("/educations/:id/delete", controllers.AdminDeleteEducation)

	admin.GET("/surveys", controllers.AdminSurveysIndex)
	admin.POST("/surveys", controllers.AdminCreateSurvey)
	admin.POST("/surveys/:id/update", controllers.AdminUpdateSurvey)
	admin.POST("/surveys/:id/delete", controllers.AdminDeleteSurvey)

	admin.POST("/surveys/:id/questions", controllers.AdminAddQuestion)
	admin.POST("/surveys/questions/:qid/update", controllers.AdminUpdateQuestion)
	admin.POST("/surveys/questions/:qid/delete", controllers.AdminDeleteQuestion)

	admin.POST("/surveys/questions/:qid/options", controllers.AdminAddOption)
	admin.POST("/surveys/options/:oid/update", controllers.AdminUpdateOption)

	// Manajemen indikator → /admin/indicators
	admin.POST("/indicators", controllers.CreateIndicator())
	admin.PUT("/indicators/:id", controllers.UpdateIndicator())
	admin.DELETE("/indicators/:id", controllers.DeleteIndicator())
}
