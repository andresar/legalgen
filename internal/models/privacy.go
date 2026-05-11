package models

type PrivacyRequest struct {
	CompanyName    string `json:"company_name"`
	CompanyEmail   string `json:"company_email"`
	CompanyDoc     string `json:"company_doc"`
	WebsiteURL     string `json:"website_url"`
	EffectiveDate string `json:"effective_date"`
}