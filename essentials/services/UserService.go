package services

import (
	"context"
	"errors"
	models "financeapi/essentials/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserService struct {
	collection *mongo.Collection
}

func NewUserService(client *mongo.Client, dbName string) *UserService {
	collection := client.Database(dbName).Collection("users")
	return &UserService{collection: collection}
}

func (s *UserService) CreateUser(user models.User) (models.User, error) {
	var existingUser models.User
	err := s.collection.FindOne(
		context.TODO(),
		bson.M{"username": user.Username},
	).Decode(&existingUser)

	if err == nil {
		return models.User{}, errors.New("username already exists")
	}

	result, err := s.collection.InsertOne(context.TODO(), user)
	if err != nil {
		return models.User{}, err
	}

	user.ID = result.InsertedID.(primitive.ObjectID)
	return user, nil
}

func (s *UserService) GetUser(id primitive.ObjectID) (models.User, error) {
	var user models.User
	err := s.collection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&user)
	if err != nil {
		return models.User{}, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) LoginUser(email string, password string) (models.User, error) {
	var user models.User
	err := s.collection.FindOne(
		context.TODO(),
		bson.M{"email": email},
	).Decode(&user)
	if err != nil {
		return models.User{}, errors.New("user not found")
	}

	if user.Password != password {
		return models.User{}, errors.New("invalid password")
	}

	return user, nil
}
