package models

type ContractRequest struct {
	ProviderName        string `json:"provider_name" binding:"required"`
	ProviderDoc         string `json:"provider_doc" binding:"required"`
	ProviderAddress     string `json:"provider_address" binding:"required"`
	ProviderEmail       string `json:"provider_email" binding:"required,email"`
	ClientName          string `json:"client_name" binding:"required"`
	ClientDoc           string `json:"client_doc" binding:"required"`
	ClientAddress       string `json:"client_address" binding:"required"`
	ClientEmail         string `json:"client_email" binding:"required,email"`
	ServiceDescription  string `json:"service_description" binding:"required"`
	Amount              string `json:"amount" binding:"required"`
	Currency            string `json:"currency" binding:"required"`
	StartDate           string `json:"start_date" binding:"required"`
	EndDate             string `json:"end_date" binding:"required"`
	PaymentTerms        string `json:"payment_terms" binding:"required"`
	Location            string `json:"location" binding:"required"`
	ContractNumber      string `json:"contract_number"`
}