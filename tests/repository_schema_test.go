package tests

import (
	"sync"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/models"
	"gorm.io/gorm/schema"
)

func TestScannedStructsValidInGORMSchema(t *testing.T) {
	structs := []any{
		&models.User{},
		&repository.CustomerSummary{},
		&repository.CustomerDetail{},
		&repository.CustomerBill{},
		&repository.BillSummary{},
		&repository.BillDetail{},
		&repository.PaymentListItem{},
		&repository.PaymentBillDetail{},
		&repository.PaymentDetail{},
		&repository.ReportItem{},
		&repository.ReceiptCustomerSummary{},
		&repository.ReceiptBillSummary{},
	}

	for _, s := range structs {
		if _, err := schema.Parse(s, &sync.Map{}, schema.NamingStrategy{}); err != nil {
			t.Errorf("GORM schema.Parse failed for %T: %v", s, err)
		}
	}
}
