package models

type TerminationRequest struct {
	ProviderName          string `json:"provider_name" binding:"required"`
	ProviderDoc           string `json:"provider_doc" binding:"required"`
	ClientName            string `json:"client_name" binding:"required"`
	ClientDoc             string `json:"client_doc" binding:"required"`
	OriginalContractDate  string `json:"original_contract_date" binding:"required"`
	TerminationDate       string `json:"termination_date" binding:"required"`
	TerminationReason     string `json:"termination_reason" binding:"required"`
	SettlementAmount      string `json:"settlement_amount"`
	Location              string `json:"location" binding:"required"`
}