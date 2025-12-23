package routes

import (
	"inclusive_city/controllers"

	"github.com/gin-gonic/gin"
)

// Semua route citizen dashboard
func RegisterDashboardRoutes(r *gin.RouterGroup) {
	// Dashboard umum untuk citizen → /dashboard
	r.GET("/dashboard", controllers.RenderDashboard)

	// Endpoint data dashboard → /dashboard/data
	r.GET("/user/dashboard", controllers.UserDashboard)
}
