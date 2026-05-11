package models

type TermsRequest struct {
	CompanyName    string `json:"company_name" binding:"required"`
	CompanyDoc     string `json:"company_doc" binding:"required"`
	CompanyAddress string `json:"company_address" binding:"required"`
	CompanyEmail   string `json:"company_email" binding:"required,email"`
	WebsiteURL     string `json:"website_url" binding:"required"`
	EffectiveDate  string `json:"effective_date" binding:"required"`
}