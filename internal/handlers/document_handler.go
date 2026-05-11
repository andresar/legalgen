package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"legalgen/internal/models"
	"legalgen/internal/services"
)

type DocumentHandler struct {
	pdfService  interface{
		GenerateContract(*models.ContractRequest) ([]byte, error)
		GenerateNDA(*models.NDARequest) ([]byte, error)
		GenerateInvoice(*models.InvoiceRequest) ([]byte, error)
		GenerateTerms(*models.TermsRequest) ([]byte, error)
		GeneratePrivacy(*models.PrivacyRequest) ([]byte, error)
		GenerateTermination(*models.TerminationRequest) ([]byte, error)
		GeneratePaymentReceipt(*models.PaymentReceiptRequest) ([]byte, error)
		GenerateResignationLetter(*models.ResignationLetterRequest) ([]byte, error)
		GeneratePowerOfAttorney(*models.PowerOfAttorneyRequest) ([]byte, error)
		GenerateSwornDeclaration(*models.SwornDeclarationRequest) ([]byte, error)
		GenerateServiceInvoice(*models.ServiceInvoiceRequest) ([]byte, error)
		GenerateRentalAgreement(*models.RentalAgreementRequest) ([]byte, error)
		GenerateConstitutionAct(*models.ConstitutionActRequest) ([]byte, error)
	}
	userService *services.UserService
}

func NewDocumentHandler(pdfService interface{
	GenerateContract(*models.ContractRequest) ([]byte, error)
	GenerateNDA(*models.NDARequest) ([]byte, error)
	GenerateInvoice(*models.InvoiceRequest) ([]byte, error)
	GenerateTerms(*models.TermsRequest) ([]byte, error)
	GeneratePrivacy(*models.PrivacyRequest) ([]byte, error)
	GenerateTermination(*models.TerminationRequest) ([]byte, error)
	GeneratePaymentReceipt(*models.PaymentReceiptRequest) ([]byte, error)
	GenerateResignationLetter(*models.ResignationLetterRequest) ([]byte, error)
	GeneratePowerOfAttorney(*models.PowerOfAttorneyRequest) ([]byte, error)
	GenerateSwornDeclaration(*models.SwornDeclarationRequest) ([]byte, error)
	GenerateServiceInvoice(*models.ServiceInvoiceRequest) ([]byte, error)
	GenerateRentalAgreement(*models.RentalAgreementRequest) ([]byte, error)
	GenerateConstitutionAct(*models.ConstitutionActRequest) ([]byte, error)
}, userService *services.UserService) *DocumentHandler {
	return &DocumentHandler{
		pdfService:  pdfService,
		userService: userService,
	}
}

func (h *DocumentHandler) saveToHistory(userID uint, docType, docName, country string) {
	h.userService.SaveGeneratedDocument(userID, docType, docName, country)
}

func (h *DocumentHandler) getUserCountry(userID uint) string {
	country, _ := h.userService.GetUserCountry(userID)
	if country == "" {
		country = "CL"
	}
	return country
}

func (h *DocumentHandler) GenerateContract(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.ContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateContract(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "contract", "Contrato de Prestación de Servicios", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=contrato.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateNDA(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.NDARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateNDA(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "nda", "Acuerdo de Confidencialidad (NDA)", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=nda.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateInvoice(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.InvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateInvoice(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "invoice", "Factura / Recibo Profesional", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=factura.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateTerms(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.TermsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateTerms(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "terms", "Términos y Condiciones", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=terminos.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GeneratePrivacy(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.PrivacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GeneratePrivacy(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "privacy", "Política de Privacidad", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=privacidad.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateTermination(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.TerminationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateTermination(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "termination", "Acuerdo de Terminación de Servicios", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=terminacion.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GeneratePaymentReceipt(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.PaymentReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GeneratePaymentReceipt(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "payment_receipt", "Recibo de Pago", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=recibo_pago.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateResignationLetter(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.ResignationLetterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateResignationLetter(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "resignation", "Carta de Renuncia", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=carta_renuncia.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GeneratePowerOfAttorney(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.PowerOfAttorneyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GeneratePowerOfAttorney(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "power_of_attorney", "Poder Simple", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=poder_simple.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateSwornDeclaration(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.SwornDeclarationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateSwornDeclaration(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "sworn_declaration", "Declaración Jurada", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=declaracion_jurada.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateServiceInvoice(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.ServiceInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateServiceInvoice(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "service_invoice", "Boleta de Honorarios", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=boleta_honorarios.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateRentalAgreement(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.RentalAgreementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateRentalAgreement(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "rental_agreement", "Contrato de Arriendo", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=contrato_arriendo.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *DocumentHandler) GenerateConstitutionAct(c *gin.Context) {
	userID := c.GetUint("user_id")

	canGenerate, err := h.userService.CanGenerateDocument(userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var req models.ConstitutionActRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pdfBytes, err := h.pdfService.GenerateConstitutionAct(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el PDF: " + err.Error()})
		return
	}

	if canGenerate {
		h.userService.IncrementUsage(userID)
	}

	country := h.getUserCountry(userID)
	h.saveToHistory(userID, "constitution_act", "Acta de Constitución (SPA)", country)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=acta_constitucion.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}