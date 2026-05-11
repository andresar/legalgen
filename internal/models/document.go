package models

type DocumentType string

const (
	DocContract          DocumentType = "contract"
	DocNDA               DocumentType = "nda"
	DocInvoice           DocumentType = "invoice"
	DocTerms             DocumentType = "terms"
	DocPrivacy           DocumentType = "privacy"
	DocTermination       DocumentType = "termination"
	DocPaymentReceipt    DocumentType = "payment_receipt"
	DocResignation       DocumentType = "resignation"
	DocPowerOfAttorney  DocumentType = "power_of_attorney"
	DocSwornDeclaration  DocumentType = "sworn_declaration"
	DocServiceInvoice    DocumentType = "service_invoice"
	DocRentalAgreement   DocumentType = "rental_agreement"
	DocConstitutionAct   DocumentType = "constitution_act"
)

type DocumentInfo struct {
	Type        DocumentType `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Fields      []FieldInfo  `json:"fields"`
}

type FieldInfo struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

func GetAvailableDocuments() []DocumentInfo {
	return []DocumentInfo{
		{
			Type:        DocContract,
			Name:        "Contrato de Prestación de Servicios",
			Description: "Contrato profesional para freelancers y prestadores de servicios",
			Fields:      ContractFields(),
		},
		{
			Type:        DocNDA,
			Name:        "Acuerdo de Confidencialidad (NDA)",
			Description: "Acuerdo de no divulgación para proteger información sensible",
			Fields:      NDAFields(),
		},
		{
			Type:        DocInvoice,
			Name:        "Factura / Recibo Profesional",
			Description: "Factura o recibo para servicios profesionales",
			Fields:      InvoiceFields(),
		},
		{
			Type:        DocTerms,
			Name:        "Términos y Condiciones",
			Description: "Términos y condiciones para sitio web o aplicación",
			Fields:      TermsFields(),
		},
		{
			Type:        DocPrivacy,
			Name:        "Política de Privacidad",
			Description: "Política de privacidad básica para sitio web o app",
			Fields:      PrivacyFields(),
		},
		{
			Type:        DocTermination,
			Name:        "Acuerdo de Terminación de Servicios",
			Description: "Acuerdo para terminar un contrato de servicios",
			Fields:      TerminationFields(),
		},
		{
			Type:        DocPaymentReceipt,
			Name:        "Recibo de Pago",
			Description: "Recibo de pago para clientes",
			Fields:      PaymentReceiptFields(),
		},
		{
			Type:        DocResignation,
			Name:        "Carta de Renuncia",
			Description: "Carta formal de renuncia laboral",
			Fields:      ResignationFields(),
		},
		{
			Type:        DocPowerOfAttorney,
			Name:        "Poder Simple",
			Description: "Poder general para representation legal",
			Fields:      PowerOfAttorneyFields(),
		},
		{
			Type:        DocSwornDeclaration,
			Name:        "Declaración Jurada",
			Description: "Declaración jurada ante notario",
			Fields:      SwornDeclarationFields(),
		},
		{
			Type:        DocServiceInvoice,
			Name:        "Boleta de Honorarios",
			Description: "Boleta de honorarios para profesionales independientes",
			Fields:      ServiceInvoiceFields(),
		},
		{
			Type:        DocRentalAgreement,
			Name:        "Contrato de Arriendo",
			Description: "Contrato de arriendo de propiedad",
			Fields:      RentalAgreementFields(),
		},
		{
			Type:        DocConstitutionAct,
			Name:        "Acta de Constitución",
			Description: "Acta de constitución de empresa o sociedad",
			Fields:      ConstitutionActFields(),
		},
	}
}

func ContractFields() []FieldInfo {
	return []FieldInfo{
		{Name: "provider_name", Type: "string", Required: true, Description: "Nombre del prestador de servicios"},
		{Name: "provider_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI/Cédula"},
		{Name: "provider_address", Type: "string", Required: true, Description: "Dirección del prestador"},
		{Name: "provider_email", Type: "string", Required: true, Description: "Email del prestador"},
		{Name: "client_name", Type: "string", Required: true, Description: "Nombre del cliente"},
		{Name: "client_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI/Cédula del cliente"},
		{Name: "client_address", Type: "string", Required: true, Description: "Dirección del cliente"},
		{Name: "client_email", Type: "string", Required: true, Description: "Email del cliente"},
		{Name: "service_description", Type: "string", Required: true, Description: "Descripción del servicio"},
		{Name: "amount", Type: "number", Required: true, Description: "Monto total"},
		{Name: "currency", Type: "string", Required: true, Description: "Moneda (MXN/EUR/COP/USD)"},
		{Name: "start_date", Type: "date", Required: true, Description: "Fecha de inicio"},
		{Name: "end_date", Type: "date", Required: true, Description: "Fecha de fin"},
		{Name: "payment_terms", Type: "string", Required: true, Description: " Términos de pago"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
		{Name: "contract_number", Type: "string", Required: false, Description: "Número de contrato (opcional)"},
	}
}

func NDAFields() []FieldInfo {
	return []FieldInfo{
		{Name: "disclosing_name", Type: "string", Required: true, Description: "Nombre de la parte divulgadora"},
		{Name: "disclosing_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "disclosing_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "receiving_name", Type: "string", Required: true, Description: "Nombre de la parte receptora"},
		{Name: "receiving_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "receiving_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "purpose", Type: "string", Required: true, Description: "Propósito de la información"},
		{Name: "duration_years", Type: "number", Required: true, Description: "Duración en años"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
		{Name: "effective_date", Type: "date", Required: true, Description: "Fecha efectiva"},
	}
}

func InvoiceFields() []FieldInfo {
	return []FieldInfo{
		{Name: "provider_name", Type: "string", Required: true, Description: "Nombre del emisor"},
		{Name: "provider_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "provider_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "provider_email", Type: "string", Required: true, Description: "Email"},
		{Name: "client_name", Type: "string", Required: true, Description: "Nombre del cliente"},
		{Name: "client_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "client_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "invoice_number", Type: "string", Required: true, Description: "Número de factura"},
		{Name: "invoice_date", Type: "date", Required: true, Description: "Fecha de emisión"},
		{Name: "service_description", Type: "string", Required: true, Description: "Descripción del servicio"},
		{Name: "amount", Type: "number", Required: true, Description: "Monto"},
		{Name: "currency", Type: "string", Required: true, Description: "Moneda"},
		{Name: "tax_rate", Type: "number", Required: false, Description: "Tasa de impuesto (%)"},
	}
}

func TermsFields() []FieldInfo {
	return []FieldInfo{
		{Name: "company_name", Type: "string", Required: true, Description: "Nombre de la empresa"},
		{Name: "company_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "company_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "company_email", Type: "string", Required: true, Description: "Email de contacto"},
		{Name: "website_url", Type: "string", Required: true, Description: "URL del sitio"},
		{Name: "effective_date", Type: "date", Required: true, Description: "Fecha efectiva"},
	}
}

func PrivacyFields() []FieldInfo {
	return []FieldInfo{
		{Name: "company_name", Type: "string", Required: true, Description: "Nombre de la empresa"},
		{Name: "company_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "company_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "company_email", Type: "string", Required: true, Description: "Email de contacto"},
		{Name: "website_url", Type: "string", Required: true, Description: "URL del sitio"},
		{Name: "effective_date", Type: "date", Required: true, Description: "Fecha efectiva"},
	}
}

func TerminationFields() []FieldInfo {
	return []FieldInfo{
		{Name: "provider_name", Type: "string", Required: true, Description: "Nombre del prestador"},
		{Name: "provider_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "client_name", Type: "string", Required: true, Description: "Nombre del cliente"},
		{Name: "client_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "original_contract_date", Type: "date", Required: true, Description: "Fecha del contrato original"},
		{Name: "termination_date", Type: "date", Required: true, Description: "Fecha de terminación"},
		{Name: "termination_reason", Type: "string", Required: true, Description: "Motivo de terminación"},
		{Name: "settlement_amount", Type: "number", Required: false, Description: "Monto de liquidación"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
	}
}

func PaymentReceiptFields() []FieldInfo {
	return []FieldInfo{
		{Name: "provider_name", Type: "string", Required: true, Description: "Nombre del emisor"},
		{Name: "provider_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "provider_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "provider_email", Type: "string", Required: true, Description: "Email"},
		{Name: "client_name", Type: "string", Required: true, Description: "Nombre del cliente"},
		{Name: "client_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "client_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "receipt_number", Type: "string", Required: true, Description: "Número de recibo"},
		{Name: "receipt_date", Type: "date", Required: true, Description: "Fecha de emisión"},
		{Name: "service_description", Type: "string", Required: true, Description: "Descripción del servicio"},
		{Name: "amount", Type: "number", Required: true, Description: "Monto"},
		{Name: "currency", Type: "string", Required: true, Description: "Moneda"},
		{Name: "payment_method", Type: "string", Required: true, Description: "Método de pago"},
	}
}

func ResignationFields() []FieldInfo {
	return []FieldInfo{
		{Name: "employee_name", Type: "string", Required: true, Description: "Nombre del empleado"},
		{Name: "employee_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "employee_role", Type: "string", Required: true, Description: "Cargo o puesto"},
		{Name: "company_name", Type: "string", Required: true, Description: "Nombre de la empresa"},
		{Name: "company_address", Type: "string", Required: true, Description: "Dirección de la empresa"},
		{Name: "resignation_date", Type: "date", Required: true, Description: "Fecha de renuncia"},
		{Name: "last_working_day", Type: "date", Required: true, Description: "Último día laborado"},
		{Name: "reason", Type: "string", Required: true, Description: "Motivo de renuncia"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
	}
}

func PowerOfAttorneyFields() []FieldInfo {
	return []FieldInfo{
		{Name: "grantor_name", Type: "string", Required: true, Description: "Nombre del otorgante"},
		{Name: "grantor_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "grantor_address", Type: "string", Required: true, Description: "Dirección del otorgante"},
		{Name: "grantor_email", Type: "string", Required: true, Description: "Email del otorgante"},
		{Name: "agent_name", Type: "string", Required: true, Description: "Nombre del apoderado"},
		{Name: "agent_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI del apoderado"},
		{Name: "agent_address", Type: "string", Required: true, Description: "Dirección del apoderado"},
		{Name: "agent_email", Type: "string", Required: true, Description: "Email del apoderado"},
		{Name: "purpose", Type: "string", Required: true, Description: "Finalidad del poder"},
		{Name: "powers_granted", Type: "string", Required: true, Description: "Facultades otorgadas"},
		{Name: "start_date", Type: "date", Required: true, Description: "Fecha de inicio"},
		{Name: "end_date", Type: "date", Required: true, Description: "Fecha de vencimiento"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
		{Name: "notary_required", Type: "boolean", Required: false, Description: "Requiere firma notarial"},
	}
}

func SwornDeclarationFields() []FieldInfo {
	return []FieldInfo{
		{Name: "declarant_name", Type: "string", Required: true, Description: "Nombre del declarante"},
		{Name: "declarant_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "declarant_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "declarant_email", Type: "string", Required: true, Description: "Email"},
		{Name: "declaration_type", Type: "string", Required: true, Description: "Tipo de declaración"},
		{Name: "declaration_text", Type: "string", Required: true, Description: "Texto de la declaración"},
		{Name: "purpose", Type: "string", Required: true, Description: "Finalidad de la declaración"},
		{Name: "before_notary", Type: "boolean", Required: false, Description: "Ante notario"},
		{Name: "notary_name", Type: "string", Required: false, Description: "Nombre del notario"},
		{Name: "notary_location", Type: "string", Required: false, Description: "Ubicación del notario"},
		{Name: "declaration_date", Type: "date", Required: true, Description: "Fecha de declaración"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
	}
}

func ServiceInvoiceFields() []FieldInfo {
	return []FieldInfo{
		{Name: "provider_name", Type: "string", Required: true, Description: "Nombre del emisor"},
		{Name: "provider_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "provider_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "provider_email", Type: "string", Required: true, Description: "Email"},
		{Name: "provider_phone", Type: "string", Required: false, Description: "Teléfono"},
		{Name: "client_name", Type: "string", Required: true, Description: "Nombre del cliente"},
		{Name: "client_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "client_address", Type: "string", Required: true, Description: "Dirección"},
		{Name: "invoice_number", Type: "string", Required: true, Description: "Número de boleta"},
		{Name: "invoice_date", Type: "date", Required: true, Description: "Fecha de emisión"},
		{Name: "service_description", Type: "string", Required: true, Description: "Descripción del servicio"},
		{Name: "amount", Type: "number", Required: true, Description: "Monto bruto"},
		{Name: "currency", Type: "string", Required: true, Description: "Moneda"},
		{Name: "tax_rate", Type: "number", Required: false, Description: "Tasa de impuesto (%)"},
		{Name: "retencion_rate", Type: "number", Required: false, Description: "Retención (%)"},
		{Name: "net_amount", Type: "number", Required: false, Description: "Monto neto"},
	}
}

func RentalAgreementFields() []FieldInfo {
	return []FieldInfo{
		{Name: "owner_name", Type: "string", Required: true, Description: "Nombre del propietario"},
		{Name: "owner_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI"},
		{Name: "owner_address", Type: "string", Required: true, Description: "Dirección del propietario"},
		{Name: "owner_email", Type: "string", Required: true, Description: "Email del propietario"},
		{Name: "owner_phone", Type: "string", Required: false, Description: "Teléfono del propietario"},
		{Name: "tenant_name", Type: "string", Required: true, Description: "Nombre del inquilino"},
		{Name: "tenant_doc", Type: "string", Required: true, Description: "RFC/NIF/DNI del inquilino"},
		{Name: "tenant_address", Type: "string", Required: true, Description: "Dirección del inquilino"},
		{Name: "tenant_email", Type: "string", Required: true, Description: "Email del inquilino"},
		{Name: "tenant_phone", Type: "string", Required: false, Description: "Teléfono del inquilino"},
		{Name: "property_address", Type: "string", Required: true, Description: "Dirección de la propiedad"},
		{Name: "property_type", Type: "string", Required: true, Description: "Tipo de propiedad"},
		{Name: "monthly_rent", Type: "number", Required: true, Description: "Renta mensual"},
		{Name: "currency", Type: "string", Required: true, Description: "Moneda"},
		{Name: "payment_day", Type: "number", Required: true, Description: "Día de pago"},
		{Name: "start_date", Type: "date", Required: true, Description: "Fecha de inicio"},
		{Name: "duration_months", Type: "number", Required: true, Description: "Duración en meses"},
		{Name: "deposit_amount", Type: "number", Required: false, Description: "Monto de depósito"},
		{Name: "maintenance_included", Type: "boolean", Required: false, Description: "Mantenimiento incluido"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
	}
}

func ConstitutionActFields() []FieldInfo {
	return []FieldInfo{
		{Name: "company_name", Type: "string", Required: true, Description: "Nombre de la empresa"},
		{Name: "company_rut", Type: "string", Required: true, Description: "RUT/NIT"},
		{Name: "company_address", Type: "string", Required: true, Description: "Dirección fiscal"},
		{Name: "company_email", Type: "string", Required: true, Description: "Email"},
		{Name: "company_phone", Type: "string", Required: false, Description: "Teléfono"},
		{Name: "company_type", Type: "string", Required: true, Description: "Tipo de sociedad"},
		{Name: "company_purpose", Type: "string", Required: true, Description: "Objeto social"},
		{Name: "capital", Type: "number", Required: true, Description: "Capital social"},
		{Name: "currency", Type: "string", Required: true, Description: "Moneda"},
		{Name: "founders", Type: "array", Required: true, Description: "Fundadores"},
		{Name: "board_members", Type: "array", Required: false, Description: "Miembros del directorio"},
		{Name: "legal_representative", Type: "string", Required: true, Description: "Representante legal"},
		{Name: "legal_rep_doc", Type: "string", Required: true, Description: "Documento del representante"},
		{Name: "registered_address", Type: "string", Required: true, Description: "Domicilio legal"},
		{Name: "registration_date", Type: "date", Required: true, Description: "Fecha de constitución"},
		{Name: "notary_name", Type: "string", Required: true, Description: "Nombre del notario"},
		{Name: "notary_location", Type: "string", Required: true, Description: "Ubicación del notario"},
		{Name: "location", Type: "string", Required: true, Description: "Ciudad y país"},
	}
}