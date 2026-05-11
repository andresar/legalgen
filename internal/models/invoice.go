package models

type InvoiceRequest struct {
	ProviderName        string `json:"provider_name" binding:"required"`
	ProviderDoc         string `json:"provider_doc" binding:"required"`
	ProviderAddress     string `json:"provider_address" binding:"required"`
	ProviderEmail       string `json:"provider_email" binding:"required,email"`
	ClientName          string `json:"client_name" binding:"required"`
	ClientDoc           string `json:"client_doc" binding:"required"`
	ClientAddress       string `json:"client_address" binding:"required"`
	ClientEmail         string `json:"client_email" binding:"required,email"`
	InvoiceNumber       string `json:"invoice_number" binding:"required"`
	InvoiceDate         string `json:"invoice_date" binding:"required"`
	ServiceDescription  string `json:"service_description" binding:"required"`
	Amount              string `json:"amount" binding:"required"`
	Currency            string `json:"currency" binding:"required"`
	TaxRate             string `json:"tax_rate"`
}