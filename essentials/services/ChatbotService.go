package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"financeapi/essentials/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ChatbotService handles chatbot interactions with LLM integration
type ChatbotService struct {
	collection         *mongo.Collection
	transactionService *TransactionService
	budgetCollection   *mongo.Collection
	deepseekAPIKey     string
	maxMemoryMessages  int // Maximum number of messages to keep in memory
}

// DeepSeek API types
type DeepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type DeepSeekRequest struct {
	Model    string            `json:"model"`
	Messages []DeepSeekMessage `json:"messages"`
	Tools    []DeepSeekTool    `json:"tools,omitempty"`
}

type DeepSeekTool struct {
	Type     string           `json:"type"`
	Function DeepSeekFunction `json:"function"`
}

type DeepSeekFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type DeepSeekResponse struct {
	ID      string           `json:"id"`
	Object  string           `json:"object"`
	Created int64            `json:"created"`
	Model   string           `json:"model"`
	Choices []DeepSeekChoice `json:"choices"`
	Usage   DeepSeekUsage    `json:"usage"`
}

type DeepSeekChoice struct {
	Index   int             `json:"index"`
	Message DeepSeekMessage `json:"message"`
}

type DeepSeekUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Tool response types
type TransactionSummary struct {
	TotalIncome      float64 `json:"total_income"`
	TotalOutcome     float64 `json:"total_outcome"`
	NetBalance       float64 `json:"net_balance"`
	TransactionCount int     `json:"transaction_count"`
}

type FinancialInsight struct {
	Analysis       string `json:"analysis"`
	Trend          string `json:"trend"`
	Recommendation string `json:"recommendation"`
}

func NewChatService(client *mongo.Client, dbName string, transactionService *TransactionService) *ChatbotService {
	return &ChatbotService{
		collection:         client.Database(dbName).Collection("chat_history"),
		transactionService: transactionService,
		budgetCollection:   client.Database(dbName).Collection("monthly_budget"),
		deepseekAPIKey:     os.Getenv("DEEPSEEK_API_KEY"),
		maxMemoryMessages:  10, // Keep last 10 messages for context
	}
}

// ProcessMessage handles user messages and generates responses with conversation memory
func (s *ChatbotService) ProcessMessage(userID string, message string, sessionID string) (string, error) {
	// Save user message
	userMsg := models.ChatMessage{
		ID:          primitive.NewObjectID(),
		UserID:      userID,
		SessionID:   sessionID,
		Message:     message,
		MessageType: "user",
		Timestamp:   time.Now(),
	}
	s.saveMessage(userMsg)

	// Get user's financial context
	context := s.GetFinancialContext(userID)

	// Build system message with financial context
	systemMsg := s.buildSystemMessage(context)

	// Get conversation memory (recent messages)
	memory := s.GetConversationMemory(userID, sessionID)

	// Build messages array with system message, conversation history, and current message
	messages := []DeepSeekMessage{
		{Role: "system", Content: systemMsg},
	}

	// Add conversation memory
	for _, msg := range memory {
		if msg.MessageType == "user" {
			messages = append(messages, DeepSeekMessage{
				Role:    "user",
				Content: msg.Message,
			})
		} else if msg.MessageType == "assistant" && msg.Response != "" {
			messages = append(messages, DeepSeekMessage{
				Role:    "assistant",
				Content: msg.Response,
			})
		}
	}

	// Add current message
	messages = append(messages, DeepSeekMessage{
		Role:    "user",
		Content: message,
	})

	// Check if we need to call any tools
	needsTool, toolName, toolArgs := s.analyzeIntent(message, context)

	var response string
	if needsTool {
		// Call the appropriate service and get results
		toolResult := s.executeTool(toolName, toolArgs, userID, context)
		response = toolResult
	} else {
		// Get response from LLM with full conversation context
		resp, err := s.callDeepSeekAPI(messages, nil)
		if err != nil {
			return "", fmt.Errorf("error calling DeepSeek API: %w", err)
		}
		response = resp
	}

	// Save bot response
	botMsg := models.ChatMessage{
		ID:          primitive.NewObjectID(),
		UserID:      userID,
		SessionID:   sessionID,
		Message:     message,
		Response:    response,
		MessageType: "assistant",
		Timestamp:   time.Now(),
	}
	s.saveMessage(botMsg)

	return response, nil
}

