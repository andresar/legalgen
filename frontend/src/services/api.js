import axios from 'axios'

const API_URL = import.meta.env.VITE_API_URL || '/api'

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json'
  }
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export const authService = {
  register: (data) => api.post('/auth/register', data),
  login: (data) => api.post('/auth/login', data),
  getUsage: () => api.get('/user/usage'),
  redeemToken: (token) => api.post('/user/redeem-token', { token })
}

export const userService = {
  getCountry: () => api.get('/user/country'),
  updateCountry: (country) => api.put('/user/country', { country }),
  getDocumentHistory: () => api.get('/documents/history'),
  getCurrentPlan: () => api.get('/user/plan'),
  getPlans: () => api.get('/payments/plans'),
  createCheckout: (plan) => api.post('/payments/checkout', { plan }),
  cancelSubscription: () => api.post('/payments/cancel')
}

export const documentService = {
  getAvailable: () => api.get('/documents'),
  generateContract: (data) => api.post('/generate/contract', data, { responseType: 'blob' }),
  generateNDA: (data) => api.post('/generate/nda', data, { responseType: 'blob' }),
  generateInvoice: (data) => api.post('/generate/invoice', data, { responseType: 'blob' }),
  generateTerms: (data) => api.post('/generate/terms', data, { responseType: 'blob' }),
  generatePrivacy: (data) => api.post('/generate/privacy', data, { responseType: 'blob' }),
  generateTermination: (data) => api.post('/generate/termination', data, { responseType: 'blob' }),
  generatePaymentReceipt: (data) => api.post('/generate/payment-receipt', data, { responseType: 'blob' }),
  generateResignation: (data) => api.post('/generate/resignation', data, { responseType: 'blob' }),
  generatePowerOfAttorney: (data) => api.post('/generate/power-of-attorney', data, { responseType: 'blob' }),
  generateSwornDeclaration: (data) => api.post('/generate/sworn-declaration', data, { responseType: 'blob' }),
  generateServiceInvoice: (data) => api.post('/generate/service-invoice', data, { responseType: 'blob' }),
  generateRentalAgreement: (data) => api.post('/generate/rental-agreement', data, { responseType: 'blob' }),
  generateConstitutionAct: (data) => api.post('/generate/constitution-act', data, { responseType: 'blob' })
}

export default api