import { useState, useEffect } from 'react'
import { useAuth } from '../context/AuthContext'
import { documentService, userService } from '../services/api'
import { Link } from 'react-router-dom'
import fileDownload from 'js-file-download'

const countries = [
  { code: 'CL', name: 'Chile', flag: '🇨🇱' },
  { code: 'CO', name: 'Colombia', flag: '🇨🇴' },
  { code: 'MX', name: 'México', flag: '🇲🇽' },
  { code: 'AR', name: 'Argentina', flag: '🇦🇷' },
  { code: 'PE', name: 'Perú', flag: '🇵🇪' }
]

const documentTypes = [
  {
    type: 'contract',
    name: 'Contrato de Prestación de Servicios',
    description: 'Contrato profesional para freelancers y prestadores de servicios',
    icon: '📄'
  },
  {
    type: 'nda',
    name: 'Acuerdo de Confidencialidad (NDA)',
    description: 'Acuerdo de no divulgación para proteger información sensible',
    icon: '🔒'
  },
  {
    type: 'invoice',
    name: 'Factura / Recibo Profesional',
    description: 'Factura o recibo para servicios profesionales',
    icon: '🧾'
  },
  {
    type: 'terms',
    name: 'Términos y Condiciones',
    description: 'Términos y condiciones para sitio web o aplicación',
    icon: '📋'
  },
  {
    type: 'privacy',
    name: 'Política de Privacidad',
    description: 'Política de privacidad básica para sitio web o app',
    icon: '🔐'
  },
  {
    type: 'termination',
    name: 'Acuerdo de Terminación',
    description: 'Acuerdo para terminar un contrato de servicios',
    icon: '📝'
  },
  {
    type: 'payment_receipt',
    name: 'Recibo de Pago',
    description: 'Recibo de pago para clientes',
    icon: '💰'
  },
  {
    type: 'resignation',
    name: 'Carta de Renuncia',
    description: 'Carta formal de renuncia laboral',
    icon: '👋'
  },
  {
    type: 'power_of_attorney',
    name: 'Poder Simple',
    description: 'Poder general para representación legal',
    icon: '📜'
  },
  {
    type: 'sworn_declaration',
    name: 'Declaración Jurada',
    description: 'Declaración jurada ante notario',
    icon: '⚖️'
  },
  {
    type: 'service_invoice',
    name: 'Boleta de Honorarios',
    description: 'Boleta de honorarios para profesionales independientes',
    icon: '💵'
  },
  {
    type: 'rental_agreement',
    name: 'Contrato de Arriendo',
    description: 'Contrato de arriendo de propiedad',
    icon: '🏠'
  },
  {
    type: 'constitution_act',
    name: 'Acta de Constitución',
    description: 'Acta de constitución de empresa o sociedad',
    icon: '🏢'
  }
]

