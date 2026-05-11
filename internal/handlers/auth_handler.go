package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"legalgen/internal/models"
	"legalgen/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
	userService *services.UserService
}

func NewAuthHandler(authService *services.AuthService, userService *services.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Usuario registrado exitosamente",
		"user":    user,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) GetUsage(c *gin.Context) {
	userID := c.GetUint("user_id")

	usage, err := h.userService.GetUsage(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usage)
}

func (h *AuthHandler) RedeemToken(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req models.RedeemTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.userService.RedeemToken(userID, req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Token canjeado exitosamente. Ahora tienes plan premium."})
}

func (h *AuthHandler) GetDocuments(c *gin.Context) {
	documents := models.GetAvailableDocuments()
	c.JSON(http.StatusOK, documents)
}

func (h *AuthHandler) AdminUpgradeUser(c *gin.Context) {
	var req struct {
		UserID uint `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.userService.UpgradeToPlan(req.UserID, models.PlanBusiness)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Usuario actualizado a business"})
}

func (h *AuthHandler) AdminCreateTokens(c *gin.Context) {
	var req models.CreateTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.userService.CreateToken(req.Quantity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"tokens": tokens})
}

func (h *AuthHandler) GetUserCountry(c *gin.Context) {
	userID := c.GetUint("user_id")

	country, err := h.userService.GetUserCountry(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener país"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"country": country})
}

func (h *AuthHandler) UpdateUserCountry(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		Country string `json:"country" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "País requerido"})
		return
	}

	validCountries := map[string]bool{"CL": true, "CO": true, "MX": true, "AR": true, "PE": true}
	if !validCountries[req.Country] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "País inválido"})
		return
	}

	err := h.userService.UpdateUserCountry(userID, req.Country)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar país"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "País actualizado", "country": req.Country})
}

func (h *AuthHandler) GetDocumentHistory(c *gin.Context) {
	userID := c.GetUint("user_id")

	history, err := h.userService.GetDocumentHistory(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener historial"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"documents": history})
}