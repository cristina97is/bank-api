package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"bank-api-go/internal/config"
	"bank-api-go/internal/models"
	"bank-api-go/internal/repository"
	bankcrypto "bank-api-go/pkg/crypto"
	"bank-api-go/pkg/validator"

	"github.com/beevik/etree"
	"github.com/go-mail/mail/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Service struct {
	repo *repository.Repository
	cfg  config.Config
	log  *logrus.Logger
}

func New(repo *repository.Repository, cfg config.Config, log *logrus.Logger) *Service {
	return &Service{repo: repo, cfg: cfg, log: log}
}

func (s *Service) Register(ctx context.Context, req models.RegisterRequest) (models.AuthResponse, error) {
	if req.Username == "" {
		return models.AuthResponse{}, errors.New("username обязателен")
	}
	if err := validator.Email(req.Email); err != nil {
		return models.AuthResponse{}, errors.New("некорректный email")
	}
	if err := validator.Password(req.Password); err != nil {
		return models.AuthResponse{}, err
	}

	hash, err := bankcrypto.HashPassword(req.Password)
	if err != nil {
		return models.AuthResponse{}, err
	}

	id, err := s.repo.CreateUser(ctx, req.Username, req.Email, hash)
	if repository.IsUniqueViolation(err) {
		return models.AuthResponse{}, errors.New("email или username уже используется")
	}
	if err != nil {
		return models.AuthResponse{}, err
	}

	token, err := s.GenerateJWT(id)
	return models.AuthResponse{Token: token, UserID: id}, err
}

func (s *Service) Login(ctx context.Context, req models.LoginRequest) (models.AuthResponse, error) {
	u, err := s.repo.GetUserByEmail(ctx, req.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return models.AuthResponse{}, errors.New("неверный email или пароль")
	}
	if err != nil {
		return models.AuthResponse{}, err
	}

	if err := bankcrypto.CheckPassword(u.PasswordHash, req.Password); err != nil {
		return models.AuthResponse{}, errors.New("неверный email или пароль")
	}

	token, err := s.GenerateJWT(u.ID)
	return models.AuthResponse{Token: token, UserID: u.ID}, err
}

