package repository

import (
	"sync"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/models"
	"gorm.io/gorm/schema"
)

func TestScannedStructsValidInGORMSchema(t *testing.T) {
	structs := []any{
		&models.User{},
		&CustomerSummary{},
		&CustomerDetail{},
		&CustomerBill{},
		&BillSummary{},
		&BillDetail{},
		&PaymentListItem{},
		&PaymentBillDetail{},
		&PaymentDetail{},
		&ReportItem{},
		&ReceiptCustomerSummary{},
		&ReceiptBillSummary{},
	}

	for _, s := range structs {
		if _, err := schema.Parse(s, &sync.Map{}, schema.NamingStrategy{}); err != nil {
			t.Errorf("GORM schema.Parse failed for %T: %v", s, err)
		}
	}
}
