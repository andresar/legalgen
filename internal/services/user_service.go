package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"gorm.io/gorm"

	"legalgen/internal/db"
	"legalgen/internal/models"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

func (s *UserService) GetUsage(userID uint) (*models.UsageResponse, error) {
	var user models.User
	if err := db.GetDB().First(&user, userID).Error; err != nil {
		return nil, err
	}

	limit := user.DocumentsLimit
	if limit == 0 {
		limit = models.FreeLimit
	}

	documentsLeft := limit - user.DocumentsUsed
	if documentsLeft < 0 {
		documentsLeft = 0
	}

	// Check if subscription is active
	isActive := user.SubscriptionStatus == "active" && user.PlanExpiresAt != nil && user.PlanExpiresAt.After(time.Now())
	if user.Plan == models.PlanFree {
		isActive = true // Free plan is always active
	}

	// Reset usage for monthly plans if needed
	if user.BillingCycle == "monthly" && user.PlanStartedAt != nil {
		now := time.Now()
		if user.PlanStartedAt.Month() != now.Month() || user.PlanStartedAt.Year() != now.Year() {
			// New month, reset usage but keep limit
			_ = db.GetDB().Model(&models.User{}).Where("id = ?", userID).Update("documents_used", 0)
			documentsLeft = limit
		}
	}

	planName := models.PlanNames[user.Plan]
	if planName == "" {
		planName = "Free"
	}

	return &models.UsageResponse{
		Plan:           user.Plan,
		PlanName:       planName,
		DocumentsUsed:  user.DocumentsUsed,
		DocumentsLeft:  documentsLeft,
		DocumentsLimit: limit,
		BillingCycle:   user.BillingCycle,
		IsActive:       isActive,
	}, nil
}

func (s *UserService) CanGenerateDocument(userID uint) (bool, error) {
	var user models.User
	if err := db.GetDB().First(&user, userID).Error; err != nil {
		return false, err
	}

	// Check subscription status
	if user.BillingCycle == "monthly" {
		if user.PlanExpiresAt != nil && user.PlanExpiresAt.Before(time.Now()) {
			return false, errors.New("suscripcion expirada")
		}
		if user.SubscriptionStatus != "active" {
			return false, errors.New("suscripcion no activa")
		}
	}

	limit := user.DocumentsLimit
	if limit == 0 {
		limit = models.FreeLimit
	}

	if user.DocumentsUsed >= limit {
		return false, errors.New("limite de documentos alcanzado")
	}

	return true, nil
}

func (s *UserService) IncrementUsage(userID uint) error {
	return db.GetDB().Model(&models.User{}).Where("id = ?", userID).Update("documents_used", gorm.Expr("documents_used + 1")).Error
}

func (s *UserService) UpgradeToPlan(userID uint, plan string) error {
	now := time.Now()
	limit := models.PlanLimits[plan]
	if limit == 0 {
		limit = models.FreeLimit
	}

	expiresAt := now.AddDate(0, 1, 0) // 1 mes por defecto

	updates := map[string]interface{}{
		"plan":                plan,
		"documents_limit":     limit,
		"billing_cycle":       "monthly",
		"subscription_status": "active",
		"plan_started_at":     now,
		"plan_expires_at":    expiresAt,
	}

	return db.GetDB().Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (s *UserService) UpdateSubscriptionFromPayment(userID uint, paymentID string, status string, plan string) error {
	now := time.Now()
	expiresAt := now.AddDate(0, 1, 0) // 1 mes

	updates := map[string]interface{}{
		"subscription_id":      paymentID,
		"subscription_status": status,
		"m_payment_id":         paymentID,
	}

	if status == "approved" {
		limit := models.PlanLimits[plan]
		if limit == 0 {
			limit = models.FreeLimit
		}
		updates["plan"] = plan
		updates["documents_limit"] = limit
		updates["billing_cycle"] = "monthly"
		updates["plan_started_at"] = now
		updates["plan_expires_at"] = expiresAt
	}

	return db.GetDB().Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (s *UserService) CancelSubscription(userID uint) error {
	return db.GetDB().Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"subscription_status": "cancelled",
	}).Error
}