// GetConversationMemory retrieves recent messages from conversation history
func (s *ChatbotService) GetConversationMemory(userID string, sessionID string) []models.ChatMessage {
	cursor, err := s.collection.Find(context.TODO(), bson.M{
		"user_id":    userID,
		"session_id": sessionID,
	}, options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(int64(s.maxMemoryMessages)))
	if err != nil {
		return []models.ChatMessage{}
	}
	defer cursor.Close(context.TODO())

	var messages []models.ChatMessage
	if err := cursor.All(context.TODO(), &messages); err != nil {
		return []models.ChatMessage{}
	}

	// Reverse to get chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages
}

// ClearConversationMemory clears conversation history for a session
func (s *ChatbotService) ClearConversationMemory(userID string, sessionID string) error {
	_, err := s.collection.DeleteMany(context.TODO(), bson.M{
		"user_id":    userID,
		"session_id": sessionID,
	})
	return err
}

// GetFinancialContext retrieves user's financial data (exported)
func (s *ChatbotService) GetFinancialContext(userID string) map[string]interface{} {
	// Get all transactions
	transactions, _ := s.transactionService.ShowTransaction(userID)

	// Calculate summary
	var totalIncome, totalOutcome float64
	categoryBreakdown := make(map[string]float64)
	monthlyBreakdown := make(map[string]float64)

	for _, t := range transactions {
		if t.Category == "income" {
			totalIncome += t.Amount
		} else if t.Category == "outcome" {
			totalOutcome += t.Amount
		}
		categoryBreakdown[t.Category] += t.Amount
		monthlyBreakdown[t.Month] += t.Amount
	}

	return map[string]interface{}{
		"total_income":        totalIncome,
		"total_outcome":       totalOutcome,
		"net_balance":         totalIncome - totalOutcome,
		"transaction_count":   len(transactions),
		"category_breakdown":  categoryBreakdown,
		"monthly_breakdown":   monthlyBreakdown,
		"recent_transactions": s.getRecentTransactions(transactions, 5),
	}
}

// buildSystemMessage creates the system prompt for the chatbot
func (s *ChatbotService) buildSystemMessage(context map[string]interface{}) string {
	totalIncome := context["total_income"].(float64)
	totalOutcome := context["total_outcome"].(float64)
	netBalance := context["net_balance"].(float64)

	systemMsg := fmt.Sprintf(`You are a helpful financial assistant chatbot. Your role is to help users manage their personal finances and answer questions about their financial data.

CURRENT USER CONTEXT:
- Total Income: $%.2f
- Total Expenses: $%.2f
- Net Balance: $%.2f

Your responsibilities:
1. Answer questions about your financial status
2. Provide insights on spending patterns
3. Offer budgeting and savings recommendations
4. Explain financial concepts in simple terms
5. Help analyze transaction data

When asked about specific transactions or detailed analysis, you can ask the user to clarify what specific information they need.

Keep your responses concise, helpful, and focused on finance-related topics. If asked about non-financial topics, politely redirect to finance-related assistance.`, totalIncome, totalOutcome, netBalance)

	return systemMsg
}

// analyzeIntent determines if a tool call is needed
func (s *ChatbotService) analyzeIntent(message string, context map[string]interface{}) (bool, string, map[string]interface{}) {
	msg := message
	// Simple intent detection - can be enhanced with better NLP
	keywords := map[string]string{
		"transaction": "get_transactions",
		"expense":     "get_transactions",
		"income":      "get_transactions",
		"spending":    "analyze_spending",
		"budget":      "check_budget",
		"set budget":  "set_budget",
		"limit":       "set_budget",
		"save":        "saving_tips",
		"report":      "generate_report",
		"category":    "category_analysis",
		"add":         "create_transaction",
		"spent":       "create_transaction",
		"earned":      "create_transaction",
	}

	for keyword, tool := range keywords {
		if containsWord(msg, keyword) {
			return true, tool, map[string]interface{}{
				"message": message,
				"context": context,
			}
		}
	}

	return false, "", nil
}

