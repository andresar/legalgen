package models

import "time"

type User struct {
	ID                 uint      `json:"id" gorm:"primaryKey"`
	Email              string    `json:"email" gorm:"uniqueIndex;not null"`
	Password           string    `json:"-" gorm:"not null"`
	Plan               string    `json:"plan" gorm:"default:free"`
	Country            string    `json:"country" gorm:"default:CL"`
	DocumentsUsed      int       `json:"documents_used" gorm:"default:0"`
	DocumentsLimit     int       `json:"documents_limit" gorm:"default:3"`
	BillingCycle       string    `json:"billing_cycle" gorm:"default:lifetime"` // lifetime, monthly
	SubscriptionID     string    `json:"subscription_id"`
	SubscriptionStatus string    `json:"subscription_status"` // active, cancelled, expired
	MPaymentID        string    `json:"m_payment_id"`       // MercadoPago payment ID
	PlanStartedAt     *time.Time `json:"plan_started_at"`
	PlanExpiresAt     *time.Time `json:"plan_expires_at"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type UsageResponse struct {
	Plan               string `json:"plan"`
	PlanName           string `json:"plan_name"`
	DocumentsUsed      int    `json:"documents_used"`
	DocumentsLimit     int    `json:"documents_limit"`
	DocumentsLeft      int    `json:"documents_left"`
	BillingCycle       string `json:"billing_cycle"`
	IsActive           bool   `json:"is_active"`
}

type PlanResponse struct {
	Plan          string `json:"plan"`
	PlanName      string `json:"plan_name"`
	DocumentsUsed int    `json:"documents_used"`
	DocumentsLimit int   `json:"documents_limit"`
	DocumentsLeft int    `json:"documents_left"`
	BillingCycle  string `json:"billing_cycle"`
	Price         int    `json:"price"`         // en centavos USD
	PriceMonthly int    `json:"price_monthly"`  // precio mensual
	Features     []string `json:"features"`
}

const (
	PlanFree     = "free"
	PlanStarter  = "starter"
	PlanPro      = "pro"
	PlanBusiness = "business"

	FreeLimit     = 3
	StarterLimit  = 20
	ProLimit      = 100
	BusinessLimit = 999999 // ilimitado
)

var PlanPrices = map[string]int{
	PlanFree:     0,
	PlanStarter:  499,  // $4.99
	PlanPro:      999,  // $9.99
	PlanBusiness: 2499, // $24.99
}

var PlanNames = map[string]string{
	PlanFree:     "Free",
	PlanStarter:  "Starter",
	PlanPro:      "Pro",
	PlanBusiness: "Business",
}

var PlanLimits = map[string]int{
	PlanFree:     FreeLimit,
	PlanStarter:  StarterLimit,
	PlanPro:      ProLimit,
	PlanBusiness: BusinessLimit,
}

var PlanFeatures = map[string][]string{
	PlanFree:     {"3 documentos lifetime", "Plantillas básicas"},
	PlanStarter:  {"20 documentos/mes", "Todas las plantillas", "Soporte por email"},
	PlanPro:      {"100 documentos/mes", "Todas las plantillas", "Soporte prioritario"},
	PlanBusiness: {"Documentos ilimitados", "Todas las plantillas", "Soporte 24/7", "API access"},
}