package routes

import (
	controllers "backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupUnProtectedRoutes(router *gin.Engine) {
	router.GET("/movies", controllers.GetMovies())
	router.POST("/auth/register", controllers.RegisterUser())
	router.POST("/auth/login", controllers.LoginUser())
}
