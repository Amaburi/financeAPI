package services

import (
	"context"
	"errors"
	"time"

	"financeapi/essentials/models"
	"financeapi/essentials/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type InvestmentService struct {
	collection *mongo.Collection
}

func NewInvestmentService(client *mongo.Client, dbName string) *InvestmentService {
	return &InvestmentService{
		collection: client.Database(dbName).Collection("investments"),
	}
}

// CreateInvestment creates a new investment
func (s *InvestmentService) CreateInvestment(inv models.Investment) (models.Investment, error) {
	inv.Name = utils.SanitizeMongoValue(inv.Name)
	inv.Symbol = utils.SanitizeMongoValue(inv.Symbol)

	if inv.Name == "" || inv.Symbol == "" {
		return models.Investment{}, errors.New("name and symbol are required")
	}
	if inv.Quantity <= 0 {
		return models.Investment{}, errors.New("quantity must be greater than 0")
	}

	if inv.Currency == "" {
		inv.Currency = "IDR"
	}

	inv.CalculateValues()
	inv.IsActive = true
	inv.LastPriceUpdate = time.Now()
	inv.CreatedAt = time.Now()
	inv.UpdatedAt = time.Now()

	result, err := s.collection.InsertOne(context.TODO(), inv)
	if err != nil {
		return models.Investment{}, err
	}

	inv.ID = result.InsertedID.(primitive.ObjectID)
	return inv, nil
}

// GetInvestment retrieves an investment by ID
func (s *InvestmentService) GetInvestment(id primitive.ObjectID, userID primitive.ObjectID) (models.Investment, error) {
	var inv models.Investment
	err := s.collection.FindOne(context.TODO(), bson.M{"_id": id, "user_id": userID}).Decode(&inv)
	if err != nil {
		return models.Investment{}, errors.New("investment not found")
	}
	return inv, nil
}

// GetUserInvestments retrieves all investments for a user
func (s *InvestmentService) GetUserInvestments(userID primitive.ObjectID) ([]models.Investment, error) {
	cursor, err := s.collection.Find(context.TODO(), bson.M{"user_id": userID, "is_active": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var investments []models.Investment
	if err := cursor.All(context.TODO(), &investments); err != nil {
		return nil, err
	}

	return investments, nil
}

// GetInvestmentsByType retrieves investments by type
func (s *InvestmentService) GetInvestmentsByType(userID primitive.ObjectID, invType models.InvestmentType) ([]models.Investment, error) {
	cursor, err := s.collection.Find(context.TODO(), bson.M{"user_id": userID, "type": invType, "is_active": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var investments []models.Investment
	if err := cursor.All(context.TODO(), &investments); err != nil {
		return nil, err
	}

	return investments, nil
}

// UpdatePrice updates the current price of an investment
func (s *InvestmentService) UpdatePrice(id primitive.ObjectID, userID primitive.ObjectID, newPrice float64) error {
	if newPrice <= 0 {
		return errors.New("price must be greater than 0")
	}

	// Get current investment to calculate average
	inv, err := s.GetInvestment(id, userID)
	if err != nil {
		return err
	}

	inv.CurrentPrice = newPrice
	inv.CalculateValues()
	inv.LastPriceUpdate = time.Now()
	inv.UpdatedAt = time.Now()

	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": id, "user_id": userID},
		bson.M{"$set": bson.M{
			"current_price":     newPrice,
			"total_value":       inv.TotalValue,
			"gain_loss":         inv.GainLoss,
			"gain_loss_percent": inv.GainLossPercent,
			"last_price_update": inv.LastPriceUpdate,
			"updated_at":        inv.UpdatedAt,
		}},
	)
	return err
}

// DeleteInvestment soft deletes an investment
func (s *InvestmentService) DeleteInvestment(id primitive.ObjectID, userID primitive.ObjectID) error {
	_, err := s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": id, "user_id": userID},
		bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now()}},
	)
	return err
}

// GetPortfolioSummary returns a summary of all investments
func (s *InvestmentService) GetPortfolioSummary(userID primitive.ObjectID) (map[string]interface{}, error) {
	investments, err := s.GetUserInvestments(userID)
	if err != nil {
		return nil, err
	}

	totalValue := 0.0
	totalCost := 0.0
	byType := make(map[string]float64)

	for _, inv := range investments {
		totalValue += inv.TotalValue
		totalCost += inv.TotalCost
		byType[string(inv.Type)] += inv.TotalValue
	}

	gainLoss := totalValue - totalCost
	var gainLossPercent float64
	if totalCost > 0 {
		gainLossPercent = (gainLoss / totalCost) * 100
	}

	return map[string]interface{}{
		"total_investments": len(investments),
		"total_value":       totalValue,
		"total_cost":        totalCost,
		"gain_loss":         gainLoss,
		"gain_loss_percent": gainLossPercent,
		"by_type":           byType,
	}, nil
}
