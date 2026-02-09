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
	mongoOptions "go.mongodb.org/mongo-driver/mongo/options"
)

type BillReminderService struct {
	collection *mongo.Collection
	paymentCol *mongo.Collection
}

func NewBillReminderService(client *mongo.Client, dbName string) *BillReminderService {
	db := client.Database(dbName)
	return &BillReminderService{
		collection: db.Collection("bill_reminders"),
		paymentCol: db.Collection("bill_payments"),
	}
}

// CreateBillReminder creates a new bill reminder
func (s *BillReminderService) CreateBillReminder(bill models.BillReminder) (models.BillReminder, error) {
	bill.Name = utils.SanitizeMongoValue(bill.Name)
	bill.Description = utils.SanitizeMongoValue(bill.Description)
	bill.PayTo = utils.SanitizeMongoValue(bill.PayTo)

	if bill.Name == "" {
		return models.BillReminder{}, errors.New("name is required")
	}
	if bill.Amount <= 0 {
		return models.BillReminder{}, errors.New("amount must be greater than 0")
	}

	if bill.Currency == "" {
		bill.Currency = "IDR"
	}
	if bill.RemindDaysBefore == 0 {
		bill.RemindDaysBefore = 3
	}
	if bill.BillingCycle == "" {
		bill.BillingCycle = "monthly"
	}
	if bill.DayOfMonth == 0 {
		bill.DayOfMonth = 1
	}

	bill.IsActive = true
	bill.IsPaid = false
	bill.CreatedAt = time.Now()
	bill.UpdatedAt = time.Now()

	result, err := s.collection.InsertOne(context.TODO(), bill)
	if err != nil {
		return models.BillReminder{}, err
	}

	bill.ID = result.InsertedID.(primitive.ObjectID)
	return bill, nil
}

// GetBillReminder retrieves a bill reminder by ID
func (s *BillReminderService) GetBillReminder(id primitive.ObjectID, userID primitive.ObjectID) (models.BillReminder, error) {
	var bill models.BillReminder
	err := s.collection.FindOne(context.TODO(), bson.M{
		"_id":     id,
		"user_id": userID,
	}).Decode(&bill)
	if err != nil {
		return models.BillReminder{}, errors.New("bill reminder not found")
	}
	return bill, nil
}

