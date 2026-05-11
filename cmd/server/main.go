package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"legalgen/internal/config"
	"legalgen/internal/db"
	"legalgen/internal/handlers"
	"legalgen/internal/middleware"
	"legalgen/internal/services"
)

func main() {
	cfg := config.Load()

	if err := db.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	authService := services.NewAuthService(cfg)
	userService := services.NewUserService()
	pdfService := services.NewPDFGpdfService()
	paymentService := services.NewPaymentService()

	authHandler := handlers.NewAuthHandler(authService, userService)
	documentHandler := handlers.NewDocumentHandler(pdfService, userService)
	paymentHandler := handlers.NewPaymentHandler(paymentService, userService)

	r := gin.Default()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "OK", "message": "LegalGen API running"})
	})

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Webhook de Mercado Pago (sin auth)
		api.POST("/webhooks/mercadopago", paymentHandler.HandleWebhook)

		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(authService))
		{
			admin.POST("/upgrade", authHandler.AdminUpgradeUser)
			admin.POST("/create-tokens", authHandler.AdminCreateTokens)
			admin.POST("/set-test-plan", paymentHandler.SetTestPlan)
		}

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			protected.GET("/user/usage", authHandler.GetUsage)
			protected.GET("/user/plan", paymentHandler.GetCurrentPlan)
			protected.GET("/user/country", authHandler.GetUserCountry)
			protected.PUT("/user/country", authHandler.UpdateUserCountry)
			protected.POST("/user/redeem-token", authHandler.RedeemToken)
			protected.GET("/documents", authHandler.GetDocuments)
			protected.GET("/documents/history", authHandler.GetDocumentHistory)

			// Payment endpoints
			protected.GET("/payments/plans", paymentHandler.GetPlans)
			protected.POST("/payments/checkout", paymentHandler.CreateCheckout)
			protected.POST("/payments/cancel", paymentHandler.CancelSubscription)

			protected.POST("/generate/contract", documentHandler.GenerateContract)
			protected.POST("/generate/nda", documentHandler.GenerateNDA)
			protected.POST("/generate/invoice", documentHandler.GenerateInvoice)
			protected.POST("/generate/terms", documentHandler.GenerateTerms)
			protected.POST("/generate/privacy", documentHandler.GeneratePrivacy)
			protected.POST("/generate/termination", documentHandler.GenerateTermination)
			protected.POST("/generate/payment-receipt", documentHandler.GeneratePaymentReceipt)
			protected.POST("/generate/resignation", documentHandler.GenerateResignationLetter)
			protected.POST("/generate/power-of-attorney", documentHandler.GeneratePowerOfAttorney)
			protected.POST("/generate/sworn-declaration", documentHandler.GenerateSwornDeclaration)
			protected.POST("/generate/service-invoice", documentHandler.GenerateServiceInvoice)
			protected.POST("/generate/rental-agreement", documentHandler.GenerateRentalAgreement)
			protected.POST("/generate/constitution-act", documentHandler.GenerateConstitutionAct)
		}
	}

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}