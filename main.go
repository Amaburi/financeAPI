package main

import (
	authh "financeapi/essentials/auth"
	config "financeapi/essentials/config"
	handler "financeapi/essentials/handler"
	"financeapi/essentials/middleware"
	services "financeapi/essentials/services"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	client := config.ConnectDB()

	txService := services.NewTransactionService(client, "mydb")
	userService := services.NewUserService(client, "mydb")
	chatbotService := services.NewChatService(client, "mydb", txService)

	auth := router.Group("/auth")
	{
		auth.POST("/login", middleware.RateLimitMiddleware(), handler.LoginHandler(userService))
		auth.POST("/register", middleware.RateLimitMiddleware(), handler.RegisterHandler(userService))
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

	// Chatbot routes
	chatbotProtected := router.Group("/chatbot", authh.AuthMiddleware())
	{
		chatbotProtected.POST("/message", handler.NewChatbotHandler(chatbotService).ProcessMessage())
		chatbotProtected.GET("/history", handler.NewChatbotHandler(chatbotService).GetChatHistory())
		chatbotProtected.GET("/summary", handler.NewChatbotHandler(chatbotService).GetFinancialSummary())
		chatbotProtected.GET("/ask", handler.NewChatbotHandler(chatbotService).QuickAsk())
		chatbotProtected.DELETE("/clear", handler.NewChatbotHandler(chatbotService).ClearConversation())
	}

	// Savings Goal routes
	savingsProtected := router.Group("/savings_goal", authh.AuthMiddleware())
	{
		savingsProtected.POST("/", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).CreateSavingsGoal())
		savingsProtected.GET("/", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).GetUserSavingsGoals())
		savingsProtected.GET("/summary", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).GetSavingsSummary())
		savingsProtected.GET("/:id", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).GetSavingsGoal())
		savingsProtected.PATCH("/:id", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).UpdateSavingsGoal())
		savingsProtected.POST("/:id/contribute", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).AddContribution())
		savingsProtected.GET("/:id/contributions", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).GetContributions())
		savingsProtected.DELETE("/:id", handler.NewSavingsGoalHandler(services.NewSavingsGoalService(client, "mydb")).DeleteSavingsGoal())
	}

	router.Run()
}
