package routes

import (
	"inclusive_city/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterIndexRoutes(r *gin.Engine) {
	r.GET("/", controllers.IndexPage())
}
