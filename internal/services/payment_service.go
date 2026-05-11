package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"legalgen/internal/models"
)

type PaymentService struct {
	AccessToken string
	BaseURL     string
}

type MPPreferenceRequest struct {
	Items []MPItem `json:"items"`
	Payer struct {
		Email string `json:"email"`
	} `json:"payer"`
	BackURLs struct {
		Success string `json:"success"`
		Pending string `json:"pending"`
		Failure string `json:"failure"`
	} `json:"back_urls"`
	AutoReturn     string `json:"auto_return"`
	ExternalRef    string `json:"external_reference"`
	NotificationURL string `json:"notification_url"`
}

type MPItem struct {
	Title       string `json:"title"`
	Quantity    int    `json:"quantity"`
	UnitPrice   int    `json:"unit_price"`
	CurrencyID  string `json:"currency_id"`
	Description string `json:"description"`
}

type MPPreferenceResponse struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	InitPoint   string `json:"init_point"`
	ExternalRef string `json:"external_reference"`
}

type MPWebhookPayload struct {
	Action   string `json:"action"`
	APIVersion string `json:"api_version"`
	Data     struct {
		ID string `json:"id"`
	} `json:"data"`
}

type MPPaymentData struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	StatusDetail   string `json:"status_detail"`
	ExternalRef    string `json:"external_reference"`
	TransactionAmount int `json:"transaction_amount"`
}

func NewPaymentService() *PaymentService {
	accessToken := os.Getenv("MERCADOPAGO_ACCESS_TOKEN")
	if accessToken == "" {
		accessToken = "TEST-xxxxxxxxxxxxxxxxxxxx" // test token
	}
	return &PaymentService{
		AccessToken: accessToken,
		BaseURL:     "https://api.mercadopago.com",
	}
}

func (s *PaymentService) CreateCheckout(userID uint, email, plan string, userName string) (*MPPreferenceResponse, error) {
	price := models.PlanPrices[plan]
	if price == 0 {
		price = models.PlanPrices[models.PlanFree]
	}

	planName := models.PlanNames[plan]
	if planName == "" {
		planName = "Free"
	}

	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		serverURL = "http://localhost:8080"
	}

	req := MPPreferenceRequest{}
	req.Items = []MPItem{
		{
			Title:       fmt.Sprintf("LegalGen - Plan %s", planName),
			Quantity:    1,
			UnitPrice:   price,
			CurrencyID:  "USD",
			Description: fmt.Sprintf("Suscripcion mensual a LegalGen Plan %s", planName),
		},
	}
	req.Payer.Email = email
	req.BackURLs.Success = serverURL + "/pricing?success=true&plan=" + plan
	req.BackURLs.Pending = serverURL + "/pricing?pending=true&plan=" + plan
	req.BackURLs.Failure = serverURL + "/pricing?failure=true&plan=" + plan
	req.AutoReturn = "all"
	req.ExternalRef = fmt.Sprintf("%d_%s", userID, plan)
	req.NotificationURL = serverURL + "/api/webhooks/mercadopago"

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/checkout/preferences?access_token=%s", s.BaseURL, s.AccessToken)
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mercado pago error: status %d", resp.StatusCode)
	}

	var result MPPreferenceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *PaymentService) ProcessWebhook(payload MPWebhookPayload, paymentData MPPaymentData) (userID uint, plan string, status string, err error) {
	// Extract userID and plan from external_reference (format: userID_plan)
	externalRef := paymentData.ExternalRef
	if externalRef == "" {
		externalRef = payload.Data.ID
	}

	// Parse external_ref format: userID_plan
	var parsedUserID uint
	var parsedPlan string
	fmt.Sscanf(externalRef, "%d_%s", &parsedUserID, &parsedPlan)

	if parsedPlan == "" {
		parsedPlan = models.PlanPro // default
	}

	// Map payment status to our subscription status
	switch paymentData.Status {
	case "approved":
		status = "active"
	case "pending":
		status = "pending"
	case "rejected", "cancelled", "refunded":
		status = "cancelled"
	default:
		status = paymentData.Status
	}

	return parsedUserID, parsedPlan, status, nil
}

func (s *PaymentService) GetAllPlans() []models.PlanResponse {
	plans := []string{models.PlanFree, models.PlanStarter, models.PlanPro, models.PlanBusiness}
	result := make([]models.PlanResponse, len(plans))

	for i, plan := range plans {
		price := models.PlanPrices[plan]
		features := models.PlanFeatures[plan]
		limit := models.PlanLimits[plan]

		result[i] = models.PlanResponse{
			Plan:           plan,
			PlanName:       models.PlanNames[plan],
			DocumentsLimit: limit,
			Price:          price,
			PriceMonthly:   price,
			Features:       features,
		}
	}

	return result
}