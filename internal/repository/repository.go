package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"bank-api-go/internal/models"
	"github.com/lib/pq"
)

type Repository struct{ DB *sql.DB }

func New(db *sql.DB) *Repository { return &Repository{DB: db} }
func IsUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

func (r *Repository) CreateUser(ctx context.Context, username, email, passwordHash string) (string, error) {
	var id string
	err := r.DB.QueryRowContext(ctx, `INSERT INTO users(username,email,password_hash) VALUES($1,$2,$3) RETURNING id`, username, email, passwordHash).Scan(&id)
	return id, err
}
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	u := &models.User{}
	err := r.DB.QueryRowContext(ctx, `SELECT id,username,email,password_hash,created_at FROM users WHERE email=$1`, email).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	return u, err
}
func (r *Repository) CreateAccount(ctx context.Context, userID, number string) (*models.Account, error) {
	a := &models.Account{}
	err := r.DB.QueryRowContext(ctx, `INSERT INTO accounts(user_id,number) VALUES($1,$2) RETURNING id,user_id,number,currency,balance,created_at`, userID, number).Scan(&a.ID, &a.UserID, &a.Number, &a.Currency, &a.Balance, &a.CreatedAt)
	return a, err
}
func (r *Repository) GetAccounts(ctx context.Context, userID string) ([]models.Account, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id,user_id,number,currency,balance,created_at FROM accounts WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Number, &a.Currency, &a.Balance, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func (r *Repository) AccountBelongsToUser(ctx context.Context, accountID, userID string) (bool, error) {
	var ok bool
	err := r.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM accounts WHERE id=$1 AND user_id=$2)`, accountID, userID).Scan(&ok)
	return ok, err
}
func (r *Repository) ChangeBalance(ctx context.Context, userID, accountID string, amount float64, txType, desc string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE accounts SET balance=balance+$1 WHERE id=$2 AND user_id=$3 AND balance+$1>=0`, amount, accountID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return errors.New("счет не найден или недостаточно средств")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO transactions(user_id,from_account_id,to_account_id,amount,type,description) VALUES($1,$2,$2,$3,$4,$5)`, userID, accountID, abs(amount), txType, desc)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *Repository) Transfer(ctx context.Context, userID, fromID, toID string, amount float64) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE accounts SET balance=balance-$1 WHERE id=$2 AND user_id=$3 AND balance>=$1`, amount, fromID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return errors.New("исходный счет не найден или недостаточно средств")
	}
	res, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance+$1 WHERE id=$2`, amount, toID)
	if err != nil {
		return err
	}
	n, _ = res.RowsAffected()
	if n != 1 {
		return errors.New("счет получателя не найден")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO transactions(user_id,from_account_id,to_account_id,amount,type,description) VALUES($1,$2,$3,$4,'transfer','transfer')`, userID, fromID, toID, amount)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (r *Repository) CreateCard(ctx context.Context, c models.Card, encNumber, encExpiry []byte, cvvHash string) (*models.Card, error) {
	pgpSecret := os.Getenv("PGP_SECRET")
	if pgpSecret == "" {
		return nil, errors.New("PGP_SECRET не задан в .env")
	}

	row := r.DB.QueryRowContext(
		ctx,
		`
		INSERT INTO cards (
			user_id,
			account_id,
			encrypted_number,
			encrypted_expiry,
			cvv_hash,
			number_hmac,
			expiry_hmac
		)
		VALUES (
			$1,
			$2,
			pgp_sym_encrypt($3, $4),
			pgp_sym_encrypt($5, $4),
			$6,
			$7,
			$8
		)
		RETURNING id, user_id, account_id, number_hmac, expiry_hmac, created_at
		`,
		c.UserID,
		c.AccountID,
		string(encNumber),
		pgpSecret,
		string(encExpiry),
		cvvHash,
		c.NumberHMAC,
		c.ExpiryHMAC,
	)

	out := &models.Card{}
	err := row.Scan(
		&out.ID,
		&out.UserID,
		&out.AccountID,
		&out.NumberHMAC,
		&out.ExpiryHMAC,
		&out.CreatedAt,
	)

	return out, err
}

