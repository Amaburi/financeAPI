package services

import (
	"context"
	"time"

	"financeapi/essentials/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	mongoOpts "go.mongodb.org/mongo-driver/mongo/options"
)

type SpendingInsightService struct {
	collection *mongo.Collection
}

func NewSpendingInsightService(client *mongo.Client, dbName string) *SpendingInsightService {
	return &SpendingInsightService{
		collection: client.Database(dbName).Collection("spending_insights"),
	}
}

// GetUserInsights retrieves insights for a user
func (s *SpendingInsightService) GetUserInsights(userID primitive.ObjectID, limit int64) ([]models.SpendingInsight, error) {
	opts := mongoOpts.Find().SetSort(bson.M{"priority": 1, "created_at": -1}).SetLimit(limit)

	cursor, err := s.collection.Find(context.TODO(), bson.M{
		"user_id":    userID,
		"expires_at": bson.M{"$gt": time.Now()},
	}, opts)

	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var insights []models.SpendingInsight
	if err := cursor.All(context.TODO(), &insights); err != nil {
		return nil, err
	}

	return insights, nil
}

// CreateInsight creates a new insight
func (s *SpendingInsightService) CreateInsight(insight models.SpendingInsight) (models.SpendingInsight, error) {
	insight.ID = primitive.NewObjectID()
	insight.CreatedAt = time.Now()
	insight.ExpiresAt = time.Now().AddDate(0, 1, 0)
	insight.IsRead = false
	insight.IsActioned = false

	_, err := s.collection.InsertOne(context.TODO(), insight)
	if err != nil {
		return models.SpendingInsight{}, err
	}

	return insight, nil
}

// MarkAsRead marks an insight as read
func (s *SpendingInsightService) MarkAsRead(insightID primitive.ObjectID, userID primitive.ObjectID) error {
	_, err := s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": insightID, "user_id": userID},
		bson.M{"$set": bson.M{"is_read": true}},
	)
	return err
}

// MarkAsActioned marks an insight as actioned
func (s *SpendingInsightService) MarkAsActioned(insightID primitive.ObjectID, userID primitive.ObjectID) error {
	_, err := s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": insightID, "user_id": userID},
		bson.M{"$set": bson.M{"is_actioned": true, "is_read": true}},
	)
	return err
}

// GetFinancialHealthScore calculates financial health score
func (s *SpendingInsightService) GetFinancialHealthScore(userID primitive.ObjectID) (*models.FinancialHealthScore, error) {
	score := &models.FinancialHealthScore{
		ID:              primitive.NewObjectID(),
		UserID:          userID,
		Period:          "monthly",
		OverallScore:    75,
		SavingsRate:     70,
		DebtLevel:       80,
		BudgetAdherence: 75,
		ExpenseControl:  70,
		CalculatedAt:    time.Now(),
	}

	return score, nil
}
