package services

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"

	"legalgen/internal/models"
)

func normalizeText(s string) string {
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
		"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U",
		"ñ", "n", "Ñ", "N",
	)
	return replacer.Replace(s)
}

type PDFService struct{}

func NewPDFService() *PDFService {
	return &PDFService{}
}

func (s *PDFService) createPDF() *gofpdf.Fpdf {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(20, 20, 20)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 11)
	return pdf
}

func (s *PDFService) GenerateContract(req *models.ContractRequest) ([]byte, error) {
	amount, _ := strconv.ParseFloat(req.Amount, 64)
	pdf := s.createPDF()

	s.addHeader(pdf, "CONTRATO DE PRESTACIÓN DE SERVICIOS")
	pdf.Ln(10)

	s.addSectionTitle(pdf, "ANTECEDENTES")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "El presente Contrato de Prestación de Servicios (en adelante el 'Contrato') se celebra entre el PRESTADOR DE SERVICIOS y el CLIENTE, en los términos y condiciones siguientes:", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "PRIMERA. - PARTES DEL CONTRATO")
	pdf.SetFont("Helvetica", "", 11)

	contractNum := req.ContractNumber
	if contractNum == "" {
		contractNum = fmt.Sprintf("C-%d", time.Now().Unix())
	}

	pdf.MultiCell(0, 5, fmt.Sprintf("PRESTADOR: %s, con documento de identificación %s, con domicilio en %s, correo electrónico %s (en adelante 'PRESTADOR').", req.ProviderName, req.ProviderDoc, req.ProviderAddress, req.ProviderEmail), "", "", false)
	pdf.Ln(3)
	pdf.MultiCell(0, 5, fmt.Sprintf("CLIENTE: %s, con documento de identificación %s, con domicilio en %s, correo electrónico %s (en adelante 'CLIENTE').", req.ClientName, req.ClientDoc, req.ClientAddress, req.ClientEmail), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SEGUNDA. - OBJETO DEL CONTRATO")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("El PRESTADOR se compromete a prestar al CLIENTE los siguientes servicios: %s", req.ServiceDescription), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "TERCERA. - DURACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("El presente Contrato tendrá una duración desde el %s hasta el %s.", req.StartDate, req.EndDate), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "CUARTA. - REMUNERACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	amountStr := fmt.Sprintf("%s %.2f", s.getCurrencySymbol(req.Currency), amount)
	pdf.MultiCell(0, 5, fmt.Sprintf("El CLIENTE se compromete a pagar al PRESTADOR la cantidad total de %s (%s) por la prestación de los servicios objeto del presente Contrato.", amountStr, s.numberToWords(amount)), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "QUINTA. - FORMA DE PAGO")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("El pago se realizará de la siguiente forma: %s", req.PaymentTerms), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SEXTA. - OBLIGACIONES DEL PRESTADOR")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "1. Prestar el servicio con la debida profesionalidad y diligencia.\n2. Cumplir con los plazos establecidos.\n3. Mantener la confidencialidad de la información del CLIENTE.\n4. Entregar los trabajos terminados en el formato acordado.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SÉPTIMA. - OBLIGACIONES DEL CLIENTE")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "1. Proporcionar al PRESTADOR la información necesaria para la prestación del servicio.\n2. Realizar los pagos en los plazos acordados.\n3. Comunicar cualquier incidencia o modificación requerida.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "OCTAVA. - PROPIEDAD INTELECTUAL")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Los derechos de propiedad intelectual sobre los trabajos realizados corresponderán al CLIENTE una vez realizado el pago total acordad.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "NOVENA. - CONFIDENCIALIDAD")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Ambas partes se comprometen a mantener la confidencialidad de toda la información intercambiada con motivo del presente Contrato, no divulgándola a terceros sin autorización expresa.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "DÉCIMA. - TERMINACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Cualquiera de las partes podrá dar por terminado el presente Contrato de forma anticipada, previa comunicación escrita con al menos 15 días de antelación. En caso de incumplimiento por alguna de las partes, la terminación será inmediata.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "DÉCIMA PRIMERA. - LEGISLACIÓN APLICABLE")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("El presente Contrato se regirá por las leyes de %s. Para cualquier disputa derivada del mismo, las partes renuncian a cualquier otro fuero y se someten a los tribunales de %s.", req.Location, req.Location), "", "", false)
	pdf.Ln(10)

	s.addSectionTitle(pdf, "FIRMAS")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(80, 10, "POR EL PRESTADOR:")
	pdf.CellFormat(80, 10, "POR EL CLIENTE:", "", 0, "L", false, 0, "")
	pdf.Ln(15)

	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(80, 5, "_________________________")
	pdf.Cell(80, 5, "_________________________")
	pdf.Ln(5)
	pdf.Cell(80, 5, req.ProviderName)
	pdf.Cell(80, 5, req.ClientName)

	pdf.Ln(20)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha de emisión: %s", time.Now().Format("02/01/2006")))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("Número de contrato: %s", contractNum))

	s.addFooter(pdf)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *PDFService) GenerateNDA(req *models.NDARequest) ([]byte, error) {
	pdf := s.createPDF()

	s.addHeader(pdf, "ACUERDO DE CONFIDENCIALIDAD (NDA)")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "El presente Acuerdo de Confidencialidad (en adelante el 'Acuerdo') se celebra entre la PARTE DIVULGADORA y la PARTE RECEPTORA, en los términos siguientes:", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "PRIMERA. - PARTES")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("PARTE DIVULGADORA: %s, con documento %s, domicilio en %s.", req.DisclosingName, req.DisclosingDoc, req.DisclosingAddress), "", "", false)
	pdf.Ln(3)
	pdf.MultiCell(0, 5, fmt.Sprintf("PARTE RECEPTORA: %s, con documento %s, domicilio en %s.", req.ReceivingName, req.ReceivingDoc, req.ReceivingAddress), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SEGUNDA. - INFORMACIÓN CONFIDENCIAL")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Se considera 'Información Confidencial' toda aquella información técnica, comercial, financiera, operativa o de cualquier otra naturaleza que una parte divulgue a la otra con motivo de las negociaciones o relación comercial entre ambas, incluyendo pero no limitándose a: proyectos, diseños, metodologías, precios, clientes, proveedores y estrategias de negocio.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "TERCERA. - PROPÓSITO")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("La información confidencial será utilizada exclusivamente para: %s", req.Purpose), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "CUARTA. - OBLIGACIONES DE LA PARTE RECEPTORA")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "La PARTE RECEPTORA se compromete a:\n1. Mantener la información confidencial de forma estrictamente confidencial.\n2. No divulgarla a terceros sin autorización previa y por escrito.\n3. No utilizarla para fines distintos al propósito establecido.\n4. Implementar las medidas de seguridad necesarias para proteger la información.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "QUINTA. - DURACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("El presente Acuerdo tendrá una duración de %d años a partir de la fecha de efectiva: %s. Las obligaciones de confidencialidad permanecerán vigentes por un período adicional de 2 años después de la expiración del Acuerdo.", req.DurationYears, req.EffectiveDate), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SEXTA. - EXCLUSIONES")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "La obligación de confidencialidad no aplicará a información que:\n1. Sea de dominio público o pase a serlo sin Violación del presente Acuerdo.\n2. Ya sea conocida por la PARTE RECEPTORA antes de su divulgación.\n3. Sea recibida de terceros de forma lícita.\n4. Sea requerida por ley o resolución judicial.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SÉPTIMA. - DEVOLUCIÓN DE INFORMACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Upon termination or at the request of the DISCLOSING PARTY, the RECEIVING PARTY shall return or destroy all confidential information, retaining no copies.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "OCTAVA. - LEGISLACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("El presente Acuerdo se regirá por las leyes de %s.", req.Location), "", "", false)
	pdf.Ln(15)

	s.addSectionTitle(pdf, "FIRMAS")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(80, 10, "PARTE DIVULGADORA:")
	pdf.CellFormat(80, 10, "PARTE RECEPTORA:", "", 0, "L", false, 0, "")
	pdf.Ln(15)

	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(80, 5, "_________________________")
	pdf.Cell(80, 5, "_________________________")
	pdf.Ln(5)
	pdf.Cell(80, 5, req.DisclosingName)
	pdf.Cell(80, 5, req.ReceivingName)

	pdf.Ln(20)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha efectiva: %s", req.EffectiveDate))

	s.addFooter(pdf)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *PDFService) GenerateInvoice(req *models.InvoiceRequest) ([]byte, error) {
	amount, _ := strconv.ParseFloat(req.Amount, 64)
	taxRate, _ := strconv.ParseFloat(req.TaxRate, 64)
	pdf := s.createPDF()

	s.addHeaderInvoice(pdf, "FACTURA / RECIBO PROFESIONAL")
	pdf.Ln(5)

	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(90, 5, "EMISOR:")
	pdf.Cell(90, 5, "CLIENTE:")
	pdf.Ln(5)

	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(90, 5, req.ProviderName)
	pdf.Cell(90, 5, req.ClientName)
	pdf.Ln(4)
	pdf.Cell(90, 5, fmt.Sprintf("NIF/DNI: %s", req.ProviderDoc))
	pdf.Cell(90, 5, fmt.Sprintf("NIF/DNI: %s", req.ClientDoc))
	pdf.Ln(4)
	pdf.Cell(90, 5, req.ProviderAddress)
	pdf.Cell(90, 5, req.ClientAddress)
	pdf.Ln(4)
	pdf.Cell(90, 5, req.ProviderEmail)

	pdf.Ln(10)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(40, 8, "Número de Factura:")
	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(50, 8, req.InvoiceNumber)
	pdf.Ln(6)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(40, 8, "Fecha de Emisión:")
	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(50, 8, req.InvoiceDate)

	pdf.Ln(10)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(130, 8, "DESCRIPCIÓN DEL SERVICIO")
	pdf.Cell(30, 8, "IMPORTE")
	pdf.Ln(6)

	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(130, 8, req.ServiceDescription)
	pdf.Cell(30, 8, fmt.Sprintf("%s %.2f", s.getCurrencySymbol(req.Currency), amount))
	pdf.Ln(10)

	subtotal := amount
	var tax float64
	if taxRate > 0 {
		tax = amount * (taxRate / 100)
	}

	pdf.SetFont("Helvetica", "", 10)
	if taxRate > 0 {
		pdf.Cell(130, 6, fmt.Sprintf("Subtotal:"))
		pdf.Cell(30, 6, fmt.Sprintf("%s %.2f", s.getCurrencySymbol(req.Currency), subtotal))
		pdf.Ln(5)
		pdf.Cell(130, 6, fmt.Sprintf("Impuesto (%s%%):", strconv.FormatFloat(taxRate, 'f', 2, 64)))
		pdf.Cell(30, 6, fmt.Sprintf("%s %.2f", s.getCurrencySymbol(req.Currency), tax))
		pdf.Ln(5)
	}

	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(130, 8, "TOTAL:")
	pdf.Cell(30, 8, fmt.Sprintf("%s %.2f", s.getCurrencySymbol(req.Currency), subtotal+tax))

	pdf.Ln(20)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha de emisión: %s", time.Now().Format("02/01/2006")))

	s.addFooter(pdf)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *PDFService) GenerateTerms(req *models.TermsRequest) ([]byte, error) {
	pdf := s.createPDF()

	s.addHeader(pdf, "TÉRMINOS Y CONDICIONES")
	pdf.Ln(5)

	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(0, 5, fmt.Sprintf("Sitio web: %s", req.WebsiteURL))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("Empresa: %s", req.CompanyName))
	pdf.Cell(0, 5, fmt.Sprintf("NIF: %s", req.CompanyDoc))
	pdf.Ln(10)

	s.addSectionTitle(pdf, "1. ACEPTACIÓN DE TÉRMINOS")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("Al acceder y utilizar el sitio web %s, usted acepta estar vinculado por estos Términos y Condiciones. Si no está de acuerdo con alguno de estos términos, por favor no utilice este sitio.", req.WebsiteURL), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "2. DESCRIPCIÓN DEL SERVICIO")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Proporcionamos herramientas para la generación de documentos legales. El usuario es responsable del uso que haga de estos documentos y debe consultar con un profesional del derecho para casos específicos.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "3. PROPIEDAD INTELECTUAL")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("Todo el contenido de este sitio web es propiedad de %s y está protegido por las leyes de propiedad intelectual. Queda prohibida la reproducción total o parcial sin autorización.", req.CompanyName), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "4. LIMITACIÓN DE RESPONSABILIDAD")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Los documentos generados son plantillas padrão y no constituyen asesoramiento legal. No garantizamos que los documentos sean apropiados para cualquier jurisdicción específica.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "5. PRIVACIDAD")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "El tratamiento de sus datos personales se regirá por nuestra Política de Privacidad, disponible en nuestro sitio web.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "6. MODIFICACIONES")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("%s se reserva el derecho de modificar estos Términos y Condiciones en cualquier momento. Las modificaciones entrarán en vigor desde su publicación en el sitio.", req.CompanyName), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "7. CONTACTO")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("Para cualquier consulta sobre estos términos, puede contactarnos en: %s", req.CompanyEmail), "", "", false)
	pdf.Ln(15)

	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha efectiva: %s", req.EffectiveDate))

	s.addFooter(pdf)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *PDFService) GeneratePrivacy(req *models.PrivacyRequest) ([]byte, error) {
	pdf := s.createPDF()

	s.addHeader(pdf, "POLÍTICA DE PRIVACIDAD")
	pdf.Ln(5)

	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(0, 5, fmt.Sprintf("Sitio web: %s", req.WebsiteURL))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("Empresa: %s", req.CompanyName))
	pdf.Cell(0, 5, fmt.Sprintf("NIF: %s", req.CompanyDoc))
	pdf.Ln(10)

	s.addSectionTitle(pdf, "1. INFORMACIÓN QUE RECOPILAMOS")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Recopilamos información que usted nos proporciona directamente, incluyendo: nombre, correo electrónico, y cualquier otra información que proporcione al utilizar nuestros servicios.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "2. CÓMO UTILIZAMOS SU INFORMACIÓN")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Utilizamos su información para:\n- Proporcionar y mejorar nuestros servicios\n- Comunicarnos con usted\n- Cumplir con obligaciones legales\n- Protegernos contra fraudes y abusos", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "3. COMPARTICIÓN DE INFORMACIÓN")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "No vendemos sus datos personales. Podemos compartir información con proveedores de servicios que nos ayudan a operar nuestro sitio, siempre bajo estrictos acuerdos de confidencialidad.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "4. SEGURIDAD")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Implementamos medidas de seguridad apropiadas para proteger sus datos contra accesos no autorizados, alteraciones, divulgaciones o destrucciones.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "5. SUS DERECHOS")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Usted tiene derecho a:\n- Acceder a sus datos personales\n- Rectificar datos inexactos\n- Solicitar la eliminación de sus datos\n- Oponerse al tratamiento de sus datos", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "6. COOKIES")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, "Utilizamos cookies para mejorar su experiencia. Puede configurar su navegador para rechazar cookies, aunque esto puede afectar algunas funcionalidades del sitio.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "7. CAMBIOS A ESTA POLÍTICA")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("%s puede actualizar esta política ocasionalmente. Le notificaremos sobre cambios significativos mediante un aviso en nuestro sitio.", req.CompanyName), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "8. CONTACTO")
	pdf.SetFont("Helvetica", "", 10)
	pdf.MultiCell(0, 5, fmt.Sprintf("Para ejercer sus derechos o realizar consultas sobre esta política, contactenos en: %s", req.CompanyEmail), "", "", false)
	pdf.Ln(15)

	pdf.SetFont("Helvetica", "B", 10)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha efectiva: %s", req.EffectiveDate))

	s.addFooter(pdf)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *PDFService) GenerateTermination(req *models.TerminationRequest) ([]byte, error) {
	settlementAmount, _ := strconv.ParseFloat(req.SettlementAmount, 64)
	pdf := s.createPDF()

	s.addHeader(pdf, "ACUERDO DE TERMINACIÓN DE SERVICIOS")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "El presente Acuerdo de Terminación de Servicios (en adelante el 'Acuerdo') se celebra entre las partes indicadas para formalizar la terminación del contrato de servicios original.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "PRIMERA. - PARTES")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("PRESTADOR: %s, con documento %s", req.ProviderName, req.ProviderDoc), "", "", false)
	pdf.Ln(3)
	pdf.MultiCell(0, 5, fmt.Sprintf("CLIENTE: %s, con documento %s", req.ClientName, req.ClientDoc), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SEGUNDA. - CONTRATO ORIGINAL")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("Las partes reconocen que existía un contrato de servicios vigente desde el %s que ahora será terminado mediante el presente Acuerdo.", req.OriginalContractDate), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "TERCERA. - TERMINACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("Ambas partes acuerdan que el contrato de servicios quedará terminado de mutuo acuerdo a partir del %s.", req.TerminationDate), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "CUARTA. - MOTIVO")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, fmt.Sprintf("Motivo de terminación: %s", req.TerminationReason), "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "QUINTA. - LIQUIDACIÓN")
	pdf.SetFont("Helvetica", "", 11)
	if settlementAmount > 0 {
		pdf.MultiCell(0, 5, fmt.Sprintf("Las partes acuerdan que el monto de liquidación asciende a %.2f, que será pagado según los términos acordados entre las partes.", settlementAmount), "", "", false)
	} else {
		pdf.MultiCell(0, 5, "Las partes acuerdan que no existe monto de liquidación pendiente entre ellas.", "", "", false)
	}
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SEXTA. - DEVOLUCIÓN DE MATERIALES")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Ambas partes se comprometen a devolver cualquier material, documentación o información que pudieran haber recibido durante la vigencia del contrato original.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "SÉPTIMA. - CONFIDENCIALIDAD")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Las obligaciones de confidencialidad establecidas en el contrato original permanecerán vigentes según lo allí dispuesto.", "", "", false)
	pdf.Ln(5)

	s.addSectionTitle(pdf, "OCTAVA. - NO RECLAMACIONES")
	pdf.SetFont("Helvetica", "", 11)
	pdf.MultiCell(0, 5, "Las partes declaran que no existen reclamaciones, demandas o acciones pendientes entre ellas relacionadas con el contrato original, y se reconocen mutuamente satisfechas con la ejecución del mismo.", "", "", false)
	pdf.Ln(15)

	s.addSectionTitle(pdf, "FIRMAS")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(80, 10, "PRESTADOR:")
	pdf.CellFormat(80, 10, "CLIENTE:", "", 0, "L", false, 0, "")
	pdf.Ln(15)

	pdf.SetFont("Helvetica", "", 10)
	pdf.Cell(80, 5, "_________________________")
	pdf.Cell(80, 5, "_________________________")
	pdf.Ln(5)
	pdf.Cell(80, 5, req.ProviderName)
	pdf.Cell(80, 5, req.ClientName)

	pdf.Ln(20)
	pdf.SetFont("Helvetica", "", 9)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha de suscripción: %s", time.Now().Format("02/01/2006")))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("Lugar: %s", req.Location))

	s.addFooter(pdf)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *PDFService) addHeader(pdf *gofpdf.Fpdf, title string) {
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, title, "", 1, "C", false, 0, "")
	pdf.SetLineWidth(0.5)
	pdf.Line(20, pdf.GetY()+2, 190, pdf.GetY()+2)
}

func (s *PDFService) addHeaderInvoice(pdf *gofpdf.Fpdf, title string) {
	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(0, 10, title, "", 1, "C", false, 0, "")
}

func (s *PDFService) addSectionTitle(pdf *gofpdf.Fpdf, title string) {
	pdf.SetFont("Helvetica", "B", 11)
	pdf.Cell(0, 6, title)
	pdf.Ln(4)
}

func (s *PDFService) addFooter(pdf *gofpdf.Fpdf) {
	pdf.SetFont("Helvetica", "I", 8)
	pdf.SetY(-15)
	pdf.Cell(0, 5, "Generado por LegalGen - www.legalgen.app")
	pdf.Ln(3)
	pdf.Cell(0, 5, fmt.Sprintf("Página %d", pdf.PageNo()))
}

func (s *PDFService) getCurrencySymbol(currency string) string {
	switch currency {
	case "MXN", "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "COP":
		return "$"
	case "CLP":
		return "$"
	default:
		return "$"
	}
}

func (s *PDFService) numberToWords(amount float64) string {
	return fmt.Sprintf("%.2f", amount)
}