// GetUserBillReminders retrieves all bill reminders for a user
func (s *BillReminderService) GetUserBillReminders(userID primitive.ObjectID) ([]models.BillReminder, error) {
	cursor, err := s.collection.Find(context.TODO(), bson.M{
		"user_id":   userID,
		"is_active": true,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var bills []models.BillReminder
	if err := cursor.All(context.TODO(), &bills); err != nil {
		return nil, err
	}

	return bills, nil
}

// GetDueBillReminders retrieves bills that are due or overdue
func (s *BillReminderService) GetDueBillReminders(userID primitive.ObjectID) ([]models.BillReminder, error) {
	now := time.Now()
	daysAhead := now.AddDate(0, 0, 7)

	cursor, err := s.collection.Find(context.TODO(), bson.M{
		"user_id":       userID,
		"is_active":     true,
		"is_paid":       false,
		"next_due_date": bson.M{"$lte": daysAhead},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var bills []models.BillReminder
	if err := cursor.All(context.TODO(), &bills); err != nil {
		return nil, err
	}

	return bills, nil
}

// GetOverdueBillReminders retrieves overdue bills
func (s *BillReminderService) GetOverdueBillReminders(userID primitive.ObjectID) ([]models.BillReminder, error) {
	now := time.Now()

	cursor, err := s.collection.Find(context.TODO(), bson.M{
		"user_id":       userID,
		"is_active":     true,
		"is_paid":       false,
		"next_due_date": bson.M{"$lt": now},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var bills []models.BillReminder
	if err := cursor.All(context.TODO(), &bills); err != nil {
		return nil, err
	}

	return bills, nil
}

// UpdateBillReminder updates a bill reminder
func (s *BillReminderService) UpdateBillReminder(id primitive.ObjectID, userID primitive.ObjectID, updates bson.M) (models.BillReminder, error) {
	if name, ok := updates["name"].(string); ok {
		updates["name"] = utils.SanitizeMongoValue(name)
	}

	updates["updated_at"] = time.Now()

	opts := mongoOptions.FindOneAndUpdate().SetReturnDocument(mongoOptions.After)
	result := s.collection.FindOneAndUpdate(
		context.TODO(),
		bson.M{"_id": id, "user_id": userID},
		bson.M{"$set": updates},
		opts,
	)

	var bill models.BillReminder
	if err := result.Decode(&bill); err != nil {
		return models.BillReminder{}, errors.New("bill reminder not found")
	}

	return bill, nil
}

// MarkAsPaid marks a bill as paid
func (s *BillReminderService) MarkAsPaid(id primitive.ObjectID, userID primitive.ObjectID, amount float64, notes string) error {
	bill, err := s.GetBillReminder(id, userID)
	if err != nil {
		return err
	}

	now := time.Now()

	// Update bill
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": id, "user_id": userID},
		bson.M{
			"$set": bson.M{
				"is_paid":        true,
				"last_paid_date": now,
				"next_due_date":  bill.CalculateNextDueDate(),
				"updated_at":     now,
			},
		},
	)
	if err != nil {
		return err
	}

	// Log payment
	payment := models.BillPaymentLog{
		BillReminderID: id,
		UserID:         userID,
		Amount:         amount,
		Currency:       bill.Currency,
		PaidDate:       now,
		Notes:          notes,
		CreatedAt:      now,
	}

	_, err = s.paymentCol.InsertOne(context.TODO(), payment)
	return err
}

// DeleteBillReminder deletes a bill reminder
func (s *BillReminderService) DeleteBillReminder(id primitive.ObjectID, userID primitive.ObjectID) error {
	result, err := s.collection.DeleteOne(context.TODO(), bson.M{
		"_id":     id,
		"user_id": userID,
	})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errors.New("bill reminder not found")
	}

	return nil
}

// GetBillSummary returns a summary of bills
func (s *BillReminderService) GetBillSummary(userID primitive.ObjectID) (map[string]interface{}, error) {
	bills, err := s.GetUserBillReminders(userID)
	if err != nil {
		return nil, err
	}

	totalMonthly := 0.0
	upcomingCount := 0
	overdueCount := 0
	paidCount := 0

	for _, bill := range bills {
		// Calculate monthly equivalent
		var monthlyAmount float64
		switch bill.BillingCycle {
		case "monthly":
			monthlyAmount = bill.Amount
		case "quarterly":
			monthlyAmount = bill.Amount / 3
		case "yearly":
			monthlyAmount = bill.Amount / 12
		}
		totalMonthly += monthlyAmount

		status := bill.GetDueStatus()
		switch status {
		case "paid":
			paidCount++
		case "overdue":
			overdueCount++
		case "due_soon":
			upcomingCount++
		}
	}

	return map[string]interface{}{
		"total_bills":   len(bills),
		"total_monthly": totalMonthly,
		"upcoming":      upcomingCount,
		"overdue":       overdueCount,
		"paid":          paidCount,
		"upcoming_amount": func() float64 {
			var t float64
			for _, b := range bills {
				if b.GetDueStatus() == "due_soon" {
					t += b.Amount
				}
			}
			return t
		}(),
		"overdue_amount": func() float64 {
			var t float64
			for _, b := range bills {
				if b.GetDueStatus() == "overdue" {
					t += b.Amount
				}
			}
			return t
		}(),
	}, nil
}

// GetPaymentHistory retrieves payment history for a bill
func (s *BillReminderService) GetPaymentHistory(billID primitive.ObjectID, userID primitive.ObjectID) ([]models.BillPaymentLog, error) {
	cursor, err := s.paymentCol.Find(context.TODO(), bson.M{
		"bill_reminder_id": billID,
		"user_id":          userID,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var payments []models.BillPaymentLog
	if err := cursor.All(context.TODO(), &payments); err != nil {
		return nil, err
	}

	return payments, nil
}
