package handler

import (
	"financeapi/essentials/models"
	services "financeapi/essentials/services"

	"github.com/gin-gonic/gin"
)

func RegisterHandler(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u models.User
		if err := c.ShouldBindJSON(&u); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		createdUser, err := userService.CreateUser(u)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, createdUser)
	}
}
