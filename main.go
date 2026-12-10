package main

import (
	"log"

	"github.com/atozpw/go-billing-mobile-api/configs"
	"github.com/atozpw/go-billing-mobile-api/helpers"
	"github.com/atozpw/go-billing-mobile-api/internal/handler"
	"github.com/atozpw/go-billing-mobile-api/internal/receipt"
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
	"github.com/atozpw/go-billing-mobile-api/internal/whatsapp"
	"github.com/atozpw/go-billing-mobile-api/middlewares"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := configs.LoadConfig()
	db := configs.ConnectDatabase(cfg)
	closeLog := configs.Logging()
	defer closeLog()

	receiptProfile := receipt.ResolveProfileWithFormat(cfg.ReceiptProfile, cfg.ReceiptFormat)
	waClient := whatsapp.NewClient(cfg.WhatsAppEndpoint)

	userRepo := repository.NewUserRepository(db)
	customerRepo := repository.NewCustomerRepository(db)
	billRepo := repository.NewBillRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	reportRepo := repository.NewReportRepository(db)
	receiptRepo := repository.NewReceiptRepository(db)

	authService := service.NewAuthService(userRepo, cfg.SecretKey)
	paymentService := service.NewPaymentService(
		paymentRepo,
		func(trxID string, billIDs []string) error {
			return receipt.GenerateForPayment(db, receiptProfile, cfg.ReceiptOutputDir, trxID, billIDs)
		},
		gin.DefaultWriter,
	)
	receiptService := service.NewReceiptService(receiptRepo, waClient, receiptProfile, cfg.StorageURLPath)

	router := gin.New()
	router.Use(gin.LoggerWithFormatter(helpers.LoggerFormatter))
	router.Use(gin.Recovery())
	router.Use(middlewares.Cors())
	router.Use(middlewares.Timeout())

	Routes(router, RouterDeps{
		AuthMiddleware:  middlewares.NewAuth(userRepo, cfg.SecretKey),
		AuthHandler:     handler.NewAuthHandler(authService),
		CustomerHandler: handler.NewCustomerHandler(customerRepo),
		BillHandler:     handler.NewBillHandler(billRepo),
		PaymentHandler:  handler.NewPaymentHandler(paymentService),
		ReportHandler:   handler.NewReportHandler(reportRepo),
		ReceiptHandler:  handler.NewReceiptHandler(receiptService),
		StorageDir:      cfg.ReceiptOutputDir,
	})

	if err := router.Run(cfg.AppURL); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
