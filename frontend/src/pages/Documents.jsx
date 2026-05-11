import { useState, useEffect } from 'react'
import { userService } from '../services/api'

const docTypeLabels = {
  contract: 'Contrato de Prestación de Servicios',
  nda: 'Acuerdo de Confidencialidad (NDA)',
  invoice: 'Factura / Recibo Profesional',
  terms: 'Términos y Condiciones',
  privacy: 'Política de Privacidad',
  termination: 'Acuerdo de Terminación',
  payment_receipt: 'Recibo de Pago',
  resignation: 'Carta de Renuncia',
  power_of_attorney: 'Poder Simple',
  sworn_declaration: 'Declaración Jurada',
  service_invoice: 'Boleta de Honorarios',
  rental_agreement: 'Contrato de Arriendo',
  constitution_act: 'Acta de Constitución'
}

const countryLabels = {
  CL: '🇨🇱 Chile',
  CO: '🇨🇴 Colombia',
  MX: '🇲🇽 México',
  AR: '🇦🇷 Argentina',
  PE: '🇵🇪 Perú'
}

export default function Documents() {
  const [documents, setDocuments] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    userService.getDocumentHistory()
      .then(res => setDocuments(res.data))
      .catch(err => setError('Error al cargar el historial'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) {
    return <div className="p-8 text-center text-gray-500">Cargando...</div>
  }

  return (
    <div className="px-4 py-6 sm:px-0">
      <div className="mb-8">
        <h1 className="text-2xl font-bold text-gray-900">Mis Documentos</h1>
        <p className="mt-1 text-sm text-gray-600">
          Historial de documentos generados
        </p>
      </div>

      {error && (
        <div className="mb-4 bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-md text-sm">
          {error}
        </div>
      )}

      {documents.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-gray-500">No has generado ningún documento todavía.</p>
        </div>
      ) : (
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Fecha
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Tipo de Documento
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  País
                </th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {documents.map((doc) => (
                <tr key={doc.id} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {new Date(doc.created_at).toLocaleDateString('es-CL', {
                      year: 'numeric',
                      month: 'short',
                      day: 'numeric',
                      hour: '2-digit',
                      minute: '2-digit'
                    })}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                    {doc.title}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {countryLabels[doc.country] || doc.country}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}