export default function Dashboard() {
  const { usage, refreshUsage } = useAuth()
  const [selectedDoc, setSelectedDoc] = useState(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [formData, setFormData] = useState({})
  const [country, setCountry] = useState('CL')

  useEffect(() => {
    userService.getCountry().then(res => setCountry(res.data.country || 'CL')).catch(() => {})
  }, [])

  const handleCountryChange = async (newCountry) => {
    try {
      await userService.updateCountry(newCountry)
      setCountry(newCountry)
    } catch (err) {
      console.error('Error updating country:', err)
    }
  }

  const handleGenerate = async (docType, data) => {
    setLoading(true)
    setError('')

    try {
      let response
      const filename = `${docType}_${Date.now()}.pdf`

      switch (docType) {
        case 'contract':
          response = await documentService.generateContract(data)
          break
        case 'nda':
          response = await documentService.generateNDA({
            ...data,
            duration_years: parseInt(data.duration_years, 10)
          })
          break
        case 'invoice':
          response = await documentService.generateInvoice(data)
          break
        case 'terms':
          response = await documentService.generateTerms(data)
          break
        case 'privacy':
          response = await documentService.generatePrivacy(data)
          break
        case 'termination':
          response = await documentService.generateTermination(data)
          break
        case 'payment_receipt':
          response = await documentService.generatePaymentReceipt(data)
          break
        case 'resignation':
          response = await documentService.generateResignation(data)
          break
        case 'power_of_attorney':
          response = await documentService.generatePowerOfAttorney(data)
          break
        case 'sworn_declaration':
          response = await documentService.generateSwornDeclaration(data)
          break
        case 'service_invoice':
          response = await documentService.generateServiceInvoice(data)
          break
        case 'rental_agreement':
          response = await documentService.generateRentalAgreement(data)
          break
        case 'constitution_act':
          response = await documentService.generateConstitutionAct(data)
          break
        default:
          throw new Error('Tipo de documento no válido')
      }

      fileDownload(response.data, filename)
      refreshUsage()
      setSelectedDoc(null)
      setFormData({})
    } catch (err) {
      setError(err.response?.data?.error || 'Error al generar el documento')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="mb-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Generar Documentos Legales</h1>
          <p className="mt-1 text-sm text-gray-600">
            Selecciona el tipo de documento que deseas crear
          </p>
        </div>
        <div className="flex items-center gap-3">
          <select
            value={country}
            onChange={(e) => handleCountryChange(e.target.value)}
            className="px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
          >
            {countries.map((c) => (
              <option key={c.code} value={c.code}>{c.flag} {c.name}</option>
            ))}
          </select>
          <Link
            to="/documents"
            className="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
          >
            Mis Documentos
          </Link>
        </div>
      </div>

      {error && (
        <div className="mb-4 bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-md text-sm">
          {error}
        </div>
      )}

      {!selectedDoc ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {documentTypes.map((doc) => (
            <div
              key={doc.type}
              className="bg-white rounded-lg shadow-sm border border-gray-200 p-6 hover:shadow-md transition-shadow cursor-pointer"
              onClick={() => setSelectedDoc(doc)}
            >
              <div className="text-4xl mb-3">{doc.icon}</div>
              <h3 className="text-lg font-semibold text-gray-900 mb-2">{doc.name}</h3>
              <p className="text-sm text-gray-600">{doc.description}</p>
            </div>
          ))}
        </div>
      ) : (
        <DocumentForm
          document={selectedDoc}
          onSubmit={handleGenerate}
          onCancel={() => setSelectedDoc(null)}
          loading={loading}
        />
      )}
    </div>
  )
}

function DocumentForm({ document, onSubmit, onCancel, loading }) {
  const [formData, setFormData] = useState({})

  const handleChange = (e) => {
    const { name, value, type, checked } = e.target
    setFormData(prev => ({
      ...prev,
      [name]: type === 'checkbox' ? checked : value
    }))
  }

  const handleSubmit = (e) => {
    e.preventDefault()
    onSubmit(document.type, formData)
  }

  const fields = getFieldsForDocument(document.type)

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <div className="flex items-center justify-between mb-6">
        <div className="flex items-center gap-3">
          <span className="text-3xl">{document.icon}</span>
          <div>
            <h2 className="text-xl font-semibold text-gray-900">{document.name}</h2>
            <p className="text-sm text-gray-600">{document.description}</p>
          </div>
        </div>
        <button
          onClick={onCancel}
          className="text-gray-400 hover:text-gray-600"
        >
          ✕
        </button>
      </div>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {fields.map((field) => (
            <div key={field.name} className={field.fullWidth ? 'md:col-span-2' : ''}>
              {field.type === 'checkbox' ? (
                <div className="flex items-center gap-2 mt-2">
                  <input
                    type="checkbox"
                    name={field.name}
                    checked={formData[field.name] || false}
                    onChange={handleChange}
                    className="h-4 w-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500"
                  />
                  <label className="text-sm text-gray-700">
                    {field.label}
                  </label>
                </div>
              ) : (
                <>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {field.label}
                    {field.required && <span className="text-red-500 ml-1">*</span>}
                  </label>
                  {field.type === 'textarea' ? (
                    <textarea
                      name={field.name}
                      required={field.required}
                      value={formData[field.name] || ''}
                      onChange={handleChange}
                      rows={3}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
                    />
                  ) : (
                    <input
                      type={field.type}
                      name={field.name}
                      required={field.required}
                      value={formData[field.name] || ''}
                      onChange={handleChange}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
                      placeholder={field.placeholder}
                    />
                  )}
                </>
              )}
            </div>
          ))}
        </div>

        <div className="flex justify-end gap-3 pt-4 border-t border-gray-200">
          <button
            type="button"
            onClick={onCancel}
            className="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
          >
            Cancelar
          </button>
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-700 disabled:opacity-50"
          >
            {loading ? 'Generando...' : 'Generar PDF'}
          </button>
        </div>
      </form>
    </div>
  )
}