func (s *UserService) GetUserPlan(userID uint) (*models.PlanResponse, error) {
	var user models.User
	if err := db.GetDB().First(&user, userID).Error; err != nil {
		return nil, err
	}

	limit := user.DocumentsLimit
	if limit == 0 {
		limit = models.FreeLimit
	}

	documentsLeft := limit - user.DocumentsUsed
	if documentsLeft < 0 {
		documentsLeft = 0
	}

	price := models.PlanPrices[user.Plan]
	features := models.PlanFeatures[user.Plan]
	if features == nil {
		features = models.PlanFeatures[models.PlanFree]
	}

	planName := models.PlanNames[user.Plan]
	if planName == "" {
		planName = "Free"
	}

	return &models.PlanResponse{
		Plan:           user.Plan,
		PlanName:       planName,
		DocumentsUsed:  user.DocumentsUsed,
		DocumentsLimit: limit,
		DocumentsLeft:  documentsLeft,
		BillingCycle:   user.BillingCycle,
		Price:          price,
		PriceMonthly:   price,
		Features:       features,
	}, nil
}

func (s *UserService) CreateToken(quantity int) ([]models.TokenResponse, error) {
	tokens := make([]models.TokenResponse, quantity)
	for i := 0; i < quantity; i++ {
		tokenStr := generateRandomToken()
		token := models.Token{
			Token:     tokenStr,
			Used:      false,
			ExpiresAt: time.Now().Add(365 * 24 * time.Hour),
		}
		if err := db.GetDB().Create(&token).Error; err != nil {
			return nil, err
		}
		tokens[i] = models.TokenResponse{
			Token:     tokenStr,
			Used:      false,
			ExpiresAt: token.ExpiresAt,
		}
	}
	return tokens, nil
}

func (s *UserService) RedeemToken(userID uint, tokenStr string) error {
	var token models.Token
	if err := db.GetDB().Where("token = ? AND used = ?", tokenStr, false).First(&token).Error; err != nil {
		return errors.New("token invalido o ya usado")
	}

	if token.ExpiresAt.Before(time.Now()) {
		return errors.New("token expirado")
	}

	token.Used = true
	token.UserID = &userID
	now := time.Now()
	token.UsedAt = &now

	if err := db.GetDB().Save(&token).Error; err != nil {
		return err
	}

	// Upgrade to Pro on token redemption
	return s.UpgradeToPlan(userID, models.PlanPro)
}

func (s *UserService) GetUserCountry(userID uint) (string, error) {
	var user models.User
	if err := db.GetDB().First(&user, userID).Error; err != nil {
		return "CL", err
	}
	if user.Country == "" {
		return "CL", nil
	}
	return user.Country, nil
}

func (s *UserService) UpdateUserCountry(userID uint, country string) error {
	return db.GetDB().Model(&models.User{}).Where("id = ?", userID).Update("country", country).Error
}

func (s *UserService) SaveGeneratedDocument(userID uint, docType, docName, country string) error {
	doc := models.GeneratedDocument{
		UserID:       userID,
		DocumentType: docType,
		DocumentName: docName,
		Country:      country,
	}
	return db.GetDB().Create(&doc).Error
}

func (s *UserService) GetDocumentHistory(userID uint) ([]models.DocumentHistoryResponse, error) {
	var docs []models.GeneratedDocument
	if err := db.GetDB().Where("user_id = ?", userID).Order("created_at DESC").Find(&docs).Error; err != nil {
		return nil, err
	}

	result := make([]models.DocumentHistoryResponse, len(docs))
	for i, doc := range docs {
		result[i] = models.DocumentHistoryResponse{
			ID:            doc.ID,
			DocumentType:  doc.DocumentType,
			DocumentName:  doc.DocumentName,
			Country:       doc.Country,
			CreatedAt:     doc.CreatedAt.Format("02/01/2006 15:04"),
		}
	}
	return result, nil
}

func (s *UserService) GetUserByID(userID uint) (*models.User, error) {
	var user models.User
	if err := db.GetDB().First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) SetTestPlan(userID uint, plan string) error {
	limit := models.PlanLimits[plan]
	if limit == 0 {
		limit = models.FreeLimit
	}
	now := time.Now()
	expiresAt := now.AddDate(1, 0, 0)

	return db.GetDB().Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"plan":                 plan,
		"documents_limit":      limit,
		"billing_cycle":       "monthly",
		"subscription_status": "active",
		"plan_started_at":     now,
		"plan_expires_at":     expiresAt,
	}).Error
}

func generateRandomToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}