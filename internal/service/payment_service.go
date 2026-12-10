package service

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/atozpw/go-billing-mobile-api/internal/repository"
)

type PaymentStore interface {
	FindByDateAndCashier(ctx context.Context, date, cashierID string) ([]repository.PaymentListItem, error)
	FindDetail(ctx context.Context, paymentID, cashierID string) (repository.PaymentDetail, bool, error)
	Store(ctx context.Context, params repository.StorePaymentParams) error
}

type ReceiptGeneratorFunc func(trxID string, billIDs []string) error

type PayInput struct {
	TrxID    string
	Cashier  string
	ClientIP string
	Amount   string
	Fee      string
	Total    string
	Bills    []repository.StorePaymentBill
}

type PaymentService struct {
	repo            PaymentStore
	generateReceipt ReceiptGeneratorFunc
	logWriter       io.Writer
	now             func() time.Time
}

func NewPaymentService(repo PaymentStore, generateReceipt ReceiptGeneratorFunc, logWriter io.Writer) *PaymentService {
	return &PaymentService{
		repo:            repo,
		generateReceipt: generateReceipt,
		logWriter:       logWriter,
		now:             time.Now,
	}
}

func (s *PaymentService) List(ctx context.Context, date, cashierID string) ([]repository.PaymentListItem, error) {
	return s.repo.FindByDateAndCashier(ctx, date, cashierID)
}

func (s *PaymentService) Detail(ctx context.Context, paymentID, cashierID string) (repository.PaymentDetail, bool, error) {
	return s.repo.FindDetail(ctx, paymentID, cashierID)
}

func (s *PaymentService) Pay(ctx context.Context, input PayInput) error {
	trxDate := s.now().Format("2006-01-02 15:04:05")

	err := s.repo.Store(ctx, repository.StorePaymentParams{
		TrxID:    input.TrxID,
		TrxDate:  trxDate,
		Cashier:  input.Cashier,
		ClientIP: input.ClientIP,
		Amount:   input.Amount,
		Fee:      input.Fee,
		Total:    input.Total,
		Bills:    input.Bills,
	})
	if err != nil {
		return err
	}

	if s.generateReceipt != nil {
		billIDs := make([]string, len(input.Bills))
		for i, b := range input.Bills {
			billIDs[i] = b.Id
		}
		if err := s.generateReceipt(input.TrxID, billIDs); err != nil && s.logWriter != nil {
			fmt.Fprintf(s.logWriter, "[%s] [PaymentService] Error generate receipt (id=%s): %v\n", s.now().Format("2006-01-02 15:04:05"), input.TrxID, err)
		}
	}

	return nil
}
