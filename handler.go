package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type PayRequest struct {
	ID     string `json:"id"`
	Amount int    `json:"amount"`
}

type PayResponse struct {
	Status string `json:"status"`
}

type Handler struct {
	svc *PaymentService
}

func NewHandler(svc *PaymentService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Pay(w http.ResponseWriter, r *http.Request) {
	var req PayRequest
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	err := h.svc.Pay(r.Context(), req.ID, req.Amount)

	if errors.Is(err, ErrInValidAmount) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err != nil {
		log.Println("pay failed:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	if err := json.NewEncoder(w).Encode(PayResponse{Status: "ok"}); err != nil {
		log.Println("write response:", err)
	}
}