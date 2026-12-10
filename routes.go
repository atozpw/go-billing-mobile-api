package main

import (
	"net/http"

	"github.com/atozpw/go-billing-mobile-api/exceptions"
	"github.com/atozpw/go-billing-mobile-api/internal/handler"
	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	AuthMiddleware  gin.HandlerFunc
	AuthHandler     *handler.AuthHandler
	CustomerHandler *handler.CustomerHandler
	BillHandler     *handler.BillHandler
	PaymentHandler  *handler.PaymentHandler
	ReportHandler   *handler.ReportHandler
	ReceiptHandler  *handler.ReceiptHandler
	StorageDir      string
}

func Routes(router *gin.Engine, deps RouterDeps) {
	storageDir := deps.StorageDir
	if storageDir == "" {
		storageDir = "./storages/public"
	}

	v1 := router.Group("/v1")
	{
		v1.POST("/login", deps.AuthHandler.Login)
		v1.StaticFS("/storage", http.Dir(storageDir))

		protected := v1.Group("", deps.AuthMiddleware)
		{
			protected.POST("/register", deps.AuthHandler.Register)
			protected.GET("/customers", deps.CustomerHandler.Index)
			protected.GET("/customers/:id", deps.CustomerHandler.Find)
			protected.GET("/customers/:id/bills", deps.CustomerHandler.Bills)
			protected.GET("/bills", deps.BillHandler.Index)
			protected.GET("/bills/:id", deps.BillHandler.Find)
			protected.GET("/payments", deps.PaymentHandler.Index)
			protected.GET("/payments/:id", deps.PaymentHandler.Find)
			protected.POST("/payments", deps.PaymentHandler.Store)
			protected.GET("/reports", deps.ReportHandler.Index)
			protected.GET("/profile", deps.AuthHandler.Profile)
			protected.POST("/change-password", deps.AuthHandler.ChangePassword)
			protected.POST("/receipt/whatsapp", deps.ReceiptHandler.SendToWhatsapp)
		}
	}

	router.NoRoute(exceptions.RouteException)
}
