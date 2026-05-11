package models

type NDARequest struct {
	DisclosingName    string `json:"disclosing_name"`
	DisclosingDoc     string `json:"disclosing_doc"`
	DisclosingAddress string `json:"disclosing_address"`
	ReceivingName     string `json:"receiving_name"`
	ReceivingDoc      string `json:"receiving_doc"`
	ReceivingAddress  string `json:"receiving_address"`
	Purpose           string `json:"purpose"`
	DurationYears    int    `json:"duration_years"`
	EffectiveDate    string `json:"effective_date"`
	Location         string `json:"location"`
}