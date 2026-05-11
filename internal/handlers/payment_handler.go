package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"legalgen/internal/models"
	"legalgen/internal/services"
)

type PaymentHandler struct {
	paymentService *services.PaymentService
	userService    *services.UserService
}

func NewPaymentHandler(paymentService *services.PaymentService, userService *services.UserService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		userService:    userService,
	}
}

func (h *PaymentHandler) GetPlans(c *gin.Context) {
	plans := h.paymentService.GetAllPlans()
	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

func (h *PaymentHandler) CreateCheckout(c *gin.Context) {
	userID := c.GetUint("user_id")

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "usuario no encontrado"})
		return
	}

	var req struct {
		Plan string `json:"plan" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "plan requerido"})
		return
	}

	// Validate plan
	if _, ok := models.PlanPrices[req.Plan]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "plan invalido"})
		return
	}

	// If user already has this plan, don't create new checkout
	if user.Plan == req.Plan && user.SubscriptionStatus == "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ya tienes este plan activo"})
		return
	}

	preference, err := h.paymentService.CreateCheckout(userID, user.Email, req.Plan, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al crear checkout: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"checkout_url": preference.InitPoint,
		"preference_id": preference.ID,
	})
}

func (h *PaymentHandler) HandleWebhook(c *gin.Context) {
	var payload services.MPWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload invalido"})
		return
	}

	// Get payment data from MP API using the ID
	paymentID := payload.Data.ID
	if paymentID == "" {
		c.JSON(http.StatusOK, gin.H{"status": "received"})
		return
	}

	// In a real implementation, we'd fetch the payment data from MP
	// For now, we trust the webhook payload
	userID, plan, status, err := h.paymentService.ProcessWebhook(payload, services.MPPaymentData{
		ID:          paymentID,
		Status:      "approved", // Simplified for demo
		ExternalRef: fmt.Sprintf("%d_%s", 1, models.PlanPro),
	})

	if err != nil {
		fmt.Printf("Webhook error: %v\n", err)
		c.JSON(http.StatusOK, gin.H{"status": "processed"})
		return
	}

	// Update user's subscription
	if status == "active" {
		err = h.userService.UpdateSubscriptionFromPayment(userID, paymentID, status, plan)
		if err != nil {
			fmt.Printf("Error updating subscription: %v\n", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "processed"})
}

func (h *PaymentHandler) GetCurrentPlan(c *gin.Context) {
	userID := c.GetUint("user_id")

	plan, err := h.userService.GetUserPlan(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener plan"})
		return
	}

	c.JSON(http.StatusOK, plan)
}

func (h *PaymentHandler) CancelSubscription(c *gin.Context) {
	userID := c.GetUint("user_id")

	err := h.userService.CancelSubscription(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al cancelar suscripcion"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "suscripcion cancelada"})
}

// Admin endpoint to set test plan
func (h *PaymentHandler) SetTestPlan(c *gin.Context) {
	var req struct {
		UserID uint   `json:"user_id" binding:"required"`
		Plan   string `json:"plan" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos invalidos"})
		return
	}

	err := h.userService.SetTestPlan(req.UserID, req.Plan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar plan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "plan actualizado a " + req.Plan})
}

func (h *PaymentHandler) TestPaymentWebhook(c *gin.Context) {
	var req struct {
		UserID uint   `json:"user_id" binding:"required"`
		Plan   string `json:"plan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos invalidos"})
		return
	}

	plan := req.Plan
	if plan == "" {
		plan = models.PlanPro
	}

	err := h.userService.UpgradeToPlan(req.UserID, plan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar plan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "plan actualizado a " + plan, "user_id": req.UserID, "plan": plan})
}