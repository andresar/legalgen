import { createContext, useContext, useState, useEffect } from 'react'
import { authService } from '../services/api'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)
  const [usage, setUsage] = useState(null)

  useEffect(() => {
    const token = localStorage.getItem('token')
    const storedUser = localStorage.getItem('user')
    if (token && storedUser) {
      setUser(JSON.parse(storedUser))
      fetchUsage()
    }
    setLoading(false)
  }, [])

  const fetchUsage = async () => {
    try {
      const response = await authService.getUsage()
      setUsage(response.data)
    } catch (error) {
      console.error('Error fetching usage:', error)
    }
  }

  const login = async (email, password) => {
    const response = await authService.login({ email, password })
    const { token, user } = response.data
    localStorage.setItem('token', token)
    localStorage.setItem('user', JSON.stringify(user))
    setUser(user)
    await fetchUsage()
    return user
  }

  const register = async (email, password) => {
    const response = await authService.register({ email, password })
    return response.data
  }

  const logout = () => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    setUser(null)
    setUsage(null)
  }

  const redeemToken = async (token) => {
    await authService.redeemToken(token)
    await fetchUsage()
  }

  const refreshUsage = () => {
    fetchUsage()
  }

  return (
    <AuthContext.Provider value={{
      user,
      loading,
      usage,
      login,
      register,
      logout,
      redeemToken,
      refreshUsage
    }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}