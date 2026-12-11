package tests

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
)

type fakePaymentStore struct {
	storeErr    error
	savedParams repository.StorePaymentParams
}

func (f *fakePaymentStore) FindByDateAndCashier(_ context.Context, _, _ string) ([]repository.PaymentListItem, error) {
	return nil, nil
}

func (f *fakePaymentStore) FindDetail(_ context.Context, _, _ string) (repository.PaymentDetail, bool, error) {
	return repository.PaymentDetail{}, false, nil
}

func (f *fakePaymentStore) Store(_ context.Context, params repository.StorePaymentParams) error {
	f.savedParams = params
	return f.storeErr
}

func TestPaymentServicePay(t *testing.T) {
	t.Run("commits payment and generates receipt", func(t *testing.T) {
		store := &fakePaymentStore{}
		var gotTrxID string
		var gotBills []string

		svc := service.NewPaymentService(store, func(trxID string, billIDs []string) error {
			gotTrxID = trxID
			gotBills = billIDs
			return nil
		}, &bytes.Buffer{})

		err := svc.Pay(context.Background(), service.PayInput{
			TrxID:    "TRX-100",
			Cashier:  "kasir01",
			ClientIP: "127.0.0.1",
			Amount:   "50000",
			Fee:      "3000",
			Total:    "53000",
			Bills:    []repository.StorePaymentBill{{Id: "B1", Amount: "50000"}},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotTrxID != "TRX-100" || len(gotBills) != 1 || gotBills[0] != "B1" {
			t.Fatalf("unexpected receipt generator call: trxID=%q bills=%v", gotTrxID, gotBills)
		}
	})

	t.Run("skips receipt when store fails", func(t *testing.T) {
		store := &fakePaymentStore{storeErr: repository.ErrBillUnavailable}
		called := false
		svc := service.NewPaymentService(store, func(string, []string) error {
			called = true
			return nil
		}, &bytes.Buffer{})

		err := svc.Pay(context.Background(), service.PayInput{
			TrxID: "TRX-101",
			Bills: []repository.StorePaymentBill{{Id: "B1", Amount: "50000"}},
		})
		if !errors.Is(err, repository.ErrBillUnavailable) {
			t.Fatalf("expected ErrBillUnavailable, got %v", err)
		}
		if called {
			t.Fatalf("expected receipt generator not to be called on payment error")
		}
	})

	t.Run("receipt error is logged without failing payment", func(t *testing.T) {
		store := &fakePaymentStore{}
		var logBuf bytes.Buffer
		svc := service.NewPaymentService(store, func(string, []string) error {
			return errors.New("disk full")
		}, &logBuf)

		err := svc.Pay(context.Background(), service.PayInput{
			TrxID: "TRX-102",
			Bills: []repository.StorePaymentBill{{Id: "B1", Amount: "50000"}},
		})
		if err != nil {
			t.Fatalf("expected nil error when only receipt generation fails, got %v", err)
		}
		if logBuf.Len() == 0 {
			t.Fatalf("expected receipt error to be written to logWriter")
		}
	})
}
