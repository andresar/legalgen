package models

type PaymentReceiptRequest struct {
	ProviderName   string `json:"provider_name" binding:"required"`
	ProviderDoc    string `json:"provider_doc" binding:"required"`
	ProviderAddress string `json:"provider_address" binding:"required"`
	ProviderEmail  string `json:"provider_email" binding:"required,email"`
	ClientName     string `json:"client_name" binding:"required"`
	ClientDoc      string `json:"client_doc" binding:"required"`
	ClientAddress  string `json:"client_address" binding:"required"`
	ReceiptNumber  string `json:"receipt_number" binding:"required"`
	ReceiptDate    string `json:"receipt_date" binding:"required"`
	ServiceDescription string `json:"service_description" binding:"required"`
	Amount         string `json:"amount" binding:"required"`
	Currency       string `json:"currency" binding:"required"`
	PaymentMethod  string `json:"payment_method" binding:"required"`
}

type ResignationLetterRequest struct {
	EmployeeName  string `json:"employee_name" binding:"required"`
	EmployeeDoc    string `json:"employee_doc" binding:"required"`
	EmployeeRole   string `json:"employee_role" binding:"required"`
	CompanyName    string `json:"company_name" binding:"required"`
	CompanyAddress string `json:"company_address" binding:"required"`
	ResignationDate string `json:"resignation_date" binding:"required"`
	LastWorkingDay string `json:"last_working_day" binding:"required"`
	Reason         string `json:"reason" binding:"required"`
	Location       string `json:"location" binding:"required"`
}

type PowerOfAttorneyRequest struct {
	GrantorName    string `json:"grantor_name" binding:"required"`
	GrantorDoc     string `json:"grantor_doc" binding:"required"`
	GrantorAddress string `json:"grantor_address" binding:"required"`
	GrantorEmail   string `json:"grantor_email" binding:"required,email"`
	AgentName      string `json:"agent_name" binding:"required"`
	AgentDoc       string `json:"agent_doc" binding:"required"`
	AgentAddress   string `json:"agent_address" binding:"required"`
	AgentEmail     string `json:"agent_email" binding:"required,email"`
	Purpose        string `json:"purpose" binding:"required"`
	PowersGranted  string `json:"powers_granted" binding:"required"`
	StartDate      string `json:"start_date" binding:"required"`
	EndDate        string `json:"end_date" binding:"required"`
	Location       string `json:"location" binding:"required"`
	NotaryRequired bool   `json:"notary_required"`
}

type SwornDeclarationRequest struct {
	DeclarantName     string `json:"declarant_name" binding:"required"`
	DeclarantDoc      string `json:"declarant_doc" binding:"required"`
	DeclarantAddress  string `json:"declarant_address" binding:"required"`
	DeclarantEmail    string `json:"declarant_email" binding:"required,email"`
	DeclarationType  string `json:"declaration_type" binding:"required"`
	DeclarationText  string `json:"declaration_text" binding:"required"`
	Purpose          string `json:"purpose" binding:"required"`
	BeforeNotary     bool   `json:"before_notary"`
	NotaryName       string `json:"notary_name"`
	NotaryLocation   string `json:"notary_location"`
	DeclarationDate  string `json:"declaration_date" binding:"required"`
	Location         string `json:"location" binding:"required"`
}

type ServiceInvoiceRequest struct {
	ProviderName    string `json:"provider_name" binding:"required"`
	ProviderDoc     string `json:"provider_doc" binding:"required"`
	ProviderAddress string `json:"provider_address" binding:"required"`
	ProviderEmail   string `json:"provider_email" binding:"required,email"`
	ProviderPhone   string `json:"provider_phone"`
	ClientName      string `json:"client_name" binding:"required"`
	ClientDoc       string `json:"client_doc" binding:"required"`
	ClientAddress   string `json:"client_address" binding:"required"`
	InvoiceNumber   string `json:"invoice_number" binding:"required"`
	InvoiceDate     string `json:"invoice_date" binding:"required"`
	ServiceDescription string `json:"service_description" binding:"required"`
	Amount          string `json:"amount" binding:"required"`
	Currency        string `json:"currency" binding:"required"`
	TaxRate         string `json:"tax_rate"`
	RetencionRate   string `json:"retencion_rate"`
	NetAmount       string `json:"net_amount"`
}

type RentalAgreementRequest struct {
	OwnerName      string `json:"owner_name" binding:"required"`
	OwnerDoc       string `json:"owner_doc" binding:"required"`
	OwnerAddress   string `json:"owner_address" binding:"required"`
	OwnerEmail     string `json:"owner_email" binding:"required,email"`
	OwnerPhone     string `json:"owner_phone"`
	TenantName     string `json:"tenant_name" binding:"required"`
	TenantDoc      string `json:"tenant_doc" binding:"required"`
	TenantAddress  string `json:"tenant_address" binding:"required"`
	TenantEmail    string `json:"tenant_email" binding:"required,email"`
	TenantPhone    string `json:"tenant_phone"`
	PropertyAddress string `json:"property_address" binding:"required"`
	PropertyType   string `json:"property_type" binding:"required"`
	MonthlyRent    string `json:"monthly_rent" binding:"required"`
	Currency       string `json:"currency" binding:"required"`
	PaymentDay     int    `json:"payment_day" binding:"required"`
	StartDate      string `json:"start_date" binding:"required"`
	DurationMonths int    `json:"duration_months" binding:"required"`
	DepositAmount  string `json:"deposit_amount"`
	MaintenanceIncluded bool `json:"maintenance_included"`
	Location       string `json:"location" binding:"required"`
}

type ConstitutionActRequest struct {
	CompanyName       string `json:"company_name" binding:"required"`
	CompanyRUT        string `json:"company_rut" binding:"required"`
	CompanyAddress    string `json:"company_address" binding:"required"`
	CompanyEmail      string `json:"company_email" binding:"required,email"`
	CompanyPhone      string `json:"company_phone"`
	CompanyType       string `json:"company_type" binding:"required"`
	CompanyPurpose    string `json:"company_purpose" binding:"required"`
	Capital           string `json:"capital" binding:"required"`
	Currency          string `json:"currency" binding:"required"`
	Founders          []Founder `json:"founders" binding:"required"`
	BoardMembers      []BoardMember `json:"board_members"`
	LegalRepresentative string `json:"legal_representative" binding:"required"`
	LegalRepDoc       string `json:"legal_rep_doc" binding:"required"`
	RegisteredAddress string `json:"registered_address" binding:"required"`
	RegistrationDate  string `json:"registration_date" binding:"required"`
	NotaryName        string `json:"notary_name" binding:"required"`
	NotaryLocation    string `json:"notary_location" binding:"required"`
	Location          string `json:"location" binding:"required"`
}

type Founder struct {
	Name     string `json:"name" binding:"required"`
	Doc      string `json:"doc" binding:"required"`
	Address  string `json:"address" binding:"required"`
	Email    string `json:"email"`
	Capital  string `json:"capital" binding:"required"`
	Shares   int    `json:"shares" binding:"required"`
}

type BoardMember struct {
	Name        string `json:"name" binding:"required"`
	Doc         string `json:"doc" binding:"required"`
	Role        string `json:"role" binding:"required"`
	StartDate   string `json:"start_date"`
}