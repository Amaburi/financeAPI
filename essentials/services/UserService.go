package services

import (
	"context"
	"errors"
	models "financeapi/essentials/models"
	"financeapi/essentials/utils"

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
	// Check if username already exists
	var existingUser models.User
	err := s.collection.FindOne(
		context.TODO(),
		bson.M{"username": user.Username},
	).Decode(&existingUser)

	if err == nil {
		return models.User{}, errors.New("username already exists")
	}

	// Check if email already exists
	err = s.collection.FindOne(
		context.TODO(),
		bson.M{"email": user.Email},
	).Decode(&existingUser)

	if err == nil {
		return models.User{}, errors.New("email already exists")
	}

	// Hash the password before storing
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return models.User{}, errors.New("failed to process password")
	}
	user.Password = hashedPassword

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
		// Use generic error message to prevent user enumeration
		return models.User{}, errors.New("invalid credentials")
	}

	// Verify password using bcrypt
	if !utils.CheckPassword(password, user.Password) {
		return models.User{}, errors.New("invalid credentials")
	}

	return user, nil
}
