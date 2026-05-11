import { useState, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { userService } from '../services/api'

const plans = [
  {
    id: 'free',
    name: 'Free',
    price: 0,
    description: 'Para probar',
    features: [
      '3 documentos lifetime',
      'Plantillas básicas',
      'Soporte por email'
    ],
    cta: 'Plan Actual',
    popular: false
  },
  {
    id: 'starter',
    name: 'Starter',
    price: 4.99,
    description: 'Para freelancers',
    features: [
      '20 documentos/mes',
      'Todas las plantillas',
      'Soporte por email',
      'Historial de documentos'
    ],
    cta: 'Suscribirse',
    popular: false
  },
  {
    id: 'pro',
    name: 'Pro',
    price: 9.99,
    description: 'Profesionales',
    features: [
      '100 documentos/mes',
      'Todas las plantillas',
      'Soporte prioritario',
      'Historial de documentos',
      'Selector de país'
    ],
    cta: 'Suscribirse',
    popular: true
  },
  {
    id: 'business',
    name: 'Business',
    price: 24.99,
    description: 'Equipos pequeños',
    features: [
      'Documentos ilimitados',
      'Todas las plantillas',
      'Soporte 24/7',
      'Historial de documentos',
      'Selector de país',
      'API access'
    ],
    cta: 'Suscribirse',
    popular: false
  }
]

export default function Pricing() {
  const [currentPlan, setCurrentPlan] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [processing, setProcessing] = useState(false)
  const [searchParams, setSearchParams] = useSearchParams()

  useEffect(() => {
    // Check for payment result in URL
    const success = searchParams.get('success')
    const failure = searchParams.get('failure')
    const pending = searchParams.get('pending')

    if (success === 'true') {
      setError('')
      setTimeout(() => {
        setSearchParams({})
        window.location.reload()
      }, 2000)
    } else if (failure === 'true') {
      setError('El pago no fue completado. Por favor intenta de nuevo.')
      setSearchParams({})
    } else if (pending === 'true') {
      setError('El pago está en proceso. Te notificaremos cuando esté confirmado.')
      setSearchParams({})
    }
  }, [searchParams, setSearchParams])

  useEffect(() => {
    userService.getCurrentPlan()
      .then(res => {
        setCurrentPlan(res.data)
        setLoading(false)
      })
      .catch(() => {
        setLoading(false)
      })
  }, [])

  const handleSubscribe = async (planId) => {
    if (planId === 'free') return
    if (currentPlan?.plan === planId && currentPlan?.subscription_status === 'active') {
      setError('Ya tienes este plan activo')
      return
    }

    setProcessing(true)
    setError('')

    try {
      const res = await userService.createCheckout(planId)
      if (res.data.checkout_url) {
        window.location.href = res.data.checkout_url
      } else {
        setError('Error al crear el checkout')
      }
    } catch (err) {
      setError(err.response?.data?.error || 'Error al procesar el pago')
    } finally {
      setProcessing(false)
    }
  }

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>
    )
  }

  return (
    <div className="px-4 py-8 sm:px-0 max-w-6xl mx-auto">
      <div className="text-center mb-12">
        <h1 className="text-3xl font-bold text-gray-900">Elige tu plan</h1>
        <p className="mt-2 text-gray-600">
          Comienza gratis y actualiza cuando necesites más documentos
        </p>
      </div>

      {currentPlan && (
        <div className="mb-8 bg-primary-50 border border-primary-200 rounded-lg p-4 text-center">
          <p className="text-primary-800">
            Tu plan actual: <strong className="font-semibold">{currentPlan.plan_name || currentPlan.plan}</strong>
            {currentPlan.documents_limit > 0 && (
              <span> ({currentPlan.documents_used}/{currentPlan.documents_limit} documentos usados)</span>
            )}
          </p>
        </div>
      )}

      {error && (
        <div className={`mb-8 px-4 py-3 rounded-md ${error.includes('exitoso') || error.includes('completado') ? 'bg-green-50 border border-green-200 text-green-700' : 'bg-red-50 border border-red-200 text-red-700'}`}>
          {error}
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {plans.map((plan) => {
          const isCurrentPlan = currentPlan?.plan === plan.id
          const isActive = currentPlan?.plan === plan.id && currentPlan?.subscription_status === 'active'

          return (
            <div
              key={plan.id}
              className={`relative bg-white rounded-xl shadow-sm border-2 p-6 ${
                plan.popular ? 'border-primary-500 ring-2 ring-primary-500 ring-opacity-50' : 'border-gray-200'
              }`}
            >
              {plan.popular && (
                <div className="absolute -top-3 left-1/2 transform -translate-x-1/2">
                  <span className="bg-primary-500 text-white text-xs font-semibold px-3 py-1 rounded-full">
                    Más popular
                  </span>
                </div>
              )}

              <div className="text-center mb-4">
                <h3 className="text-xl font-semibold text-gray-900">{plan.name}</h3>
                <p className="text-sm text-gray-500 mt-1">{plan.description}</p>
              </div>

              <div className="text-center mb-6">
                <span className="text-4xl font-bold text-gray-900">
                  ${plan.price}
                </span>
                {plan.price > 0 && (
                  <span className="text-gray-500">/mes</span>
                )}
              </div>

              <ul className="space-y-3 mb-6">
                {plan.features.map((feature, idx) => (
                  <li key={idx} className="flex items-start text-sm text-gray-600">
                    <svg className="h-5 w-5 text-green-500 mr-2 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M5 13l4 4L19 7" />
                    </svg>
                    {feature}
                  </li>
                ))}
              </ul>

              <button
                onClick={() => handleSubscribe(plan.id)}
                disabled={isCurrentPlan || processing || plan.id === 'free'}
                className={`w-full py-2 px-4 rounded-lg font-medium transition-colors ${
                  isCurrentPlan
                    ? 'bg-green-100 text-green-700 cursor-default'
                    : plan.popular
                    ? 'bg-primary-600 text-white hover:bg-primary-700 disabled:bg-gray-400'
                    : 'bg-gray-100 text-gray-700 hover:bg-gray-200 disabled:bg-gray-100'
                } ${processing ? 'opacity-50 cursor-wait' : ''}`}
              >
                {isCurrentPlan && isActive ? 'Plan Actual' : isCurrentPlan ? 'Cambiar Plan' : plan.cta}
              </button>
            </div>
          )
        })}
      </div>

      <div className="mt-12 text-center text-sm text-gray-500">
        <p>Todos los planes incluyen acceso a todas las plantillas legales.</p>
        <p className="mt-2">¿Necesitas ayuda? Escribe a soporte@legalgen.io</p>
      </div>
    </div>
  )
}