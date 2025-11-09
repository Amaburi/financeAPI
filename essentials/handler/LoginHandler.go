package handler

import (
	"context"
	auth "financeapi/essentials/auth"
	config "financeapi/essentials/config"
	"financeapi/essentials/models"
	services "financeapi/essentials/services"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func LoginHandler(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u models.User
		if err := c.ShouldBindJSON(&u); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		user, err := userService.LoginUser(u.Email, u.Password)
		if err != nil {
			c.JSON(401, gin.H{"error": "invalid credentials"})
			return
		}

		tokenString, jti, err := auth.CreateToken(user.ID.Hex(), user.Username)
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to create token"})
			return
		}
		collection := config.GetCollection(config.DB, "active_tokens")
		_, err = collection.InsertOne(context.TODO(), bson.M{
			"jti":       jti,
			"user_id":   user.ID.Hex(),
			"username":  user.Username,
			"expiresAt": time.Now().Add(24 * time.Hour),
		})
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to save token"})
			return
		}
		c.JSON(200, gin.H{"token": tokenString})
	}
}

func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	tokenString := r.Header.Get("Authorization")
	if tokenString == "" {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "Missing authorization header")
		return
	}
	tokenString = tokenString[len("Bearer "):]

	err := auth.VerifyToken(tokenString)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "Invalid token")
		return
	}

	fmt.Fprint(w, "Welcome to the the protected area")

}
