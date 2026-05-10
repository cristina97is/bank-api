package models

import "time"

type User struct {
	ID, Username, Email, PasswordHash string
	CreatedAt                         time.Time
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type AuthResponse struct {
	Token  string `json:"token"`
	UserID string `json:"user_id"`
}

type Account struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Number    string    `json:"number"`
	Currency  string    `json:"currency"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}
type CreateAccountRequest struct{}
type MoneyRequest struct {
	AccountID string  `json:"account_id"`
	Amount    float64 `json:"amount"`
}
type TransferRequest struct {
	FromAccountID string  `json:"from_account_id"`
	ToAccountID   string  `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

type Card struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	AccountID  string    `json:"account_id"`
	Number     string    `json:"number,omitempty"`
	Expiry     string    `json:"expiry,omitempty"`
	CVVHash    string    `json:"-"`
	NumberHMAC string    `json:"number_hmac,omitempty"`
	ExpiryHMAC string    `json:"expiry_hmac,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
type CreateCardRequest struct {
	AccountID string `json:"account_id"`
}
type PaymentRequest struct {
	CardID      string  `json:"card_id"`
	AccountID   string  `json:"account_id"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}

type Credit struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	AccountID      string    `json:"account_id"`
	Principal      float64   `json:"principal"`
	AnnualRate     float64   `json:"annual_rate"`
	Months         int       `json:"months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}
type CreateCreditRequest struct {
	AccountID string  `json:"account_id"`
	Principal float64 `json:"principal"`
	Months    int     `json:"months"`
}
type PaymentSchedule struct {
	ID             string     `json:"id"`
	CreditID       string     `json:"credit_id"`
	PaymentNo      int        `json:"payment_no"`
	DueDate        time.Time  `json:"due_date"`
	Amount         float64    `json:"amount"`
	Paid           bool       `json:"paid"`
	PenaltyApplied bool       `json:"penalty_applied"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

type Analytics struct {
	Income        float64 `json:"income"`
	Expense       float64 `json:"expense"`
	CreditLoad    float64 `json:"credit_load"`
	ActiveCredits int     `json:"active_credits"`
}
type Forecast struct {
	AccountID        string  `json:"account_id"`
	Days             int     `json:"days"`
	CurrentBalance   float64 `json:"current_balance"`
	PredictedBalance float64 `json:"predicted_balance"`
}
