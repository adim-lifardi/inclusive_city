package routes

import (
	"inclusive_city/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterReportRoutes(r *gin.RouterGroup) {
	r.POST("/reports/submit", controllers.SubmitReport)
	r.GET("/reports/status/:id", controllers.GetReportStatus)
	r.GET("/user/reports", controllers.UserReports)
	r.GET("/reports/:id", controllers.ReportDetailUser)
	r.GET("/reports/new", controllers.NewReportForm)
	r.POST("/reports/:id/delete", controllers.DeleteReport)
}
