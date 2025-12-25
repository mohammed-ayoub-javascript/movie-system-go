package main

import (
	"backend/routes"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	routes.SetupProtectedRoutes(router)
	routes.SetupUnProtectedRoutes(router)

	if err := router.Run(":8080"); err != nil {
		fmt.Println("field to run server")
	}
}
