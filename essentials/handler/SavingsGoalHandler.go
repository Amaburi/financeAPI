package handler

import (
	"time"

	"financeapi/essentials/models"
	"financeapi/essentials/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SavingsGoalHandler struct {
	service *services.SavingsGoalService
}

func NewSavingsGoalHandler(service *services.SavingsGoalService) *SavingsGoalHandler {
	return &SavingsGoalHandler{service: service}
}

// CreateSavingsGoal handles POST /savings_goal
func (h *SavingsGoalHandler) CreateSavingsGoal() gin.HandlerFunc {
	return func(c *gin.Context) {
		var goal models.SavingsGoal
		if err := c.ShouldBindJSON(&goal); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request format"})
			return
		}

		userID, _ := c.Get("user_id")
		goal.UserID = userID.(primitive.ObjectID)

		createdGoal, err := h.service.CreateSavingsGoal(goal)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, createdGoal)
	}
}

// GetSavingsGoal handles GET /savings_goal/:id
func (h *SavingsGoalHandler) GetSavingsGoal() gin.HandlerFunc {
	return func(c *gin.Context) {
		goalID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid goal ID"})
			return
		}

		userID, _ := c.Get("user_id")
		goal, err := h.service.GetSavingsGoal(goalID, userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(404, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"goal":           goal,
			"progress":       goal.CalculateProgress(),
			"monthly_needed": goal.CalculateMonthlyNeeded(),
			"on_track":       goal.IsOnTrack(),
		})
	}
}

// GetUserSavingsGoals handles GET /savings_goal
func (h *SavingsGoalHandler) GetUserSavingsGoals() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		goals, err := h.service.GetUserSavingsGoals(userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		// Add progress to each goal
		goalsWithProgress := make([]gin.H, len(goals))
		for i, goal := range goals {
			goalsWithProgress[i] = gin.H{
				"goal":           goal,
				"progress":       goal.CalculateProgress(),
				"monthly_needed": goal.CalculateMonthlyNeeded(),
				"on_track":       goal.IsOnTrack(),
			}
		}

		c.JSON(200, goalsWithProgress)
	}
}

// UpdateSavingsGoal handles PATCH /savings_goal/:id
func (h *SavingsGoalHandler) UpdateSavingsGoal() gin.HandlerFunc {
	return func(c *gin.Context) {
		goalID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid goal ID"})
			return
		}

		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request format"})
			return
		}

		userID, _ := c.Get("user_id")
		goal, err := h.service.UpdateSavingsGoal(goalID, userID.(primitive.ObjectID), updates)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, goal)
	}
}

// AddContribution handles POST /savings_goal/:id/contribute
func (h *SavingsGoalHandler) AddContribution() gin.HandlerFunc {
	return func(c *gin.Context) {
		goalID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid goal ID"})
			return
		}

		var req struct {
			Amount float64 `json:"amount" binding:"required"`
			Note   string  `json:"note"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request format"})
			return
		}

		userID, _ := c.Get("user_id")
		contribution := models.SavingsContribution{
			SavingsGoalID: goalID,
			UserID:        userID.(primitive.ObjectID),
			Amount:        req.Amount,
			Note:          req.Note,
		}

		result, err := h.service.AddContribution(contribution)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, result)
	}
}

// GetContributions handles GET /savings_goal/:id/contributions
func (h *SavingsGoalHandler) GetContributions() gin.HandlerFunc {
	return func(c *gin.Context) {
		goalID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid goal ID"})
			return
		}

		userID, _ := c.Get("user_id")
		contributions, err := h.service.GetGoalContributions(goalID, userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, contributions)
	}
}

// DeleteSavingsGoal handles DELETE /savings_goal/:id
func (h *SavingsGoalHandler) DeleteSavingsGoal() gin.HandlerFunc {
	return func(c *gin.Context) {
		goalID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid goal ID"})
			return
		}

		userID, _ := c.Get("user_id")
		err = h.service.DeleteSavingsGoal(goalID, userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"message": "Savings goal deleted successfully"})
	}
}

// GetSavingsSummary handles GET /savings_goal/summary
func (h *SavingsGoalHandler) GetSavingsSummary() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		summary, err := h.service.GetSavingsSummary(userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, summary)
	}
}

// CreateGoalWithDate is a helper to create a goal with proper date parsing
func CreateGoalWithDate(name, description string, targetAmount float64, targetDate string, category string) models.SavingsGoal {
	t, _ := time.Parse("2006-01-02", targetDate)
	return models.SavingsGoal{
		Name:         name,
		Description:  description,
		TargetAmount: targetAmount,
		TargetDate:   t,
		Category:     category,
		Priority:     2, // medium priority by default
	}
}
