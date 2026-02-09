# Finance API - Complete User Manual

## 📋 Table of Contents
1. [Overview](#overview)
2. [Features](#features)
3. [Installation](#installation)
4. [Environment Variables](#environment-variables)
5. [API Authentication](#api-authentication)
6. [API Endpoints](#api-endpoints)
7. [Currency Support](#currency-support)
8. [Examples](#examples)
9. [Security](#security)
10. [License](#license)

---

## 📖 Overview

A comprehensive Finance API built with Go/Golang, Gin framework, and MongoDB. Features include multi-currency support (IDR priority), account management, recurring transactions, bill reminders, investment tracking, debt management, and AI-powered spending insights.

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🔐 **Authentication** | JWT-based auth with secure token management |
| 💱 **Multi-Currency** | IDR (primary), USD, EUR, GBP, JPY, SGD, MYR, AUD |
| 🏦 **Account Management** | Bank accounts, wallets, credit cards, cash |
| 🔄 **Recurring Transactions** | Auto-generate daily/weekly/monthly transactions |
| 📅 **Bill Reminders** | Track bills, overdue alerts, payment history |
| 📈 **Investment Tracking** | Stocks, crypto, bonds, ETFs portfolio |
| 💳 **Debt Management** | Loans, credit cards, payoff calculations |
| 🧠 **Spending Insights** | AI-powered trends, anomalies, health scores |
| 🎯 **Savings Goals** | Track progress towards financial goals |
| 💾 **Offline Support** | Caching and sync queue for offline access |
| 🔒 **Security** | Rate limiting, bcrypt, input sanitization |

---

## 🛠 Installation

### Prerequisites
- Go 1.19+
- MongoDB 4.4+
- Git

### Setup

```bash
# Clone the repository
git clone https://github.com/yourusername/financeapi.git
cd financeapi

# Install dependencies
go mod tidy

# Set up environment variables
cp .env.example .env
# Edit .env with your configuration

# Run the server
go run main.go
```

The server will start at `http://localhost:8080`

---

## 🔑 Environment Variables

Create a `.env` file in the root directory:

```env
# Server
PORT=8080
ENV=development

# MongoDB
MONGODB_URI=mongodb://localhost:27017
DB_NAME=mydb

# JWT (IMPORTANT: Change this in production!)
JWT_SECRET=your-super-secret-jwt-key-min-32-characters!

# DeepSeek AI (for Chatbot)
DEEPSEEK_API_KEY=your-deepseek-api-key

# Exchange Rate API (optional - for live rates)
EXCHANGE_RATE_API_KEY=your-exchange-rate-api-key

# Rate Limiting
RATE_LIMIT_REQUESTS=5
RATE_LIMIT_WINDOW=60
```

---

## 🔐 API Authentication

All protected endpoints require a JWT token in the Authorization header.

### Login
```bash
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "yourpassword123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 7200
}
```

### Register
```bash
POST /auth/register
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "SecurePass123"
}
```

### Using the Token
Include the token in all subsequent requests:
```bash
curl -X GET http://localhost:8080/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## 📡 API Endpoints

### 📁 Authentication (`/auth`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/login` | User login |
| POST | `/auth/register` | User registration |
| POST | `/auth/logout` | Logout (requires auth) |

---

### 👤 User (`/profile`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/profile` | Get user profile (requires auth) |

---

### 💰 Transactions (`/transaction`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/transaction/new` | Create transaction (requires auth) |
| GET | `/transaction` | List all transactions (requires auth) |
| GET | `/transaction/:id` | Get transaction by ID (requires auth) |
| PATCH | `/transaction/:id` | Update transaction (requires auth) |
| DELETE | `/transaction/delete/:id` | Delete transaction (requires auth) |
| GET | `/transaction/filter` | Filter by category (requires auth) |
| GET | `/transaction/getMonthly` | Monthly report (requires auth) |
| GET | `/transaction/getReport` | Financial report (requires auth) |

**Create Transaction Example:**
```bash
POST /transaction/new
Authorization: Bearer TOKEN

{
  "name": "Groceries",
  "amount": 150000,
  "category": "food",
  "type": "expense",
  "date": "2024-01-15"
}
```

---

### 💱 Currency (`/currency`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/currency` | List supported currencies (requires auth) |
| GET | `/currency/rate/:from/:to` | Get exchange rate (requires auth) |
| POST | `/currency/convert` | Convert amount (requires auth) |
| GET | `/currency/preferences` | Get user's currency preferences (requires auth) |
| PUT | `/currency/preferences/default` | Set default currency (requires auth) |
| POST | `/currency/preferences/add` | Add currency (requires auth) |

**Convert Currency Example:**
```bash
POST /currency/convert
Authorization: Bearer TOKEN

{
  "from_currency": "USD",
  "to_currency": "IDR",
  "amount": 100
}
```

**Response:**
```json
{
  "from_currency": "USD",
  "to_currency": "IDR",
  "original_amount": 100,
  "converted_amount": 1565000,
  "rate": 15650
}
```

---

### 🏦 Accounts (`/account`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/account` | Create account (requires auth) |
| GET | `/account` | List all accounts (requires auth) |
| GET | `/account/:id` | Get account details (requires auth) |
| GET | `/account/type/:type` | Get accounts by type (requires auth) |
| PATCH | `/account/:id` | Update account (requires auth) |
| PATCH | `/account/:id/balance` | Update balance (requires auth) |
| POST | `/account/transfer` | Transfer between accounts (requires auth) |
| DELETE | `/account/:id` | Delete account (requires auth) |
| GET | `/account/summary` | Get financial summary (requires auth) |
| GET | `/account/groups` | List account groups (requires auth) |
| POST | `/account/groups` | Create account group (requires auth) |

**Create Account Example:**
```bash
POST /account
Authorization: Bearer TOKEN

{
  "name": "BCA Savings",
  "type": "bank",
  "institution": "Bank Central Asia",
  "account_number": "1234567890",
  "currency": "IDR",
  "initial_balance": 5000000
}
```

**Transfer Example:**
```bash
POST /account/transfer
Authorization: Bearer TOKEN

{
  "from_account_id": "507f1f77bcf86cd799439011",
  "to_account_id": "507f1f77bcf86cd799439012",
  "amount": 1000000,
  "note": "Monthly savings transfer"
}
```

**Account Types:** `bank`, `wallet`, `cash`, `credit`, `savings`, `investment`

---

### 🔄 Recurring Transactions (`/recurring`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/recurring` | Create recurring transaction (requires auth) |
| GET | `/recurring` | List all recurring (requires auth) |
| GET | `/recurring/active` | List active recurring (requires auth) |
| GET | `/recurring/due` | List due recurring (requires auth) |
| GET | `/recurring/:id` | Get details (requires auth) |
| PATCH | `/recurring/:id` | Update recurring (requires auth) |
| DELETE | `/recurring/:id` | Delete recurring (requires auth) |
| POST | `/recurring/process` | Process due transactions (requires auth) |
| POST | `/recurring/:id/skip` | Skip next run (requires auth) |
| POST | `/recurring/:id/pause` | Pause recurring (requires auth) |
| POST | `/recurring/:id/resume` | Resume recurring (requires auth) |
| GET | `/recurring/summary` | Get summary (requires auth) |

**Create Recurring Example:**
```bash
POST /recurring
Authorization: Bearer TOKEN

{
  "name": "Netflix Subscription",
  "amount": 15.99,
  "currency": "USD",
  "category": "entertainment",
  "type": "expense",
  "frequency": "monthly",
  "day_of_month": 15,
  "auto_create": true,
  "skip_weekends": true
}
```

**Frequencies:** `daily`, `weekly`, `biweekly`, `monthly`, `quarterly`, `yearly`

---

### 📅 Bill Reminders (`/bill`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/bill` | Create bill reminder (requires auth) |
| GET | `/bill` | List all bills (requires auth) |
| GET | `/bill/due` | List due bills (requires auth) |
| GET | `/bill/overdue` | List overdue bills (requires auth) |
| GET | `/bill/:id` | Get bill details (requires auth) |
| PATCH | `/bill/:id` | Update bill (requires auth) |
| POST | `/bill/:id/pay` | Mark as paid (requires auth) |
| DELETE | `/bill/:id` | Delete bill (requires auth) |
| GET | `/bill/summary` | Get bill summary (requires auth) |
| GET | `/bill/:id/history` | Get payment history (requires auth) |

**Create Bill Reminder Example:**
```bash
POST /bill
Authorization: Bearer TOKEN

{
  "name": "PLN Electricity",
  "amount": 500000,
  "currency": "IDR",
  "category": "utilities",
  "pay_to": "PT PLN",
  "billing_cycle": "monthly",
  "day_of_month": 1,
  "remind_days_before": 3
}
```

**Billing Cycles:** `monthly`, `quarterly`, `yearly`

---

### 📈 Investments (`/investment`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/investment` | Add investment (requires auth) |
| GET | `/investment` | List all investments (requires auth) |
| GET | `/investment/:id` | Get investment details (requires auth) |
| GET | `/investment/type/:type` | Get by type (requires auth) |
| PATCH | `/investment/:id/price` | Update price (requires auth) |
| DELETE | `/investment/:id` | Delete investment (requires auth) |
| GET | `/investment/summary` | Get portfolio summary (requires auth) |

**Create Investment Example:**
```bash
POST /investment
Authorization: Bearer TOKEN

{
  "name": "Apple Inc.",
  "symbol": "AAPL",
  "type": "stock",
  "quantity": 10,
  "average_cost": 175.50,
  "current_price": 185.00,
  "currency": "USD",
  "exchange": "NASDAQ"
}
```

**Investment Types:** `stock`, `crypto`, `bond`, `mutual_fund`, `etf`, `real_estate`, `commodity`, `other`

---

### 💳 Debt (`/debt`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/debt` | Add debt (requires auth) |
| GET | `/debt` | List all debts (requires auth) |
| GET | `/debt/:id` | Get debt details (requires auth) |
| POST | `/debt/:id/pay` | Make payment (requires auth) |
| DELETE | `/debt/:id` | Delete debt (requires auth) |
| GET | `/debt/summary` | Get debt summary (requires auth) |

**Create Debt Example:**
```bash
POST /debt
Authorization: Bearer TOKEN

{
  "name": "Kartu Kredit BCA",
  "type": "credit_card",
  "creditor": "Bank Central Asia",
  "original_amount": 10000000,
  "current_balance": 5000000,
  "interest_rate": 2.5,
  "payment_amount": 500000,
  "payment_frequency": "monthly",
  "currency": "IDR"
}
```

**Debt Types:** `credit_card`, `loan`, `mortgage`, `personal`, `student`, `other`

---

### 🧠 Spending Insights (`/insights`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/insights` | List user insights (requires auth) |
| POST | `/insights/:id/read` | Mark as read (requires auth) |
| POST | `/insights/:id/action` | Mark as actioned (requires auth) |
| GET | `/insights/health` | Get financial health score (requires auth) |

**Insight Types:**
- `trend` - Spending trends
- `anomaly` - Unusual spending
- `recommendation` - AI suggestions
- `warning` - Budget warnings
- `milestone` - Financial milestones

---

### 🎯 Savings Goals (`/savings_goal`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/savings_goal` | Create savings goal (requires auth) |
| GET | `/savings_goal` | List all goals (requires auth) |
| GET | `/savings_goal/:id` | Get goal details (requires auth) |
| PATCH | `/savings_goal/:id` | Update goal (requires auth) |
| POST | `/savings_goal/:id/contribute` | Add contribution (requires auth) |
| GET | `/savings_goal/:id/contributions` | Get contributions (requires auth) |
| DELETE | `/savings_goal/:id` | Delete goal (requires auth) |
| GET | `/savings_goal/summary` | Get savings summary (requires auth) |

**Create Savings Goal Example:**
```bash
POST /savings_goal
Authorization: Bearer TOKEN

{
  "name": "Vacation to Japan",
  "description": "Trip to Tokyo and Kyoto",
  "target_amount": 15000000,
  "currency": "IDR",
  "target_date": "2025-06-01",
  "category": "travel",
  "priority": 1
}
```

---

### 💬 Chatbot (`/chatbot`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/chatbot/message` | Send message to chatbot (requires auth) |
| GET | `/chatbot/history` | Get conversation history (requires auth) |
| GET | `/chatbot/summary` | Get financial summary (requires auth) |
| GET | `/chatbot/ask` | Quick ask endpoint (requires auth) |
| DELETE | `/chatbot/clear` | Clear conversation (requires auth) |

**Chatbot Example:**
```bash
POST /chatbot/message
Authorization: Bearer TOKEN

{
  "message": "How much did I spend on food this month?"
}
```

**Chatbot can:**
- Answer financial questions
- Create transactions naturally ("I spent 50k on groceries")
- Set budgets ("Set a 500k budget for food")
- Analyze spending patterns
- Provide financial advice

---

## 💱 Currency Support

### Default Currency: **IDR (Indonesian Rupiah)**

| Currency | Code | Symbol | Decimal Places |
|----------|------|--------|----------------|
| Indonesian Rupiah | IDR | Rp | 0 |
| US Dollar | USD | $ | 2 |
| Euro | EUR | € | 2 |
| British Pound | GBP | £ | 2 |
| Japanese Yen | JPY | ¥ | 0 |
| Singapore Dollar | SGD | S$ | 2 |
| Malaysian Ringgit | MYR | RM | 2 |
| Australian Dollar | AUD | A$ | 2 |

### Currency Formatting
- **IDR**: Rp 1.500.000
- **USD**: $1,500.00
- **EUR**: €1.500,00

---

## 📊 Examples

### Complete Workflow Example

```bash
# 1. Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Save the token
TOKEN="your_jwt_token"

# 2. Set default currency to IDR
curl -X PUT http://localhost:8080/currency/preferences/default \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"currency_code":"IDR"}'

# 3. Create a bank account
curl -X POST http://localhost:8080/account \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "BCA Savings",
    "type": "bank",
    "institution": "Bank Central Asia",
    "currency": "IDR",
    "initial_balance": 5000000
  }'

# 4. Add monthly income recurring
curl -X POST http://localhost:8080/recurring \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Salary",
    "amount": 10000000,
    "type": "income",
    "frequency": "monthly",
    "day_of_month": 25
  }'

# 5. Add bill reminder
curl -X POST http://localhost:8080/bill \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Internet Bill",
    "amount": 350000,
    "billing_cycle": "monthly",
    "day_of_month": 15,
    "remind_days_before": 3
  }'

# 6. Check financial health
curl -X GET http://localhost:8080/insights/health \
  -H "Authorization: Bearer $TOKEN"

# 7. Ask chatbot for advice
curl -X POST http://localhost:8080/chatbot/message \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message":"How should I save for a 50 million rupiah goal?"}'
```

---

## 🔒 Security Features

### Implemented Security Measures

| Feature | Description |
|---------|-------------|
| **JWT Authentication** | Secure token-based auth with 2-hour expiration |
| **Rate Limiting** | 5 requests per minute to prevent abuse |
| **Password Hashing** | bcrypt hashing (never store plain text) |
| **Input Sanitization** | MongoDB injection protection |
| **Input Validation** | Email, password strength, username validation |
| **Generic Error Messages** | Prevent user enumeration attacks |
| **HTTPS** | Use in production (configure reverse proxy) |

### Security Best Practices

1. **Set strong JWT_SECRET** in environment variables
2. **Use HTTPS** in production
3. **Keep API keys** secret (use environment variables)
4. **Regularly update** dependencies
5. **Monitor logs** for suspicious activity

---

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

---

## 📁 Project Structure

```
financeapi/
├── main.go                          # Application entry point
├── go.mod                           # Go module file
├── go.sum                           # Dependency checksums
├── .env                             # Environment variables (create this)
├── .env.example                     # Environment template
├── essentials/
│   ├── auth/
│   │   └── authentication.go       # JWT auth middleware
│   ├── config/
│   │   └── db.go                   # MongoDB connection
│   ├── handler/                    # HTTP handlers
│   │   ├── AccountHandler.go
│   │   ├── BillReminderHandler.go
│   │   ├── ChatbotHandler.go
│   │   ├── CurrencyHandler.go
│   │   ├── DebtHandler.go
│   │   ├── InvestmentHandler.go
│   │   ├── RecurringTransactionHandler.go
│   │   ├── SavingsGoalHandler.go
│   │   └── SpendingInsightHandler.go
│   ├── middleware/
│   │   └── ratelimit.go            # Rate limiting
│   ├── models/                     # Data models
│   │   ├── Account.go
│   │   ├── BillReminder.go
│   │   ├── Currency.go
│   │   ├── Debt.go
│   │   ├── Investment.go
│   │   ├── RecurringTransaction.go
│   │   ├── SavingsGoal.go
│   │   └── SpendingInsight.go
│   ├── services/                   # Business logic
│   │   ├── AccountService.go
│   │   ├── BillReminderService.go
│   │   ├── CacheService.go
│   │   ├── ChatbotService.go
│   │   ├── CurrencyService.go
│   │   ├── DebtService.go
│   │   ├── InvestmentService.go
│   │   ├── RecurringTransactionService.go
│   │   ├── SavingsGoalService.go
│   │   └── SpendingInsightService.go
│   └── utils/
│       ├── mongo_security.go       # MongoDB injection protection
│       └── security.go             # Password hashing, validation
```

---

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

Documentation**: embedded within the code

---

**Built with ❤️ for Indonesian users with 💱 IDR support as priority**
