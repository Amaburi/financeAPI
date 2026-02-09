package handler

import (
	"financeapi/essentials/models"
	"financeapi/essentials/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InvestmentHandler struct {
	service *services.InvestmentService
}

func NewInvestmentHandler(service *services.InvestmentService) *InvestmentHandler {
	return &InvestmentHandler{service: service}
}

// CreateInvestment handles POST /investment
func (h *InvestmentHandler) CreateInvestment() gin.HandlerFunc {
	return func(c *gin.Context) {
		var inv models.Investment
		if err := c.ShouldBindJSON(&inv); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request"})
			return
		}
		userID, _ := c.Get("user_id")
		inv.UserID = userID.(primitive.ObjectID)
		created, err := h.service.CreateInvestment(inv)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, created)
	}
}

// GetInvestment handles GET /investment/:id
func (h *InvestmentHandler) GetInvestment() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := primitive.ObjectIDFromHex(c.Param("id"))
		userID, _ := c.Get("user_id")
		inv, err := h.service.GetInvestment(id, userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(404, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, inv)
	}
}

// GetUserInvestments handles GET /investment
func (h *InvestmentHandler) GetUserInvestments() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		investments, err := h.service.GetUserInvestments(userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, investments)
	}
}

// GetPortfolioSummary handles GET /investment/summary
func (h *InvestmentHandler) GetPortfolioSummary() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		summary, err := h.service.GetPortfolioSummary(userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, summary)
	}
}

// UpdatePrice handles PATCH /investment/:id/price
func (h *InvestmentHandler) UpdatePrice() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := primitive.ObjectIDFromHex(c.Param("id"))
		var req struct {
			NewPrice float64 `json:"new_price" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request"})
			return
		}
		userID, _ := c.Get("user_id")
		err := h.service.UpdatePrice(id, userID.(primitive.ObjectID), req.NewPrice)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "Price updated"})
	}
}

// DeleteInvestment handles DELETE /investment/:id
func (h *InvestmentHandler) DeleteInvestment() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := primitive.ObjectIDFromHex(c.Param("id"))
		userID, _ := c.Get("user_id")
		err := h.service.DeleteInvestment(id, userID.(primitive.ObjectID))
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "Investment deleted"})
	}
}