// executeTool executes the appropriate tool based on intent
func (s *ChatbotService) executeTool(toolName string, args map[string]interface{}, userID string, context map[string]interface{}) string {
	switch toolName {
	case "get_transactions":
		return s.handleGetTransactions(userID, args)
	case "analyze_spending":
		return s.handleAnalyzeSpending(userID, args)
	case "analyze_budget":
		return s.handleAnalyzeBudget(userID, args)
	case "check_budget":
		return s.handleCheckBudget(userID, args)
	case "set_budget":
		return s.handleSetBudget(userID, args)
	case "saving_tips":
		return s.handleSavingTips(context)
	case "generate_report":
		return s.handleGenerateReport(userID, args)
	case "category_analysis":
		return s.handleCategoryAnalysis(userID, args)
	case "create_transaction":
		return s.handleCreateTransaction(userID, args)
	default:
		return "I'm not sure how to help with that. Could you rephrase your question?"
	}
}

// Tool handlers
func (s *ChatbotService) handleGetTransactions(userID string, args map[string]interface{}) string {
	transactions, err := s.transactionService.ShowTransaction(userID)
	if err != nil {
		return "I couldn't retrieve your transactions. Please try again later."
	}

	if len(transactions) == 0 {
		return "You don't have any transactions yet. Start tracking your finances by adding your first transaction!"
	}

	summary := fmt.Sprintf("You have %d transactions.\n\n", len(transactions))
	var recentTx []string

	for i, t := range transactions {
		if i >= 5 {
			break
		}
		dateStr := t.Month
		recentTx = append(recentTx, fmt.Sprintf("- %s: $%.2f (%s) - %s",
			dateStr, t.Amount, t.Category, t.Description))
	}

	summary += "Recent transactions:\n" + joinStrings(recentTx, "\n")
	return summary
}

func (s *ChatbotService) handleAnalyzeSpending(userID string, args map[string]interface{}) string {
	transactions, _ := s.transactionService.ShowTransaction(userID)

	categories := make(map[string]float64)
	var totalOutcome float64

	for _, t := range transactions {
		if t.Category == "outcome" {
			categories[t.Category] += t.Amount
			totalOutcome += t.Amount
		}
	}

	if totalOutcome == 0 {
		return "You haven't recorded any expenses yet."
	}

	response := fmt.Sprintf("💰 Spending Analysis:\n\nTotal Expenses: $%.2f\n\nBreakdown by Category:\n", totalOutcome)

	maxPercentage := 0.0
	for cat, amount := range categories {
		percentage := (amount / totalOutcome) * 100
		response += fmt.Sprintf("- %s: $%.2f (%.1f%%)\n", cat, amount, percentage)
		if percentage > maxPercentage {
			maxPercentage = percentage
		}
	}

	response += "\n💡 Tips:\n"
	if maxPercentage > 50 {
		response += "- Your spending seems high. Consider reviewing your top expense categories.\n"
	}
	response += "- Track your daily expenses to identify unnecessary spending.\n"

	return response
}

func (s *ChatbotService) handleAnalyzeBudget(userID string, args map[string]interface{}) string {
	transactions, _ := s.transactionService.ShowTransaction(userID)

	totalIncome := 0.0
	totalOutcome := 0.0

	for _, t := range transactions {
		if t.Category == "income" {
			totalIncome += t.Amount
		} else {
			totalOutcome += t.Amount
		}
	}

	net := totalIncome - totalOutcome
	savingsRate := 0.0
	if totalIncome > 0 {
		savingsRate = (net / totalIncome) * 100
	}

	response := fmt.Sprintf(`📊 Budget Analysis:

Income: $%.2f
Expenses: $%.2f
Net Savings: $%.2f
Savings Rate: %.1f%%

`, totalIncome, totalOutcome, net, savingsRate)

	if savingsRate > 20 {
		response += "✅ Great job! You're saving more than 20% of your income.\n"
	} else if savingsRate > 0 {
		response += "⚠️ Your savings rate is below 20%. Try to increase it for better financial health.\n"
	} else {
		response += "❌ You're spending more than you're earning. Consider cutting back on expenses.\n"
	}

	return response
}

