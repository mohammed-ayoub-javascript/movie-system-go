package middleware

import (
	"backend/utils"
	"net/http"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc{
  return func(c *gin.Context){
	token , err := utils.GetAccessToken(c)

	if err != nil {
		c.JSON(http.StatusUnauthorized , gin.H{"error" : err.Error()})

		return
	}

	if token == "" {
		c.JSON(http.StatusUnauthorized , gin.H{"error" : "to token provided"})
		c.Abort()

		return
	}

	claims , err := utils.ValidateToken(token)

	if err != nil {
		c.JSON(http.StatusUnauthorized , gin.H{"error" : "invalid token"})

		c.Abort()

		return
	}

	c.Set("userId" , claims.UserId);
    c.Set("role" , claims.Role);
	c.Next()
  }
}