func (s *Service) GenerateJWT(userID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func (s *Service) JWTSecret() string {
	return s.cfg.JWTSecret
}

func (s *Service) CreateAccount(ctx context.Context, userID string) (*models.Account, error) {
	return s.repo.CreateAccount(ctx, userID, "40817"+time.Now().Format("20060102150405"))
}

func (s *Service) GetAccounts(ctx context.Context, userID string) ([]models.Account, error) {
	return s.repo.GetAccounts(ctx, userID)
}

func (s *Service) Deposit(ctx context.Context, userID string, req models.MoneyRequest) error {
	if err := validator.PositiveAmount(req.Amount); err != nil {
		return err
	}
	return s.repo.ChangeBalance(ctx, userID, req.AccountID, req.Amount, "deposit", "deposit")
}

func (s *Service) Withdraw(ctx context.Context, userID string, req models.MoneyRequest) error {
	if err := validator.PositiveAmount(req.Amount); err != nil {
		return err
	}
	return s.repo.ChangeBalance(ctx, userID, req.AccountID, -req.Amount, "withdraw", "withdraw")
}

func (s *Service) Transfer(ctx context.Context, userID string, req models.TransferRequest) error {
	if err := validator.PositiveAmount(req.Amount); err != nil {
		return err
	}
	return s.repo.Transfer(ctx, userID, req.FromAccountID, req.ToAccountID, req.Amount)
}

func (s *Service) CreateCard(ctx context.Context, userID string, req models.CreateCardRequest) (*models.Card, error) {
	ok, err := s.repo.AccountBelongsToUser(ctx, req.AccountID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("нет доступа к счету")
	}

	number := bankcrypto.GenerateCardNumber()
	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")
	cvv := bankcrypto.GenerateCVV()

	cvvHash, err := bankcrypto.HashCVV(cvv)
	if err != nil {
		return nil, err
	}

	encNum := []byte(number)
	encExp := []byte(expiry)

	c := models.Card{
		UserID:     userID,
		AccountID: req.AccountID,
		NumberHMAC: bankcrypto.ComputeHMAC(
			number,
			[]byte(s.cfg.HMACSecret),
		),
		ExpiryHMAC: bankcrypto.ComputeHMAC(
			expiry,
			[]byte(s.cfg.HMACSecret),
		),
	}

	out, err := s.repo.CreateCard(ctx, c, encNum, encExp, cvvHash)
	if err != nil {
		return nil, err
	}

	out.Number = number
	out.Expiry = expiry

	return out, nil
}

func (s *Service) GetCards(ctx context.Context, userID string) ([]models.Card, error) {
	rows, err := s.repo.GetCardsRaw(ctx, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Card

	for rows.Next() {
		var c models.Card

		if err := rows.Scan(
			&c.ID,
			&c.UserID,
			&c.AccountID,
			&c.Number,
			&c.Expiry,
			&c.NumberHMAC,
			&c.ExpiryHMAC,
			&c.CreatedAt,
		); err != nil {
			return nil, err
		}

		out = append(out, c)
	}

	return out, rows.Err()
}

func (s *Service) CreateCredit(ctx context.Context, userID string, req models.CreateCreditRequest) (*models.Credit, error) {
	ok, err := s.repo.AccountBelongsToUser(ctx, req.AccountID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("нет доступа к счету")
	}

	rate, err := s.GetCentralBankRate(ctx)
	if err != nil {
		s.log.Warn(err)
		rate = 21.0
	}

	monthly := annuity(req.Principal, rate, req.Months)

	schedule := make([]models.PaymentSchedule, 0, req.Months)
	for i := 1; i <= req.Months; i++ {
		schedule = append(schedule, models.PaymentSchedule{
			PaymentNo: i,
			DueDate:   time.Now().AddDate(0, i, 0),
			Amount:    monthly,
		})
	}

	cr := models.Credit{
		UserID:         userID,
		AccountID:      req.AccountID,
		Principal:      req.Principal,
		AnnualRate:     rate,
		Months:         req.Months,
		MonthlyPayment: monthly,
	}

	return s.repo.CreateCredit(ctx, cr, schedule)
}

func annuity(principal, annualRate float64, months int) float64 {
	m := annualRate / 100 / 12
	return math.Round((principal*m*math.Pow(1+m, float64(months))/(math.Pow(1+m, float64(months))-1))*100) / 100
}

func (s *Service) GetCreditSchedule(ctx context.Context, userID, creditID string) ([]models.PaymentSchedule, error) {
	return s.repo.GetCreditSchedule(ctx, userID, creditID)
}

func (s *Service) ProcessOverdue(ctx context.Context) error {
	s.log.Info("processing overdue credit payments")
	return s.repo.ProcessOverdue(ctx)
}

func (s *Service) Analytics(ctx context.Context, userID string) (models.Analytics, error) {
	return s.repo.Analytics(ctx, userID)
}

func (s *Service) Forecast(ctx context.Context, userID, accountID string, days int) (models.Forecast, error) {
	if days < 1 || days > 365 {
		return models.Forecast{}, errors.New("период прогноза должен быть от 1 до 365 дней")
	}
	return s.repo.Forecast(ctx, userID, accountID, days)
}

func (s *Service) SendPaymentEmail(to string, amount float64) error {
	m := mail.NewMessage()
	m.SetHeader("From", s.cfg.SMTPFrom)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Платеж успешно проведен")
	m.SetBody("text/html", fmt.Sprintf("<h1>Спасибо за оплату!</h1><p>Сумма: <b>%.2f RUB</b></p>", amount))

	d := mail.NewDialer(s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPUser, s.cfg.SMTPPass)

	if err := d.DialAndSend(m); err != nil {
		s.log.WithError(err).Error("SMTP error")
		return errors.New("email sending failed")
	}

	return nil
}

func (s *Service) GetCentralBankRate(ctx context.Context) (float64, error) {
	body := buildSOAPRequest()

	raw, err := sendCBR(ctx, body)
	if err != nil {
		return 0, err
	}

	rate, err := parseCBR(raw)
	if err != nil {
		return 0, err
	}

	return rate + 5, nil
}

func buildSOAPRequest() string {
	from := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	to := time.Now().Format("2006-01-02")

	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?><soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope"><soap12:Body><KeyRate xmlns="http://web.cbr.ru/"><fromDate>%s</fromDate><ToDate>%s</ToDate></KeyRate></soap12:Body></soap12:Envelope>`, from, to)
}

func sendCBR(ctx context.Context, soap string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBuffer([]byte(soap)),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса ЦБ РФ: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ЦБ РФ вернул статус %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func parseCBR(raw []byte) (float64, error) {
	doc := etree.NewDocument()

	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, err
	}

	els := doc.FindElements("//diffgram/KeyRate/KR")
	if len(els) == 0 {
		return 0, errors.New("данные по ставке не найдены")
	}

	rateEl := els[0].FindElement("./Rate")
	if rateEl == nil {
		return 0, errors.New("тег Rate отсутствует")
	}

	var rate float64
	if _, err := fmt.Sscanf(rateEl.Text(), "%f", &rate); err != nil {
		return 0, err
	}

	return rate, nil
}

func NewRequestID() string {
	return uuid.NewString()
}