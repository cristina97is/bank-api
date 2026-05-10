package router

import (
	"bank-api-go/internal/handler"
	"bank-api-go/internal/middleware"
	"github.com/gorilla/mux"
)

func New(h *handler.Handler, jwtSecret string) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/health", h.Health).Methods("GET")
	r.HandleFunc("/register", h.Register).Methods("POST")
	r.HandleFunc("/login", h.Login).Methods("POST")
	auth := r.PathPrefix("/").Subrouter()
	auth.Use(middleware.Auth(jwtSecret))
	auth.HandleFunc("/accounts", h.CreateAccount).Methods("POST")
	auth.HandleFunc("/accounts", h.GetAccounts).Methods("GET")
	auth.HandleFunc("/accounts/deposit", h.Deposit).Methods("POST")
	auth.HandleFunc("/accounts/withdraw", h.Withdraw).Methods("POST")
	auth.HandleFunc("/transfer", h.Transfer).Methods("POST")
	auth.HandleFunc("/cards", h.CreateCard).Methods("POST")
	auth.HandleFunc("/cards", h.GetCards).Methods("GET")
	auth.HandleFunc("/credits", h.CreateCredit).Methods("POST")
	auth.HandleFunc("/credits/{creditId}/schedule", h.GetCreditSchedule).Methods("GET")
	auth.HandleFunc("/analytics", h.Analytics).Methods("GET")
	auth.HandleFunc("/accounts/{accountId}/predict", h.Forecast).Methods("GET")
	return r
}
