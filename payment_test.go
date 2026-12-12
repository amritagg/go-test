package main

import (
	"errors"
	"testing"
)

type FakeRepo struct {
	saved []string
	err error
}

func (f *FakeRepo) Save(id string, amount int) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, id)
	return nil
}

func TestPay_SavesOnValidAmount(t *testing.T) {
	fake := &FakeRepo{}
	svc := NewPaymentService(fake)

	err := svc.Pay("txn1", 500)
	if err != nil {
		t.Fatalf("Expected no error got %v", err)
	}

	if len(fake.saved) != 1 {
		t.Fatalf("Expected 1 saved got %d", len(fake.saved))
	}
}

func TestPay_RejectsZeroAmount(t *testing.T) {
	fake := &FakeRepo{}
	svc := NewPaymentService(fake)

	err := svc.Pay("txn2", -1)
	if err == nil {
		t.Fatal("Expected an error, got nothing")
	}

	if len(fake.saved) != 0 {
		t.Fatalf("Expected 0 saved got %d", len(fake.saved))
	}
}

func TestPay_ReturnsRepoError(t *testing.T) {
	dbError := errors.New("db down")
	fake := &FakeRepo{err: dbError}
	svc := NewPaymentService(fake)

	err := svc.Pay("txn3", 500)

	if !errors.Is(err, dbError) {
		t.Fatalf("Expected db error, got %v", err)
	}
}