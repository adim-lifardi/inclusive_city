package routes

import (
	"inclusive_city/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterSurveyRoutes(r *gin.RouterGroup) {
	r.GET("/user/survey/dashboard", controllers.UserSurveyDashboard)
	r.GET("/survey/:id/fill", controllers.FillSurvey)
	r.POST("/survey/submit", controllers.SubmitSurveyResponse)
	r.GET("/user/survey/results", controllers.UserSurveyResults)
	r.GET("/survey/response/:rid/edit", controllers.EditSurveyResponse)
	r.POST("/survey/response/:rid/update", controllers.UpdateSurveyResponse)
	r.POST("/survey/response/:rid/delete", controllers.DeleteSurveyResponse)
}