func (r *Repository) GetCardsRaw(ctx context.Context, userID string) (*sql.Rows, error) {
	pgpSecret := os.Getenv("PGP_SECRET")
	if pgpSecret == "" {
		return nil, errors.New("PGP_SECRET не задан в .env")
	}

	return r.DB.QueryContext(
		ctx,
		`
		SELECT
			id,
			user_id,
			account_id,
			pgp_sym_decrypt(encrypted_number, $1) AS encrypted_number,
			pgp_sym_decrypt(encrypted_expiry, $1) AS encrypted_expiry,
			number_hmac,
			expiry_hmac,
			created_at
		FROM cards
		WHERE user_id = $2
		ORDER BY created_at DESC
		`,
		pgpSecret,
		userID,
	)
}

func (r *Repository) CreateCredit(ctx context.Context, cr models.Credit, schedule []models.PaymentSchedule) (*models.Credit, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out := &models.Credit{}
	err = tx.QueryRowContext(ctx, `INSERT INTO credits(user_id,account_id,principal,annual_rate,months,monthly_payment) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,user_id,account_id,principal,annual_rate,months,monthly_payment,status,created_at`, cr.UserID, cr.AccountID, cr.Principal, cr.AnnualRate, cr.Months, cr.MonthlyPayment).Scan(&out.ID, &out.UserID, &out.AccountID, &out.Principal, &out.AnnualRate, &out.Months, &out.MonthlyPayment, &out.Status, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET balance=balance+$1 WHERE id=$2 AND user_id=$3`, cr.Principal, cr.AccountID, cr.UserID)
	if err != nil {
		return nil, err
	}
	for _, s := range schedule {
		_, err = tx.ExecContext(ctx, `INSERT INTO payment_schedules(credit_id,payment_no,due_date,amount) VALUES($1,$2,$3,$4)`, out.ID, s.PaymentNo, s.DueDate, s.Amount)
		if err != nil {
			return nil, err
		}
	}
	return out, tx.Commit()
}
func (r *Repository) GetCreditSchedule(ctx context.Context, userID, creditID string) ([]models.PaymentSchedule, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT ps.id,ps.credit_id,ps.payment_no,ps.due_date,ps.amount,ps.paid,ps.penalty_applied,ps.paid_at FROM payment_schedules ps JOIN credits c ON c.id=ps.credit_id WHERE c.user_id=$1 AND c.id=$2 ORDER BY ps.payment_no`, userID, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.PaymentNo, &s.DueDate, &s.Amount, &s.Paid, &s.PenaltyApplied, &s.PaidAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func (r *Repository) ProcessOverdue(ctx context.Context) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE payment_schedules SET amount=amount*1.10, penalty_applied=true WHERE due_date<CURRENT_DATE AND paid=false AND penalty_applied=false`)
	return err
}

func (r *Repository) Analytics(ctx context.Context, userID string) (models.Analytics, error) {
	var a models.Analytics
	since := time.Now().AddDate(0, -1, 0)
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN type='deposit' THEN amount ELSE 0 END),0), COALESCE(SUM(CASE WHEN type IN ('withdraw','transfer','payment','credit_payment','penalty') THEN amount ELSE 0 END),0) FROM transactions WHERE user_id=$1 AND created_at>=$2`, userID, since).Scan(&a.Income, &a.Expense)
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(monthly_payment),0), COUNT(*) FROM credits WHERE user_id=$1 AND status='active'`, userID).Scan(&a.CreditLoad, &a.ActiveCredits)
	return a, nil
}
func (r *Repository) Forecast(ctx context.Context, userID, accountID string, days int) (models.Forecast, error) {
	var f models.Forecast
	f.AccountID = accountID
	f.Days = days
	err := r.DB.QueryRowContext(ctx, `SELECT balance FROM accounts WHERE id=$1 AND user_id=$2`, accountID, userID).Scan(&f.CurrentBalance)
	if err != nil {
		return f, err
	}
	var planned float64
	_ = r.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(ps.amount),0) FROM payment_schedules ps JOIN credits c ON c.id=ps.credit_id WHERE c.account_id=$1 AND c.user_id=$2 AND ps.paid=false AND ps.due_date <= CURRENT_DATE + ($3 || ' days')::interval`, accountID, userID, days).Scan(&planned)
	f.PredictedBalance = f.CurrentBalance - planned
	return f, nil
}
func (r *Repository) GetCBRateCacheKey() string { return fmt.Sprint("rate") }