function getFieldsForDocument(type) {
  const commonFields = {
    contract: [
      { name: 'provider_name', label: 'Nombre del Prestador', type: 'text', required: true },
      { name: 'provider_doc', label: 'RFC/NIF/DNI del Prestador', type: 'text', required: true },
      { name: 'provider_address', label: 'Dirección del Prestador', type: 'text', required: true },
      { name: 'provider_email', label: 'Email del Prestador', type: 'email', required: true },
      { name: 'client_name', label: 'Nombre del Cliente', type: 'text', required: true },
      { name: 'client_doc', label: 'RFC/NIF/DNI del Cliente', type: 'text', required: true },
      { name: 'client_address', label: 'Dirección del Cliente', type: 'text', required: true },
      { name: 'client_email', label: 'Email del Cliente', type: 'email', required: true },
      { name: 'service_description', label: 'Descripción del Servicio', type: 'textarea', required: true },
      { name: 'amount', label: 'Monto', type: 'number', required: true },
      { name: 'currency', label: 'Moneda (MXN/EUR/COP)', type: 'text', required: true },
      { name: 'start_date', label: 'Fecha de Inicio', type: 'date', required: true },
      { name: 'end_date', label: 'Fecha de Fin', type: 'date', required: true },
      { name: 'payment_terms', label: 'Términos de Pago', type: 'text', required: true },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
    ],
    nda: [
      { name: 'disclosing_name', label: 'Parte Divulgadora - Nombre', type: 'text', required: true },
      { name: 'disclosing_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'disclosing_address', label: 'Dirección', type: 'text', required: true },
      { name: 'receiving_name', label: 'Parte Receptora - Nombre', type: 'text', required: true },
      { name: 'receiving_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'receiving_address', label: 'Dirección', type: 'text', required: true },
      { name: 'purpose', label: 'Propósito', type: 'textarea', required: true },
      { name: 'duration_years', label: 'Duración (años)', type: 'number', required: true },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
      { name: 'effective_date', label: 'Fecha Efectiva', type: 'date', required: true },
    ],
    invoice: [
      { name: 'provider_name', label: 'Nombre del Emisor', type: 'text', required: true },
      { name: 'provider_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'provider_address', label: 'Dirección', type: 'text', required: true },
      { name: 'provider_email', label: 'Email', type: 'email', required: true },
      { name: 'client_name', label: 'Nombre del Cliente', type: 'text', required: true },
      { name: 'client_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'client_address', label: 'Dirección', type: 'text', required: true },
      { name: 'invoice_number', label: 'Número de Factura', type: 'text', required: true },
      { name: 'invoice_date', label: 'Fecha de Emisión', type: 'date', required: true },
      { name: 'service_description', label: 'Descripción del Servicio', type: 'textarea', required: true },
      { name: 'amount', label: 'Monto', type: 'number', required: true },
      { name: 'currency', label: 'Moneda', type: 'text', required: true },
      { name: 'tax_rate', label: 'Tasa de Impuesto (%)', type: 'number', required: false },
    ],
    terms: [
      { name: 'company_name', label: 'Nombre de la Empresa', type: 'text', required: true },
      { name: 'company_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'company_address', label: 'Dirección', type: 'text', required: true },
      { name: 'company_email', label: 'Email de Contacto', type: 'email', required: true },
      { name: 'website_url', label: 'URL del Sitio', type: 'text', required: true },
      { name: 'effective_date', label: 'Fecha Efectiva', type: 'date', required: true },
    ],
    privacy: [
      { name: 'company_name', label: 'Nombre de la Empresa', type: 'text', required: true },
      { name: 'company_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'company_address', label: 'Dirección', type: 'text', required: true },
      { name: 'company_email', label: 'Email de Contacto', type: 'email', required: true },
      { name: 'website_url', label: 'URL del Sitio', type: 'text', required: true },
      { name: 'effective_date', label: 'Fecha Efectiva', type: 'date', required: true },
    ],
    termination: [
      { name: 'provider_name', label: 'Nombre del Prestador', type: 'text', required: true },
      { name: 'provider_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'client_name', label: 'Nombre del Cliente', type: 'text', required: true },
      { name: 'client_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'original_contract_date', label: 'Fecha del Contrato Original', type: 'date', required: true },
      { name: 'termination_date', label: 'Fecha de Terminación', type: 'date', required: true },
      { name: 'termination_reason', label: 'Motivo de Terminación', type: 'textarea', required: true },
      { name: 'settlement_amount', label: 'Monto de Liquidación', type: 'number', required: false },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
    ],
    payment_receipt: [
      { name: 'provider_name', label: 'Nombre del Emisor', type: 'text', required: true },
      { name: 'provider_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'provider_address', label: 'Dirección', type: 'text', required: true },
      { name: 'provider_email', label: 'Email', type: 'email', required: true },
      { name: 'client_name', label: 'Nombre del Cliente', type: 'text', required: true },
      { name: 'client_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'client_address', label: 'Dirección', type: 'text', required: true },
      { name: 'receipt_number', label: 'Número de Recibo', type: 'text', required: true },
      { name: 'receipt_date', label: 'Fecha de Emisión', type: 'date', required: true },
      { name: 'service_description', label: 'Descripción del Servicio', type: 'textarea', required: true },
      { name: 'amount', label: 'Monto', type: 'number', required: true },
      { name: 'currency', label: 'Moneda', type: 'text', required: true },
      { name: 'payment_method', label: 'Método de Pago', type: 'text', required: true },
    ],
    resignation: [
      { name: 'employee_name', label: 'Nombre del Empleado', type: 'text', required: true },
      { name: 'employee_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'employee_role', label: 'Cargo o Puesto', type: 'text', required: true },
      { name: 'company_name', label: 'Nombre de la Empresa', type: 'text', required: true },
      { name: 'company_address', label: 'Dirección de la Empresa', type: 'text', required: true },
      { name: 'resignation_date', label: 'Fecha de Renuncia', type: 'date', required: true },
      { name: 'last_working_day', label: 'Último Día Laborado', type: 'date', required: true },
      { name: 'reason', label: 'Motivo de Renuncia', type: 'textarea', required: true },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
    ],
    power_of_attorney: [
      { name: 'grantor_name', label: 'Nombre del Otorgante', type: 'text', required: true },
      { name: 'grantor_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'grantor_address', label: 'Dirección del Otorgante', type: 'text', required: true },
      { name: 'grantor_email', label: 'Email del Otorgante', type: 'email', required: true },
      { name: 'agent_name', label: 'Nombre del Apoderado', type: 'text', required: true },
      { name: 'agent_doc', label: 'RFC/NIF/DNI del Apoderado', type: 'text', required: true },
      { name: 'agent_address', label: 'Dirección del Apoderado', type: 'text', required: true },
      { name: 'agent_email', label: 'Email del Apoderado', type: 'email', required: true },
      { name: 'purpose', label: 'Finalidad del Poder', type: 'textarea', required: true },
      { name: 'powers_granted', label: 'Facultades Otorgadas', type: 'textarea', required: true },
      { name: 'start_date', label: 'Fecha de Inicio', type: 'date', required: true },
      { name: 'end_date', label: 'Fecha de Vencimiento', type: 'date', required: true },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
      { name: 'notary_required', label: 'Requiere Firma Notarial', type: 'checkbox', required: false },
    ],
    sworn_declaration: [
      { name: 'declarant_name', label: 'Nombre del Declarante', type: 'text', required: true },
      { name: 'declarant_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'declarant_address', label: 'Dirección', type: 'text', required: true },
      { name: 'declarant_email', label: 'Email', type: 'email', required: true },
      { name: 'declaration_type', label: 'Tipo de Declaración', type: 'text', required: true },
      { name: 'declaration_text', label: 'Texto de la Declaración', type: 'textarea', required: true },
      { name: 'purpose', label: 'Finalidad', type: 'textarea', required: true },
      { name: 'before_notary', label: 'Ante Notario', type: 'checkbox', required: false },
      { name: 'notary_name', label: 'Nombre del Notario', type: 'text', required: false },
      { name: 'notary_location', label: 'Ubicación del Notario', type: 'text', required: false },
      { name: 'declaration_date', label: 'Fecha de Declaración', type: 'date', required: true },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
    ],
    service_invoice: [
      { name: 'provider_name', label: 'Nombre del Emisor', type: 'text', required: true },
      { name: 'provider_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'provider_address', label: 'Dirección', type: 'text', required: true },
      { name: 'provider_email', label: 'Email', type: 'email', required: true },
      { name: 'provider_phone', label: 'Teléfono', type: 'text', required: false },
      { name: 'client_name', label: 'Nombre del Cliente', type: 'text', required: true },
      { name: 'client_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'client_address', label: 'Dirección', type: 'text', required: true },
      { name: 'invoice_number', label: 'Número de Boleta', type: 'text', required: true },
      { name: 'invoice_date', label: 'Fecha de Emisión', type: 'date', required: true },
      { name: 'service_description', label: 'Descripción del Servicio', type: 'textarea', required: true },
      { name: 'amount', label: 'Monto Bruto', type: 'number', required: true },
      { name: 'currency', label: 'Moneda', type: 'text', required: true },
      { name: 'tax_rate', label: 'Tasa de Impuesto (%)', type: 'number', required: false },
      { name: 'retencion_rate', label: 'Retención (%)', type: 'number', required: false },
      { name: 'net_amount', label: 'Monto Neto', type: 'number', required: false },
    ],
    rental_agreement: [
      { name: 'owner_name', label: 'Nombre del Propietario', type: 'text', required: true },
      { name: 'owner_doc', label: 'RFC/NIF/DNI', type: 'text', required: true },
      { name: 'owner_address', label: 'Dirección del Propietario', type: 'text', required: true },
      { name: 'owner_email', label: 'Email del Propietario', type: 'email', required: true },
      { name: 'owner_phone', label: 'Teléfono del Propietario', type: 'text', required: false },
      { name: 'tenant_name', label: 'Nombre del Inquilino', type: 'text', required: true },
      { name: 'tenant_doc', label: 'RFC/NIF/DNI del Inquilino', type: 'text', required: true },
      { name: 'tenant_address', label: 'Dirección del Inquilino', type: 'text', required: true },
      { name: 'tenant_email', label: 'Email del Inquilino', type: 'email', required: true },
      { name: 'tenant_phone', label: 'Teléfono del Inquilino', type: 'text', required: false },
      { name: 'property_address', label: 'Dirección de la Propiedad', type: 'text', required: true },
      { name: 'property_type', label: 'Tipo de Propiedad', type: 'text', required: true },
      { name: 'monthly_rent', label: 'Renta Mensual', type: 'number', required: true },
      { name: 'currency', label: 'Moneda', type: 'text', required: true },
      { name: 'payment_day', label: 'Día de Pago', type: 'number', required: true },
      { name: 'start_date', label: 'Fecha de Inicio', type: 'date', required: true },
      { name: 'duration_months', label: 'Duración (meses)', type: 'number', required: true },
      { name: 'deposit_amount', label: 'Monto de Depósito', type: 'number', required: false },
      { name: 'maintenance_included', label: 'Mantenimiento Incluido', type: 'checkbox', required: false },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
    ],
    constitution_act: [
      { name: 'company_name', label: 'Nombre de la Empresa', type: 'text', required: true },
      { name: 'company_rut', label: 'RUT/NIT', type: 'text', required: true },
      { name: 'company_address', label: 'Dirección Fiscal', type: 'text', required: true },
      { name: 'company_email', label: 'Email', type: 'email', required: true },
      { name: 'company_phone', label: 'Teléfono', type: 'text', required: false },
      { name: 'company_type', label: 'Tipo de Sociedad', type: 'text', required: true },
      { name: 'company_purpose', label: 'Objeto Social', type: 'textarea', required: true },
      { name: 'capital', label: 'Capital Social', type: 'number', required: true },
      { name: 'currency', label: 'Moneda', type: 'text', required: true },
      { name: 'legal_representative', label: 'Representante Legal', type: 'text', required: true },
      { name: 'legal_rep_doc', label: 'Documento del Representante', type: 'text', required: true },
      { name: 'registered_address', label: 'Domicilio Legal', type: 'text', required: true },
      { name: 'registration_date', label: 'Fecha de Constitución', type: 'date', required: true },
      { name: 'notary_name', label: 'Nombre del Notario', type: 'text', required: true },
      { name: 'notary_location', label: 'Ubicación del Notario', type: 'text', required: true },
      { name: 'location', label: 'Ciudad y País', type: 'text', required: true },
    ]
  }

  return commonFields[type] || []
}