package main

import (
	authh "financeapi/essentials/auth"
	config "financeapi/essentials/config"
	handler "financeapi/essentials/handler"
	services "financeapi/essentials/services"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	client := config.ConnectDB()

	txService := services.NewTransactionService(client, "mydb")
	userService := services.NewUserService(client, "mydb")

	auth := router.Group("/auth")
	{
		auth.POST("/login", handler.LoginHandler(userService))
		auth.POST("/register", handler.RegisterHandler(userService))
	}
	authProtected := router.Group("/auth", authh.AuthMiddleware())
	{
		authProtected.POST("/logout", handler.LogoutHandler())
	}
	profileProtected := router.Group("/profile", authh.AuthMiddleware())
	{
		profileProtected.GET("/", handler.ProfileHandler(userService))
	}
	transactionProtected := router.Group("/transaction", authh.AuthMiddleware())
	{
		transactionProtected.POST("/new", handler.CreateTransactionHandler(txService))
		transactionProtected.DELETE("/delete/:id", handler.DeleteTransactionHandler(txService))
		transactionProtected.GET("/", handler.GetAllTransaction(txService))
		transactionProtected.PATCH("/update/:id", handler.UpdateTransactionHandler(txService))
		transactionProtected.GET("/filter", handler.FilterByCategoryHandler(txService))
		transactionProtected.GET("/getMonthly", handler.GetMonthlyHandler(txService))
		transactionProtected.GET("/getReport", handler.GetReportHandler(txService))
	}

	router.Run()
}
