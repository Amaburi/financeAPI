package handler

import (
	"financeapi/essentials/models"
	"financeapi/essentials/services"
	"financeapi/essentials/utils"

	"github.com/gin-gonic/gin"
)

func RegisterHandler(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u models.User
		if err := c.ShouldBindJSON(&u); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request format"})
			return
		}

		// Sanitize inputs
		u.Username = utils.SanitizeInput(u.Username)
		u.Email = utils.SanitizeInput(u.Email)

		// Validate username
		valid, msg := utils.ValidateUsername(u.Username)
		if !valid {
			c.JSON(400, gin.H{"error": msg})
			return
		}

		// Validate email format
		if !utils.ValidateEmail(u.Email) {
			c.JSON(400, gin.H{"error": "Invalid email format"})
			return
		}

		// Validate password strength
		valid, msg = utils.ValidatePasswordStrength(u.Password)
		if !valid {
			c.JSON(400, gin.H{"error": msg})
			return
		}

		createdUser, err := userService.CreateUser(u)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, gin.H{
			"message":  "User registered successfully",
			"user_id":  createdUser.ID.Hex(),
			"username": createdUser.Username,
		})
	}
}
