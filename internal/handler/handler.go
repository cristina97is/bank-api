package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bank-api-go/internal/middleware"
	"bank-api-go/internal/models"
	"bank-api-go/internal/service"
	"github.com/gorilla/mux"
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }
func respond(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func fail(w http.ResponseWriter, code int, msg string) {
	respond(w, code, map[string]string{"error": msg})
}
func decode(r *http.Request, dst any) error { return json.NewDecoder(r.Body).Decode(dst) }

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	res, err := h.svc.Register(r.Context(), req)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 201, res)
}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	res, err := h.svc.Login(r.Context(), req)
	if err != nil {
		fail(w, 401, err.Error())
		return
	}
	respond(w, 200, res)
}
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.CreateAccount(r.Context(), middleware.UserID(r))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 201, a)
}
func (h *Handler) GetAccounts(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.GetAccounts(r.Context(), middleware.UserID(r))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, a)
}
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	var req models.MoneyRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	if err := h.svc.Deposit(r.Context(), middleware.UserID(r), req); err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	var req models.MoneyRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	if err := h.svc.Withdraw(r.Context(), middleware.UserID(r), req); err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req models.TransferRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	if err := h.svc.Transfer(r.Context(), middleware.UserID(r), req); err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, map[string]string{"status": "ok"})
}
func (h *Handler) CreateCard(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCardRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	c, err := h.svc.CreateCard(r.Context(), middleware.UserID(r), req)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 201, c)
}
func (h *Handler) GetCards(w http.ResponseWriter, r *http.Request) {
	c, err := h.svc.GetCards(r.Context(), middleware.UserID(r))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, c)
}
func (h *Handler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCreditRequest
	if err := decode(r, &req); err != nil {
		fail(w, 400, "bad json")
		return
	}
	c, err := h.svc.CreateCredit(r.Context(), middleware.UserID(r), req)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 201, c)
}
func (h *Handler) GetCreditSchedule(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["creditId"]
	s, err := h.svc.GetCreditSchedule(r.Context(), middleware.UserID(r), id)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, s)
}
func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.Analytics(r.Context(), middleware.UserID(r))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, a)
}
func (h *Handler) Forecast(w http.ResponseWriter, r *http.Request) {
	accountID := mux.Vars(r)["accountId"]
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			days = n
		}
	}
	f, err := h.svc.Forecast(r.Context(), middleware.UserID(r), accountID, days)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	respond(w, 200, f)
}
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	respond(w, 200, map[string]string{"status": "ok"})
}
