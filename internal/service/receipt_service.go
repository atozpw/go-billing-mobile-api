package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/atozpw/go-billing-mobile-api/helpers"
	"github.com/atozpw/go-billing-mobile-api/internal/receipt"
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/whatsapp"
)

var (
	ErrPaymentNotFound      = errors.New("data pembayaran tidak ditemukan")
	ErrWhatsappTextDelivery = errors.New("gagal mengirim pesan whatsapp")
	ErrWhatsappFileDelivery = errors.New("gagal mengirim file bukti pembayaran ke whatsapp")
)

type ReceiptStore interface {
	FindCustomerSummary(ctx context.Context, trxID string) (repository.ReceiptCustomerSummary, bool, error)
	FindBillSummaries(ctx context.Context, trxID string) ([]repository.ReceiptBillSummary, error)
	FindServiceFee(ctx context.Context, trxID string) (string, error)
}

type WhatsAppSender interface {
	SendText(ctx context.Context, number, message string) error
	SendFileFromURL(ctx context.Context, number, fileURL, filename string) error
	SendImageFromURL(ctx context.Context, number, imageURL, caption string) error
}

type ReceiptService struct {
	repo           ReceiptStore
	wa             WhatsAppSender
	profile        receipt.Profile
	storageBaseURL string
	sendDelay      time.Duration
}

func NewReceiptService(repo ReceiptStore, wa WhatsAppSender, profile receipt.Profile, storageBaseURL string) *ReceiptService {
	return &ReceiptService{
		repo:           repo,
		wa:             wa,
		profile:        profile,
		storageBaseURL: strings.TrimRight(storageBaseURL, "/"),
		sendDelay:      4 * time.Second,
	}
}

func (s *ReceiptService) SendToWhatsapp(ctx context.Context, number, trxID string) error {
	customer, found, err := s.repo.FindCustomerSummary(ctx, trxID)
	if err != nil {
		return fmt.Errorf("query customer summary: %w", err)
	}
	if !found {
		return ErrPaymentNotFound
	}

	bills, err := s.repo.FindBillSummaries(ctx, trxID)
	if err != nil {
		return fmt.Errorf("query bill summaries: %w", err)
	}

	feeStr, err := s.repo.FindServiceFee(ctx, trxID)
	if err != nil {
		return fmt.Errorf("query service fee: %w", err)
	}

	var billPeriod strings.Builder
	for _, b := range bills {
		amount, _ := strconv.Atoi(b.ByrTotal)
		billPeriod.WriteString(b.RekPeriod + ": Rp" + helpers.CurrencyFormat(amount) + "\n")
	}

	totalAmount, _ := strconv.Atoi(customer.ByrTotal)
	feeAmount, _ := strconv.Atoi(feeStr)

	message := whatsapp.FormatPaymentMessage(whatsapp.PaymentMessage{
		CustomerNo:   customer.PelNo,
		CustomerName: customer.PelNama,
		BillPeriod:   billPeriod.String(),
		TrxDate:      customer.ByrTgl,
		TrxAmount:    helpers.CurrencyFormat(totalAmount + feeAmount),
		Fee:          helpers.CurrencyFormat(feeAmount),
	})

	if s.profile.Format == receipt.FormatJPEG {
		if s.profile.Layout == receipt.LayoutLandscapeSingle {
			for i, b := range bills {
				if i > 0 {
					if err := s.waitDelay(ctx); err != nil {
						return err
					}
				}
				caption := ""
				if i == 0 {
					caption = message
				}
				filename := "INV-" + b.RekNomor + s.profile.FileExtension()
				if err := s.wa.SendImageFromURL(ctx, number, s.storageBaseURL+"/"+filename, caption); err != nil {
					return fmt.Errorf("%w: %v", ErrWhatsappFileDelivery, err)
				}
			}
			return nil
		}

		filename := "INV-" + trxID + s.profile.FileExtension()
		if err := s.wa.SendImageFromURL(ctx, number, s.storageBaseURL+"/"+filename, message); err != nil {
			return fmt.Errorf("%w: %v", ErrWhatsappFileDelivery, err)
		}
		return nil
	}

	if err := s.wa.SendText(ctx, number, message); err != nil {
		return fmt.Errorf("%w: %v", ErrWhatsappTextDelivery, err)
	}

	if s.profile.Layout == receipt.LayoutLandscapeSingle {
		for _, b := range bills {
			if err := s.waitDelay(ctx); err != nil {
				return err
			}
			filename := "INV-" + b.RekNomor + s.profile.FileExtension()
			if err := s.wa.SendFileFromURL(ctx, number, s.storageBaseURL+"/"+filename, filename); err != nil {
				return fmt.Errorf("%w: %v", ErrWhatsappFileDelivery, err)
			}
		}
		return nil
	}

	if err := s.waitDelay(ctx); err != nil {
		return err
	}

	filename := "INV-" + trxID + s.profile.FileExtension()
	if err := s.wa.SendFileFromURL(ctx, number, s.storageBaseURL+"/"+filename, filename); err != nil {
		return fmt.Errorf("%w: %v", ErrWhatsappFileDelivery, err)
	}
	return nil
}

func (s *ReceiptService) waitDelay(ctx context.Context) error {
	if s.sendDelay <= 0 {
		return nil
	}
	select {
	case <-time.After(s.sendDelay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
