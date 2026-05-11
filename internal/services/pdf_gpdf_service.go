package services

import (
	"fmt"
	"os"
	"strconv"
	"time"

	gpdf "github.com/gpdf-dev/gpdf"
	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/template"

	"legalgen/internal/models"
)

type PDFGpdfService struct {
	fontData []byte
}

func NewPDFGpdfService() *PDFGpdfService {
	fontData, _ := os.ReadFile("fonts/NotoSans.ttf")
	return &PDFGpdfService{fontData: fontData}
}

func (s *PDFGpdfService) createDoc() *template.Document {
	doc := gpdf.NewDocument(
		gpdf.WithPageSize(gpdf.A4),
		gpdf.WithMargins(document.UniformEdges(document.Mm(20))),
		template.WithFont("NotoSans", s.fontData),
		template.WithDefaultFont("NotoSans", 12),
	)
	return doc
}

func (s *PDFGpdfService) GenerateContract(req *models.ContractRequest) ([]byte, error) {
	amount, _ := strconv.ParseFloat(req.Amount, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CONTRATO DE PRESTACIÓN DE SERVICIOS", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(" ", template.FontSize(8))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("ANTECEDENTES", template.FontSize(12), template.Bold())
			c.Text("El presente Contrato de Prestación de Servicios se celebra entre el PRESTADOR DE SERVICIOS y el CLIENTE, en los términos y condiciones siguientes:", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(" ", template.FontSize(6))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PRIMERA. - PARTES DEL CONTRATO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("PRESTADOR: %s, con documento %s, domicilio %s, correo %s.", req.ProviderName, req.ProviderDoc, req.ProviderAddress, req.ProviderEmail), template.FontSize(11))
			c.Text(fmt.Sprintf("CLIENTE: %s, con documento %s, domicilio %s, correo %s.", req.ClientName, req.ClientDoc, req.ClientAddress, req.ClientEmail), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEGUNDA. - OBJETO DEL CONTRATO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El PRESTADOR se compromete a prestar al CLIENTE los siguientes servicios: %s", req.ServiceDescription), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("TERCERA. - DURACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El presente Contrato tendrá una duración desde el %s hasta el %s.", req.StartDate, req.EndDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CUARTA. - REMUNERACIÓN", template.FontSize(12), template.Bold())
			amountStr := fmt.Sprintf("%s %.2f", getCurrencySymbol(req.Currency), amount)
			c.Text(fmt.Sprintf("El CLIENTE se compromete a pagar al PRESTADOR la cantidad de %s.", amountStr), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("QUINTA. - FORMA DE PAGO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El pago se realizará de la siguiente forma: %s", req.PaymentTerms), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEXTA. - OBLIGACIONES DEL PRESTADOR", template.FontSize(12), template.Bold())
			c.Text("1. Prestar el servicio con la debida profesionalidad y diligencia.", template.FontSize(11))
			c.Text("2. Cumplir con los plazos establecidos.", template.FontSize(11))
			c.Text("3. Mantener la confidencialidad de la información del CLIENTE.", template.FontSize(11))
			c.Text("4. Entregar los trabajos terminados en el formato acordado.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SÉPTIMA. - OBLIGACIONES DEL CLIENTE", template.FontSize(12), template.Bold())
			c.Text("1. Proporcionar al PRESTADOR la información necesaria.", template.FontSize(11))
			c.Text("2. Realizar los pagos en los plazos acordados.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("OCTAVA. - LEGISLACIÓN APLICABLE", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El presente Contrato se regirá por las leyes de %s.", req.Location), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(" ", template.FontSize(10))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("FIRMAS", template.FontSize(12), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("POR EL PRESTADOR", template.FontSize(10))
			c.Text(req.ProviderName, template.FontSize(10))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("POR EL CLIENTE", template.FontSize(10))
			c.Text(req.ClientName, template.FontSize(10))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Fecha de emisión: %s", time.Now().Format("02/01/2006")), template.FontSize(9))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateNDA(req *models.NDARequest) ([]byte, error) {
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("ACUERDO DE CONFIDENCIALIDAD (NDA)", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("El presente Acuerdo de Confidencialidad se celebra entre las partes en los términos siguientes:", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PRIMERA. - PARTES", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("PARTE DIVULGADORA: %s, documento %s, domicilio %s.", req.DisclosingName, req.DisclosingDoc, req.DisclosingAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("PARTE RECEPTORA: %s, documento %s, domicilio %s.", req.ReceivingName, req.ReceivingDoc, req.ReceivingAddress), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEGUNDA. - PROPÓSITO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("La información confidencial será utilizada exclusivamente para: %s", req.Purpose), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("TERCERA. - DURACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El presente Acuerdo tendrá una duración de %d años a partir de la fecha efectiva: %s.", req.DurationYears, req.EffectiveDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CUARTA. - LEGISLACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El presente Acuerdo se regirá por las leyes de %s.", req.Location), template.FontSize(11))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateInvoice(req *models.InvoiceRequest) ([]byte, error) {
	amount, _ := strconv.ParseFloat(req.Amount, 64)
	taxRate, _ := strconv.ParseFloat(req.TaxRate, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("FACTURA", template.FontSize(20), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Número: %s", req.InvoiceNumber), template.FontSize(11))
			c.Text(fmt.Sprintf("Fecha: %s", req.InvoiceDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(" ", template.FontSize(6))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("EMISOR:", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Nombre: %s", req.ProviderName), template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.ProviderDoc), template.FontSize(11))
			c.Text(fmt.Sprintf("Dirección: %s", req.ProviderAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("Email: %s", req.ProviderEmail), template.FontSize(11))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("CLIENTE:", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Nombre: %s", req.ClientName), template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.ClientDoc), template.FontSize(11))
			c.Text(fmt.Sprintf("Dirección: %s", req.ClientAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("Email: %s", req.ClientEmail), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(" ", template.FontSize(8))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("DESCRIPCIÓN", template.FontSize(12), template.Bold())
			c.Text(req.ServiceDescription, template.FontSize(11))
		})
	})

	currencySymbol := getCurrencySymbol(req.Currency)

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(" ", template.FontSize(8))
		})
	})

	subtotal := amount
	tax := amount * taxRate / 100
	total := subtotal + tax

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Subtotal: %s %.2f", currencySymbol, subtotal), template.FontSize(11))
			c.Text(fmt.Sprintf("Impuesto (%.2f%%): %s %.2f", taxRate, currencySymbol, tax), template.FontSize(11))
			c.Text(fmt.Sprintf("TOTAL: %s %.2f", currencySymbol, total), template.FontSize(14), template.Bold())
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateTerms(req *models.TermsRequest) ([]byte, error) {
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("TÉRMINOS Y CONDICIONES", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Al acceder y utilizar el sitio web %s, usted acepta estar vinculado por estos Términos y Condiciones.", req.WebsiteURL), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("1. DESCRIPCIÓN DEL SERVICIO", template.FontSize(12), template.Bold())
			c.Text("Proporcionamos herramientas para la generación de documentos legales. El usuario es responsable del uso que haga de estos documentos.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("2. PROPIEDAD INTELECTUAL", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Todo el contenido de este sitio web es propiedad de %s y está protegido por las leyes de propiedad intelectual.", req.CompanyName), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("3. LIMITACIÓN DE RESPONSABILIDAD", template.FontSize(12), template.Bold())
			c.Text("Los documentos generados son plantillas y no constituyen asesoramiento legal.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("4. CONTACTO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Para cualquier consulta sobre estos términos, puede contactarnos en: %s", req.CompanyEmail), template.FontSize(11))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GeneratePrivacy(req *models.PrivacyRequest) ([]byte, error) {
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("POLÍTICA DE PRIVACIDAD", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Fecha efectiva: %s", req.EffectiveDate), template.FontSize(10))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("1. INFORMACIÓN QUE RECOPILAMOS", template.FontSize(12), template.Bold())
			c.Text("Recopilamos información que usted nos proporciona directamente, incluyendo: nombre, correo electrónico, y cualquier otra información.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("2. CÓMO UTILIZAMOS SU INFORMACIÓN", template.FontSize(12), template.Bold())
			c.Text("- Proporcionar y mejorar nuestros servicios", template.FontSize(11))
			c.Text("- Comunicarnos con usted", template.FontSize(11))
			c.Text("- Cumplir con obligaciones legales", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("3. COMPARTICIÓN DE INFORMACIÓN", template.FontSize(12), template.Bold())
			c.Text("No vendemos sus datos personales. Podemos compartir información con proveedores de servicios que nos ayudan a operar.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("4. DERECHOS DEL USUARIO", template.FontSize(12), template.Bold())
			c.Text("Usted tiene derecho a:", template.FontSize(11))
			c.Text("- Acceder a sus datos personales", template.FontSize(11))
			c.Text("- Rectificar datos inexactos", template.FontSize(11))
			c.Text("- Solicitar la eliminación de sus datos", template.FontSize(11))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateTermination(req *models.TerminationRequest) ([]byte, error) {
	settlementAmount, _ := strconv.ParseFloat(req.SettlementAmount, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("ACUERDO DE TERMINACIÓN DE SERVICIOS", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("El presente Acuerdo de Terminación de Servicios se celebra entre las partes para formalizar la terminación del contrato original.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PRIMERA. - PARTES", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("PRESTADOR: %s, documento %s", req.ProviderName, req.ProviderDoc), template.FontSize(11))
			c.Text(fmt.Sprintf("CLIENTE: %s, documento %s", req.ClientName, req.ClientDoc), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEGUNDA. - TERMINACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El contrato original dated %s queda terminado de mutuo acuerdo a partir del %s.", req.OriginalContractDate, req.TerminationDate), template.FontSize(11))
			c.Text(fmt.Sprintf("Motivo de terminación: %s", req.TerminationReason), template.FontSize(11))
		})
	})

	if settlementAmount > 0 {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text(fmt.Sprintf("Monto de liquidación: %.2f", settlementAmount), template.FontSize(11))
			})
		})
	} else {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text("No existe monto de liquidación pendiente entre las partes.", template.FontSize(11))
			})
		})
	}

	return doc.Generate()
}

func (s *PDFGpdfService) GeneratePaymentReceipt(req *models.PaymentReceiptRequest) ([]byte, error) {
	amount, _ := strconv.ParseFloat(req.Amount, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("RECIBO DE PAGO", template.FontSize(20), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Recibo N°: %s", req.ReceiptNumber), template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Fecha: %s", req.ReceiptDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("RECIBÍ DE:", template.FontSize(12), template.Bold())
			c.Text(req.ClientName, template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.ClientDoc), template.FontSize(11))
			c.Text(req.ClientAddress, template.FontSize(11))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("LA CANTIDAD DE:", template.FontSize(12), template.Bold())
			amountStr := fmt.Sprintf("%s %.2f", getCurrencySymbol(req.Currency), amount)
			c.Text(amountStr, template.FontSize(14), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("POR CONCEPTO DE:", template.FontSize(12), template.Bold())
			c.Text(req.ServiceDescription, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("MÉTODO DE PAGO: " + req.PaymentMethod, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("EL RECIBO", template.FontSize(11), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(10))
			c.Text("Firma del Emisor", template.FontSize(9))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(10))
			c.Text("Recibí conforme", template.FontSize(9))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Emisor: %s", req.ProviderName), template.FontSize(9))
			c.Text(fmt.Sprintf("Documento: %s", req.ProviderDoc), template.FontSize(9))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateResignationLetter(req *models.ResignationLetterRequest) ([]byte, error) {
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CARTA DE RENUNCIA", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Lugar y fecha: %s, %s", req.Location, req.ResignationDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Señores: %s", req.CompanyName), template.FontSize(11))
			c.Text(req.CompanyAddress, template.FontSize(11))
			c.Text("Presente.-", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Asunto: Renuncia voluntaria al cargo", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("De mi consideración:", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Por medio de la presente, yo, " + req.EmployeeName + ", portador(a) del documento de identidad " + req.EmployeeDoc + ", me dirijo a ustedes para comunicar mi decisión de renunciar voluntariamente a mi cargo de " + req.EmployeeRole + ", effective a partir del " + req.LastWorkingDay + ".", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Motivo de la renuncia:", template.FontSize(11), template.Bold())
			c.Text(req.Reason, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Agradezco la oportunidad de haber formado parte de la empresa y me encuentro a disposición para realizar la entrega correspondiente de mis funciones y herramientas de trabajo.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Atentamente,", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(20)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text(req.EmployeeName, template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.EmployeeDoc), template.FontSize(10))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GeneratePowerOfAttorney(req *models.PowerOfAttorneyRequest) ([]byte, error) {
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PODER SIMPLE", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("En la ciudad de " + req.Location + ", a " + req.StartDate + ", se constituye el presente Poder Simple.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PRIMERA. - OTORGANTE", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Nombre: %s", req.GrantorName), template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.GrantorDoc), template.FontSize(11))
			c.Text(fmt.Sprintf("Dirección: %s", req.GrantorAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("Email: %s", req.GrantorEmail), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEGUNDA. - APODERADO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Nombre: %s", req.AgentName), template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.AgentDoc), template.FontSize(11))
			c.Text(fmt.Sprintf("Dirección: %s", req.AgentAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("Email: %s", req.AgentEmail), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("TERCERA. - OBJETO DEL PODER", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Finalidad: %s", req.Purpose), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CUARTA. - FACULTADES OTORGADAS", template.FontSize(12), template.Bold())
			c.Text(req.PowersGranted, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("QUINTA. - DURACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El presente poder tendrá vigencia desde el %s hasta el %s.", req.StartDate, req.EndDate), template.FontSize(11))
		})
	})

	if req.NotaryRequired {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
		})
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text("SEXTA. - FIRMA NOTARIAL", template.FontSize(12), template.Bold())
				c.Text("El presente poder requiere firma y protocolización ante notario público.", template.FontSize(11))
			})
		})
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("FIRMAS", template.FontSize(12), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("OTORGANTE", template.FontSize(10))
			c.Text(req.GrantorName, template.FontSize(10))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("APODERADO", template.FontSize(10))
			c.Text(req.AgentName, template.FontSize(10))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateSwornDeclaration(req *models.SwornDeclarationRequest) ([]byte, error) {
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("DECLARACIÓN JURADA", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Tipo: %s", req.DeclarationType), template.FontSize(12), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Yo, " + req.DeclarantName + ", portador(a) del documento de identidad " + req.DeclarantDoc + ", con domicilio en " + req.DeclarantAddress + ", ante usted declaro bajo juramento que:", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("DECLARACIÓN:", template.FontSize(12), template.Bold())
			c.Text(req.DeclarationText, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("FINALIDAD:", template.FontSize(12), template.Bold())
			c.Text(req.Purpose, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Declaro que la información proporcionada es verídica y correcta, siendo consciente de las responsabilidades legales que me corresponden en caso de falsos testimonio.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	if req.BeforeNotary {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text(fmt.Sprintf("ANTE: %s, %s", req.NotaryName, req.NotaryLocation), template.FontSize(11))
			})
		})
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Fecha: %s, %s", req.DeclarationDate, req.Location), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("Firma del Declarante", template.FontSize(10))
			c.Text(req.DeclarantName, template.FontSize(10))
		})
	})

	if req.BeforeNotary {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
		})
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text("_________________________", template.FontSize(11))
				c.Text("Firma y Sello del Notario", template.FontSize(10))
			})
		})
	}

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateServiceInvoice(req *models.ServiceInvoiceRequest) ([]byte, error) {
	amount, _ := strconv.ParseFloat(req.Amount, 64)
	taxRate, _ := strconv.ParseFloat(req.TaxRate, 64)
	retencionRate, _ := strconv.ParseFloat(req.RetencionRate, 64)
	netAmount, _ := strconv.ParseFloat(req.NetAmount, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("BOLETA DE HONORARIOS", template.FontSize(20), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("N°: %s", req.InvoiceNumber), template.FontSize(12))
			c.Text(fmt.Sprintf("Fecha: %s", req.InvoiceDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("PRESTADOR DE SERVICIOS:", template.FontSize(11), template.Bold())
			c.Text(req.ProviderName, template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.ProviderDoc), template.FontSize(10))
			c.Text(req.ProviderAddress, template.FontSize(10))
			c.Text(fmt.Sprintf("Email: %s", req.ProviderEmail), template.FontSize(10))
			if req.ProviderPhone != "" {
				c.Text(fmt.Sprintf("Teléfono: %s", req.ProviderPhone), template.FontSize(10))
			}
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("CLIENTE:", template.FontSize(11), template.Bold())
			c.Text(req.ClientName, template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.ClientDoc), template.FontSize(10))
			c.Text(req.ClientAddress, template.FontSize(10))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("DESCRIPCIÓN DEL SERVICIO:", template.FontSize(11), template.Bold())
			c.Text(req.ServiceDescription, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	currencySymbol := getCurrencySymbol(req.Currency)
	bruto := amount
	var tax, retencion, neto float64

	if taxRate > 0 {
		tax = amount * taxRate / 100
	}
	if retencionRate > 0 {
		retencion = amount * retencionRate / 100
	}
	if netAmount > 0 {
		neto = netAmount
	} else {
		neto = bruto + tax - retencion
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Monto Bruto: %s %.2f", currencySymbol, bruto), template.FontSize(11))
			if taxRate > 0 {
				c.Text(fmt.Sprintf("Impuesto (%.2f%%): %s %.2f", taxRate, currencySymbol, tax), template.FontSize(10))
			}
			if retencionRate > 0 {
				c.Text(fmt.Sprintf("Retención (%.2f%%): %s %.2f", retencionRate, currencySymbol, retencion), template.FontSize(10))
			}
			c.Text(fmt.Sprintf("MONTO NETO A PAGAR: %s %.2f", currencySymbol, neto), template.FontSize(12), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("Firma del Prestador", template.FontSize(10))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateRentalAgreement(req *models.RentalAgreementRequest) ([]byte, error) {
	monthlyRent, _ := strconv.ParseFloat(req.MonthlyRent, 64)
	depositAmount, _ := strconv.ParseFloat(req.DepositAmount, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CONTRATO DE ARRENDAMIENTO", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("En la ciudad de " + req.Location + ", a " + req.StartDate + ", se suscribe el presente Contrato de Arrendamiento.", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PRIMERA. - PARTES", template.FontSize(12), template.Bold())
			c.Text("ARRENDADOR:", template.FontSize(11))
			c.Text(fmt.Sprintf("Nombre: %s", req.OwnerName), template.FontSize(10))
			c.Text(fmt.Sprintf("Documento: %s", req.OwnerDoc), template.FontSize(10))
			c.Text(fmt.Sprintf("Dirección: %s", req.OwnerAddress), template.FontSize(10))
			c.Text(fmt.Sprintf("Email: %s", req.OwnerEmail), template.FontSize(10))
			c.Text(" ", template.FontSize(4))
			c.Text("ARRATARIO:", template.FontSize(11))
			c.Text(fmt.Sprintf("Nombre: %s", req.TenantName), template.FontSize(10))
			c.Text(fmt.Sprintf("Documento: %s", req.TenantDoc), template.FontSize(10))
			c.Text(fmt.Sprintf("Dirección: %s", req.TenantAddress), template.FontSize(10))
			c.Text(fmt.Sprintf("Email: %s", req.TenantEmail), template.FontSize(10))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEGUNDA. - PROPIEDAD", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Dirección: %s", req.PropertyAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("Tipo: %s", req.PropertyType), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("TERCERA. - DURACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("El contrato tendrá una duración de %d meses, a partir del %s.", req.DurationMonths, req.StartDate), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CUARTA. - RENTA", template.FontSize(12), template.Bold())
			currencySymbol := getCurrencySymbol(req.Currency)
			c.Text(fmt.Sprintf("Monto mensual: %s %.2f", currencySymbol, monthlyRent), template.FontSize(11))
			c.Text(fmt.Sprintf("Día de pago: %d de cada mes", req.PaymentDay), template.FontSize(11))
		})
	})

	if depositAmount > 0 {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
		})
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text("QUINTA. - DEPÓSITO", template.FontSize(12), template.Bold())
				currencySymbol := getCurrencySymbol(req.Currency)
				c.Text(fmt.Sprintf("Monto del depósito: %s %.2f", currencySymbol, depositAmount), template.FontSize(11))
			})
		})
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	maintenanceText := "No incluido"
	if req.MaintenanceIncluded {
		maintenanceText = "Incluido"
	}
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEXTA. - MANTENIMIENTO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Mantenimiento: %s", maintenanceText), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("FIRMAS", template.FontSize(12), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("ARRENDADOR", template.FontSize(10))
			c.Text(req.OwnerName, template.FontSize(10))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text("ARRATARIO", template.FontSize(10))
			c.Text(req.TenantName, template.FontSize(10))
		})
	})

	return doc.Generate()
}

