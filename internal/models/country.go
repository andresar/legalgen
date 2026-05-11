package models

type CountryCode string

const (
	CL CountryCode = "CL"
	CO CountryCode = "CO"
	MX CountryCode = "MX"
	AR CountryCode = "AR"
	PE CountryCode = "PE"
)

type Country struct {
	Code           CountryCode
	Name           string
	Currency       string
	CurrencySymbol string
	DocLabel       string
}

var Countries = []Country{
	{Code: "CL", Name: "Chile", Currency: "CLP", CurrencySymbol: "$", DocLabel: "RUT"},
	{Code: "CO", Name: "Colombia", Currency: "COP", CurrencySymbol: "$", DocLabel: "Cédula"},
	{Code: "MX", Name: "México", Currency: "MXN", CurrencySymbol: "$", DocLabel: "RFC"},
	{Code: "AR", Name: "Argentina", Currency: "ARS", CurrencySymbol: "$", DocLabel: "DNI/CUIT"},
	{Code: "PE", Name: "Perú", Currency: "PEN", CurrencySymbol: "S/", DocLabel: "DNI/RUC"},
}

func GetCountry(code string) *Country {
	for _, c := range Countries {
		if string(c.Code) == code {
			return &c
		}
	}
	return &Countries[0]
}

func GetFieldLabelForCountry(fieldName, countryCode string) string {
	labels := map[string]map[string]string{
		"CL": {
			"doc":        "RUT",
			"provider_doc": "RUT del Prestador",
			"client_doc":   "RUT del Cliente",
			"company_doc":  "RUT de la Empresa",
			"employee_doc": "RUT del Empleado",
			"grantor_doc": "RUT del Otorgante",
			"agent_doc":   "RUT del Apoderado",
			"declarant_doc": "RUT del Declarante",
			"tenant_doc": "RUT del Inquilino",
			"legal_rep_doc": "RUT del Representante",
			"owner_doc": "RUT del Propietario",
			"company_rut": "RUT",
			"currency":   "CLP",
		},
		"CO": {
			"doc":        "Cédula de Ciudadanía",
			"provider_doc": "Cédula del Prestador",
			"client_doc":   "Cédula del Cliente",
			"company_doc":  "Cédula de la Empresa",
			"employee_doc": "Cédula del Empleado",
			"grantor_doc": "Cédula del Otorgante",
			"agent_doc":   "Cédula del Apoderado",
			"declarant_doc": "Cédula del Declarante",
			"tenant_doc": "Cédula del Inquilino",
			"legal_rep_doc": "Cédula del Representante",
			"owner_doc": "Cédula del Propietario",
			"company_rut": "NIT",
			"currency":   "COP",
		},
		"MX": {
			"doc":        "RFC",
			"provider_doc": "RFC del Prestador",
			"client_doc":   "RFC del Cliente",
			"company_doc":  "RFC de la Empresa",
			"employee_doc": "RFC del Empleado",
			"grantor_doc": "RFC del Otorgante",
			"agent_doc":   "RFC del Apoderado",
			"declarant_doc": "RFC del Declarante",
			"tenant_doc": "RFC del Inquilino",
			"legal_rep_doc": "RFC del Representante",
			"owner_doc": "RFC del Propietario",
			"company_rut": "RFC",
			"currency":   "MXN",
		},
		"AR": {
			"doc":        "DNI/CUIT",
			"provider_doc": "DNI/CUIT del Prestador",
			"client_doc":   "DNI/CUIT del Cliente",
			"company_doc":  "DNI/CUIT de la Empresa",
			"employee_doc": "DNI/CUIT del Empleado",
			"grantor_doc": "DNI/CUIT del Otorgante",
			"agent_doc":   "DNI/CUIT del Apoderado",
			"declarant_doc": "DNI/CUIT del Declarante",
			"tenant_doc": "DNI/CUIT del Inquilino",
			"legal_rep_doc": "DNI/CUIT del Representante",
			"owner_doc": "DNI/CUIT del Propietario",
			"company_rut": "CUIT",
			"currency":   "ARS",
		},
		"PE": {
			"doc":        "DNI/RUC",
			"provider_doc": "DNI/RUC del Prestador",
			"client_doc":   "DNI/RUC del Cliente",
			"company_doc":  "DNI/RUC de la Empresa",
			"employee_doc": "DNI/RUC del Empleado",
			"grantor_doc": "DNI/RUC del Otorgante",
			"agent_doc":   "DNI/RUC del Apoderado",
			"declarant_doc": "DNI/RUC del Declarante",
			"tenant_doc": "DNI/RUC del Inquilino",
			"legal_rep_doc": "DNI/RUC del Representante",
			"owner_doc": "DNI/RUC del Propietario",
			"company_rut": "RUC",
			"currency":   "PEN",
		},
	}

	if countryLabels, ok := labels[countryCode]; ok {
		if label, ok := countryLabels[fieldName]; ok {
			return label
		}
		if label, ok := countryLabels["doc"]; ok {
			return label
		}
	}
	return "Documento de Identidad"
}

func GetCurrencyForCountry(countryCode string) string {
	return GetCountry(countryCode).Currency
}

func GetCurrencySymbolForCountry(countryCode string) string {
	return GetCountry(countryCode).CurrencySymbol
}