func (s *ChatbotService) handleSavingTips(context map[string]interface{}) string {
	netBalance := context["net_balance"].(float64)

	tips := `💡 Saving Tips:

1. Follow the 50/30/20 rule: 50% needs, 30% wants, 20% savings
2. Automate your savings - set up automatic transfers
3. Track every expense, no matter how small
4. Avoid impulse purchases by waiting 24 hours
5. Cook at home instead of eating out
6. Use cash envelope system for discretionary spending
7. Review subscriptions and cancel unused ones
8. Negotiate bills (insurance, internet, phone)
`

	if netBalance < 0 {
		tips += "\n⚠️ Your current balance is negative. Focus on reducing expenses before increasing savings."
	}

	return tips
}

func (s *ChatbotService) handleGenerateReport(userID string, args map[string]interface{}) string {
	report, err := s.transactionService.GetMonthly(userID, models.Report{})
	if err != nil {
		return "I couldn't generate your financial report. Please try again later."
	}

	return fmt.Sprintf(`📈 Monthly Financial Report:

Income: $%.2f
Expenses: $%.2f
Net: $%.2f

`, report["income"], report["outcome"], report["net"])
}

func (s *ChatbotService) handleCategoryAnalysis(userID string, args map[string]interface{}) string {
	transactions, _ := s.transactionService.ShowTransaction(userID)

	categories := make(map[string]float64)
	categoryCount := make(map[string]int)

	for _, t := range transactions {
		categories[t.Category] += t.Amount
		categoryCount[t.Category]++
	}

	response := "📊 Category Breakdown:\n\n"

	for cat, amount := range categories {
		count := categoryCount[cat]
		avgAmount := 0.0
		if count > 0 {
			avgAmount = amount / float64(count)
		}
		response += fmt.Sprintf("%s:\n  Total: $%.2f\n  Transactions: %d\n  Average: $%.2f\n\n",
			cat, amount, count, avgAmount)
	}

	return response
}

