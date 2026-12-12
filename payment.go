package main

import (
	"context"
	"errors"
)

var ErrInValidAmount = errors.New("invalid amount")

type Repo interface {
	Save(ctx context.Context, id string, amount int) error
}

type PaymentService struct {
	repo Repo
}

func NewPaymentService(r Repo) *PaymentService {
	return &PaymentService{repo: r}
}

func (p *PaymentService) Pay(ctx context.Context, id string, amount int) error {
	if amount <= 0 {
		return ErrInValidAmount
	}
	return p.repo.Save(ctx, id, amount)
}