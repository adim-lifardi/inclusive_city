package routes

import (
	"inclusive_city/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterEducationRoutes(r *gin.RouterGroup) {
	// Public access (no login)
	r.GET("/educations", controllers.EducationList)
	r.GET("/educations/:id", controllers.GetEducationDetail)

}