// callDeepSeekAPI calls the DeepSeek API
func (s *ChatbotService) callDeepSeekAPI(messages []DeepSeekMessage, tools []DeepSeekTool) (string, error) {
	if s.deepseekAPIKey == "" {
		return "AI service is not configured. Please set the DEEPSEEK_API_KEY environment variable.", nil
	}

	url := "https://api.deepseek.com/chat/completions"

	req := DeepSeekRequest{
		Model:    "deepseek-chat",
		Messages: messages,
		Tools:    tools,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("error marshaling request: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.deepseekAPIKey)

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API returned error: %s", string(body))
	}

	var deepSeekResp DeepSeekResponse
	if err := json.Unmarshal(body, &deepSeekResp); err != nil {
		return "", fmt.Errorf("error parsing response: %w", err)
	}

	if len(deepSeekResp.Choices) > 0 {
		return deepSeekResp.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("no response from API")
}

// saveMessage saves a chat message to the database
func (s *ChatbotService) saveMessage(msg models.ChatMessage) {
	_, _ = s.collection.InsertOne(context.TODO(), msg)
}

// GetChatHistory retrieves chat history for a session
func (s *ChatbotService) GetChatHistory(userID string, sessionID string) ([]models.ChatMessage, error) {
	cursor, err := s.collection.Find(context.TODO(), bson.M{
		"user_id":    userID,
		"session_id": sessionID,
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var messages []models.ChatMessage
	if err := cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

// Helper functions
func containsWord(s, word string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(word))
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func (s *ChatbotService) getRecentTransactions(transactions []models.Transaction, limit int) []models.Transaction {
	if len(transactions) <= limit {
		return transactions
	}
	return transactions[:limit]
}

// ParsedTransaction represents extracted transaction data from natural language
type ParsedTransaction struct {
	Amount      float64
	Category    string
	Description string
	Date        string
	Month       string
	IsIncome    bool
}

// parseNaturalLanguageTransaction extracts transaction details from natural language
func (s *ChatbotService) parseNaturalLanguageTransaction(message string) *ParsedTransaction {
	// Sanitize input - limit length and remove dangerous characters
	if len(message) > 1000 {
		message = message[:1000]
	}

	msg := strings.ToLower(message)
	pt := &ParsedTransaction{
		Date:  time.Now().Format("2006-01-02"),
		Month: time.Now().Format("2006-01"),
	}

	// Validate and extract amount
	amountPatterns := []string{
		`\$(\d+(?:\.\d{1,2})?)`,
		`(\d+(?:\.\d{1,2})?)\s*(?:dollars?|usd)`,
		`(\d+(?:\.\d{1,2})?)\s*for`,
	}

	for _, pattern := range amountPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(msg)
		if matches != nil {
			amount, err := strconv.ParseFloat(matches[1], 64)
			if err == nil && amount > 0 && amount <= 1000000000 { // Validate: positive and max 1 billion
				pt.Amount = amount
				break
			}
		}
	}

	// Detect if income or expense with whitelist validation
	incomeKeywords := map[string]bool{
		"earned": true, "income": true, "salary": true,
		"received": true, "got paid": true, "revenue": true,
	}
	expenseKeywords := map[string]bool{
		"spent": true, "paid": true, "cost": true, "bought": true,
		"expense": true, "bill": true, "food": true,
		"groceries": true, "shopping": true, "utilities": true,
	}

	isIncome := false
	matchedCategory := ""
	for kw := range incomeKeywords {
		if strings.Contains(msg, kw) {
			isIncome = true
			break
		}
	}

	if !isIncome {
		for kw := range expenseKeywords {
			if strings.Contains(msg, kw) {
				matchedCategory = kw
				break
			}
		}
	}

	pt.IsIncome = isIncome
	if isIncome {
		pt.Category = "income"
	} else if matchedCategory != "" {
		pt.Category = matchedCategory
	} else {
		pt.Category = "other"
	}

	// Safe description extraction - whitelist allowed characters
	description := message
	for _, kw := range []string{"spent", "paid", "earned", "received", "bought"} {
		if idx := strings.Index(strings.ToLower(message), kw); idx != -1 {
			parts := strings.SplitN(message, " ", idx+2)
			if len(parts) > 1 {
				description = strings.Join(parts[1:], " ")
			}
			break
		}
	}

	// Sanitize description - only allow alphanumeric, spaces, and common punctuation
	safeDesc := ""
	for _, c := range description {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == ' ' || c == ',' || c == '.' ||
			c == '-' || c == '_' || c == '/' || c == '&' {
			safeDesc += string(c)
		}
	}
	description = strings.TrimSpace(safeDesc)
	if description == "" {
		description = pt.Category
	}

	// Limit description length
	if len(description) > 200 {
		description = description[:200]
	}
	pt.Description = description

	return pt
}

// handleCreateTransaction creates a transaction from natural language
func (s *ChatbotService) handleCreateTransaction(userID string, args map[string]interface{}) string {
	message := args["message"].(string)

	// Parse the natural language message
	pt := s.parseNaturalLanguageTransaction(message)

	// Security validations
	if pt.Amount == 0 {
		return "❌ I couldn't determine a valid amount. Please specify like: 'I spent $50 on groceries'."
	}

	if pt.Amount > 1000000000 {
		return "❌ Amount too large. Maximum allowed is $1,000,000,000."
	}

	// Validate category is in whitelist
	validCategories := map[string]bool{
		"income": true, "outcome": true, "food": true, "groceries": true,
		"shopping": true, "utilities": true, "bill": true, "transport": true,
		"entertainment": true, "health": true, "education": true, "other": true,
	}
	if !validCategories[pt.Category] {
		pt.Category = "other"
	}

	// Create the transaction
	tx := models.Transaction{
		User_id:     userID,
		Amount:      pt.Amount,
		Category:    pt.Category,
		Description: pt.Description,
		Date:        time.Now(),
		Month:       pt.Month,
	}

	// Try to create the transaction
	result, err := s.transactionService.CreateTransaction(tx)
	if err != nil {
		return fmt.Sprintf("❌ Error creating transaction: %v\n\nPlease try again with a valid amount.", err)
	}

	emoji := "💸"
	if pt.IsIncome {
		emoji = "💰"
	}

	return fmt.Sprintf("%s Transaction added successfully!\n\n📝 %s\n💵 Amount: $%.2f\n🏷️ Category: %s\n📅 Date: %s\n\nAnything else?",
		emoji, result.Description, result.Amount, result.Category, result.Month)
}

// handleCheckBudget checks the current budget status
func (s *ChatbotService) handleCheckBudget(userID string, args map[string]interface{}) string {
	month := time.Now().Format("2006-01")

	// Get current month's budget
	var budget models.MonthlyBudget
	err := s.budgetCollection.FindOne(context.TODO(), bson.M{
		"user_id": userID,
		"month":   month,
	}).Decode(&budget)

	// Get current month's spending
	transactions, _ := s.transactionService.ShowTransaction(userID)
	var monthlySpending float64
	for _, t := range transactions {
		if t.Month == month && t.Category == "outcome" {
			monthlySpending += t.Amount
		}
	}

	if err != nil || budget.Limit == 0 {
		return fmt.Sprintf(`📊 Current Month Budget Status (%s):

💸 Spending so far: $%.2f

❌ No budget set for this month.

Would you like to set a budget? Try: "Set my budget to $2000"`, month, monthlySpending)
	}

	percentage := (monthlySpending / budget.Limit) * 100
	remaining := budget.Limit - monthlySpending

	status := "✅ Good"
	emoji := ""
	if percentage >= 90 {
		status = "🚨 Critical"
		emoji = "🛑"
	} else if percentage >= 75 {
		status = "⚠️ Warning"
		emoji = "⚡"
	}

	return fmt.Sprintf(`📊 Current Month Budget Status (%s):

%s Budget Limit: $%.2f
💸 Spent: $%.2f (%.1f%%)
💰 Remaining: $%.2f

📈 Status: %s

"Keep up the good work!" or need help reducing expenses?`,
		month, emoji, budget.Limit, monthlySpending, percentage, remaining, status)
}

// handleSetBudget sets a new budget from natural language
func (s *ChatbotService) handleSetBudget(userID string, args map[string]interface{}) string {
	message := args["message"].(string)

	// Parse amount from message with validation
	re := regexp.MustCompile(`\$?(\d+(?:\.\d{1,2})?)`)
	matches := re.FindStringSubmatch(message)
	if matches == nil {
		return "❌ I couldn't determine the budget amount. Try: 'Set my budget to $2000'"
	}

	amount, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return "❌ Invalid budget amount. Please enter a valid number."
	}

	// Security: Validate budget limits
	if amount < 0 {
		return "❌ Budget cannot be negative."
	}
	if amount > 1000000000 {
		return "❌ Budget too large. Maximum allowed is $1,000,000,000."
	}

	month := time.Now().Format("2006-01")

	// Upsert budget
	filter := bson.M{
		"user_id": userID,
		"month":   month,
	}
	update := bson.M{
		"$set": bson.M{
			"limit":   amount,
			"month":   month,
			"user_id": userID,
		},
	}
	opts := options.Update().SetUpsert(true)

	_, err = s.budgetCollection.UpdateOne(context.TODO(), filter, update, opts)
	if err != nil {
		return fmt.Sprintf("❌ Error setting budget: %v", err)
	}

	return fmt.Sprintf(`✅ Budget set successfully!

📅 Month: %s
💰 Budget Limit: $%.2f

💡 Tips:
- Track your daily spending
- Review category breakdown
- Set reminders for large purchases

Anything else I can help with?`, month, amount)
}

// parseBudgetAmount parses budget amount from natural language
func parseBudgetAmount(message string) (float64, bool) {
	re := regexp.MustCompile(`\$?(\d+(?:\.\d{1,2})?)`)
	matches := re.FindStringSubmatch(message)
	if matches == nil {
		return 0, false
	}
	amount, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, false
	}
	return amount, true
}
