package services

import (
	"context"
	"errors"
	"time"

	"financeapi/essentials/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	mongoOptions "go.mongodb.org/mongo-driver/mongo/options"
)

type CurrencyService struct {
	currencyCol     *mongo.Collection
	rateCol         *mongo.Collection
	userCurrencyCol *mongo.Collection
}

func NewCurrencyService(client *mongo.Client, dbName string) *CurrencyService {
	db := client.Database(dbName)
	return &CurrencyService{
		currencyCol:     db.Collection("currencies"),
		rateCol:         db.Collection("exchange_rates"),
		userCurrencyCol: db.Collection("user_currencies"),
	}
}

// InitializeSupportedCurrencies initializes the database with supported currencies
func (s *CurrencyService) InitializeSupportedCurrencies() error {
	currencies := models.SupportedCurrencies()

	for _, currency := range currencies {
		// Check if currency already exists
		var existing models.Currency
		err := s.currencyCol.FindOne(context.TODO(), bson.M{"code": currency.Code}).Decode(&existing)
		if err == nil {
			continue // Currency already exists
		}

		// Insert currency
		currency.CreatedAt = time.Now()
		currency.UpdatedAt = time.Now()
		_, err = s.currencyCol.InsertOne(context.TODO(), currency)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetSupportedCurrencies returns all active currencies
func (s *CurrencyService) GetSupportedCurrencies() ([]models.Currency, error) {
	cursor, err := s.currencyCol.Find(context.TODO(), bson.M{"is_active": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var currencies []models.Currency
	if err := cursor.All(context.TODO(), &currencies); err != nil {
		return nil, err
	}

	return currencies, nil
}

// GetCurrency returns a currency by code
func (s *CurrencyService) GetCurrency(code string) (models.Currency, error) {
	var currency models.Currency
	err := s.currencyCol.FindOne(context.TODO(), bson.M{"code": code, "is_active": true}).Decode(&currency)
	if err != nil {
		return models.Currency{}, errors.New("currency not found")
	}
	return currency, nil
}

// GetExchangeRate returns the exchange rate between two currencies
func (s *CurrencyService) GetExchangeRate(fromCurrency, toCurrency string) (models.ExchangeRate, error) {
	// Try to find cached rate
	var rate models.ExchangeRate
	err := s.rateCol.FindOne(context.TODO(), bson.M{
		"from_currency":   fromCurrency,
		"to_currency":     toCurrency,
		"expiration_time": bson.M{"$gt": time.Now()},
	}).Decode(&rate)

	if err == nil {
		return rate, nil
	}

	// Return default rate if not found (you can integrate with real API)
	return models.ExchangeRate{
		FromCurrency:   fromCurrency,
		ToCurrency:     toCurrency,
		Rate:           s.GetDefaultRate(fromCurrency, toCurrency),
		Source:         "default",
		LastUpdated:    time.Now(),
		ExpirationTime: time.Now().Add(1 * time.Hour),
	}, nil
}

// GetDefaultRate returns the default exchange rate (placeholder - integrate with real API)
func (s *CurrencyService) GetDefaultRate(fromCurrency, toCurrency string) float64 {
	// Placeholder rates - in production, use actual exchange rate API
	rates := map[string]float64{
		"IDR_USD": 15650.0, // 1 USD = 15650 IDR
		"USD_IDR": 0.000064,
		"IDR_EUR": 17100.0,
		"EUR_IDR": 0.000058,
		"USD_EUR": 0.92,
		"EUR_USD": 1.09,
	}

	key := fromCurrency + "_" + toCurrency
	if rate, ok := rates[key]; ok {
		return rate
	}

	return 1.0 // Default to 1:1 if no rate found
}

// SetExchangeRate sets an exchange rate (for manual updates or API updates)
func (s *CurrencyService) SetExchangeRate(rate models.ExchangeRate) error {
	rate.LastUpdated = time.Now()
	rate.ExpirationTime = time.Now().Add(24 * time.Hour) // Default 24h expiration

	// Upsert the rate
	opts := mongoOptions.Update().SetUpsert(true)
	_, err := s.rateCol.UpdateOne(
		context.TODO(),
		bson.M{
			"from_currency": rate.FromCurrency,
			"to_currency":   rate.ToCurrency,
		},
		bson.M{"$set": rate},
		opts,
	)

	return err
}

// ConvertCurrency converts an amount from one currency to another
func (s *CurrencyService) ConvertCurrency(userID primitive.ObjectID, fromCurrency, toCurrency string, amount float64) (models.CurrencyConversion, error) {
	rate, err := s.GetExchangeRate(fromCurrency, toCurrency)
	if err != nil {
		return models.CurrencyConversion{}, err
	}

	convertedAmount := amount * rate.Rate

	conversion := models.CurrencyConversion{
		UserID:          userID,
		FromCurrency:    fromCurrency,
		ToCurrency:      toCurrency,
		OriginalAmount:  amount,
		ConvertedAmount: convertedAmount,
		Rate:            rate.Rate,
		CreatedAt:       time.Now(),
	}

	return conversion, nil
}

// ConvertToDefault converts an amount to the user's default currency
func (s *CurrencyService) ConvertToDefault(userID primitive.ObjectID, amount float64, fromCurrency string) (models.CurrencyConversion, error) {
	// Get user's default currency
	userCurrency, err := s.GetUserCurrency(userID)
	if err != nil {
		// Default to IDR if not set
		userCurrency.DefaultCode = "IDR"
	}

	if fromCurrency == userCurrency.DefaultCode {
		return models.CurrencyConversion{
			UserID:          userID,
			FromCurrency:    fromCurrency,
			ToCurrency:      userCurrency.DefaultCode,
			OriginalAmount:  amount,
			ConvertedAmount: amount,
			Rate:            1.0,
			CreatedAt:       time.Now(),
		}, nil
	}

	return s.ConvertCurrency(userID, fromCurrency, userCurrency.DefaultCode, amount)
}

// GetUserCurrency returns the user's currency preferences
func (s *CurrencyService) GetUserCurrency(userID primitive.ObjectID) (models.UserCurrency, error) {
	var userCurrency models.UserCurrency
	err := s.userCurrencyCol.FindOne(context.TODO(), bson.M{"user_id": userID}).Decode(&userCurrency)
	if err != nil {
		// Return default IDR preferences
		return models.UserCurrency{
			UserID:      userID,
			DefaultCode: "IDR",
			Currencies:  []string{"IDR"},
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}, nil
	}

	return userCurrency, nil
}

// SetUserDefaultCurrency sets the user's default currency
func (s *CurrencyService) SetUserDefaultCurrency(userID primitive.ObjectID, currencyCode string) error {
	// Validate currency exists
	_, err := s.GetCurrency(currencyCode)
	if err != nil {
		return errors.New("currency not found")
	}

	// Upsert user currency
	opts := mongoOptions.Update().SetUpsert(true)
	_, err = s.userCurrencyCol.UpdateOne(
		context.TODO(),
		bson.M{"user_id": userID},
		bson.M{
			"$set": bson.M{
				"default_code": currencyCode,
				"updated_at":   time.Now(),
			},
			"$setOnInsert": bson.M{
				"user_id":    userID,
				"currencies": []string{currencyCode},
				"created_at": time.Now(),
			},
		},
		opts,
	)

	return err
}

// AddUserCurrency adds a currency to the user's list
func (s *CurrencyService) AddUserCurrency(userID primitive.ObjectID, currencyCode string) error {
	// Validate currency exists
	_, err := s.GetCurrency(currencyCode)
	if err != nil {
		return errors.New("currency not found")
	}

	// Add currency to user's list
	opts := mongoOptions.Update().SetUpsert(true)
	_, err = s.userCurrencyCol.UpdateOne(
		context.TODO(),
		bson.M{"user_id": userID},
		bson.M{
			"$addToSet": bson.M{"currencies": currencyCode},
			"$set":      bson.M{"updated_at": time.Now()},
			"$setOnInsert": bson.M{
				"user_id":      userID,
				"default_code": "IDR",
				"created_at":   time.Now(),
			},
		},
		opts,
	)

	return err
}

// GetAllRatesForCurrency returns all exchange rates for a currency
func (s *CurrencyService) GetAllRatesForCurrency(currencyCode string) ([]models.ExchangeRate, error) {
	cursor, err := s.rateCol.Find(context.TODO(), bson.M{
		"$or": []bson.M{
			{"from_currency": currencyCode},
			{"to_currency": currencyCode},
		},
		"expiration_time": bson.M{"$gt": time.Now()},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var rates []models.ExchangeRate
	if err := cursor.All(context.TODO(), &rates); err != nil {
		return nil, err
	}

	return rates, nil
}
