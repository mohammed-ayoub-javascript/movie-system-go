package routes

import (
	controllers "backend/controllers"
	"backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupProtectedRoutes(router *gin.Engine){
	router.Use(middleware.AuthMiddleware())
	router.GET("/movie/:imbd_id", controllers.GetMovie())
	router.POST("/movies", controllers.AddMovie())
}