func (s *PDFGpdfService) GenerateConstitutionAct(req *models.ConstitutionActRequest) ([]byte, error) {
	capital, _ := strconv.ParseFloat(req.Capital, 64)
	doc := s.createDoc()
	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("ACTA DE CONSTITUCIÓN", template.FontSize(16), template.Bold(), template.AlignCenter())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("En " + req.NotaryLocation + ", a " + req.RegistrationDate + ", ante el notario " + req.NotaryName + ", comparecen los siguientes fundadores:", template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	for i, founder := range req.Founders {
		fCap, _ := strconv.ParseFloat(founder.Capital, 64)
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text(fmt.Sprintf("FUNDADOR %d:", i+1), template.FontSize(11), template.Bold())
				c.Text(fmt.Sprintf("Nombre: %s", founder.Name), template.FontSize(10))
				c.Text(fmt.Sprintf("Documento: %s", founder.Doc), template.FontSize(10))
				c.Text(fmt.Sprintf("Dirección: %s", founder.Address), template.FontSize(10))
				c.Text(fmt.Sprintf("Capital: %.2f | Acciones: %d", fCap, founder.Shares), template.FontSize(10))
			})
		})
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("PRIMERA. - DENOMINACIÓN", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("La sociedad se denominará: %s", req.CompanyName), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(6)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEGUNDA. - TIPO SOCIAL", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Tipo: %s", req.CompanyType), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(6)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("TERCERA. - OBJETO SOCIAL", template.FontSize(12), template.Bold())
			c.Text(req.CompanyPurpose, template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(6)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("CUARTA. - DOMICILIO", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Domicilio legal: %s", req.RegisteredAddress), template.FontSize(11))
			c.Text(fmt.Sprintf("Dirección fiscal: %s", req.CompanyAddress), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(6)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("QUINTA. - CAPITAL", template.FontSize(12), template.Bold())
			currencySymbol := getCurrencySymbol(req.Currency)
			c.Text(fmt.Sprintf("Capital social: %s %.2f", currencySymbol, capital), template.FontSize(11))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(6)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("SEXTA. - REPRESENTACIÓN LEGAL", template.FontSize(12), template.Bold())
			c.Text(fmt.Sprintf("Representante legal: %s", req.LegalRepresentative), template.FontSize(11))
			c.Text(fmt.Sprintf("Documento: %s", req.LegalRepDoc), template.FontSize(11))
		})
	})

	if len(req.BoardMembers) > 0 {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(6)) })
		})
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text("SÉPTIMA. - DIRECTORIO", template.FontSize(12), template.Bold())
				for i, member := range req.BoardMembers {
					c.Text(fmt.Sprintf("Miembro %d: %s - %s", i+1, member.Name, member.Role), template.FontSize(10))
				}
			})
		})
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(15)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("FIRMAS DE LOS FUNDADORES", template.FontSize(12), template.Bold())
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(8)) })
	})

	for _, founder := range req.Founders {
		page.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Text("_________________________  " + founder.Name, template.FontSize(10))
			})
		})
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) { c.Text(" ", template.FontSize(10)) })
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("_________________________", template.FontSize(11))
			c.Text(req.NotaryName + " - Notario", template.FontSize(10))
		})
	})

	return doc.Generate()
}

func getCurrencySymbol(currency string) string {
	switch currency {
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "CLP", "MXN", "ARS":
		return "$"
	default:
		return "$"
	}
}