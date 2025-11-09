package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type MonthlyBudget struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`

	UserID string  `bson:"user_id" json:"user_id"`
	Month  string  `bson:"month" json:"month"`
	Limit  float64 `bson:"limit" json:"limit"`
}
