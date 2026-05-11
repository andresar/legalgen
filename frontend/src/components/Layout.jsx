import { Outlet, Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function Layout() {
  const { user, logout, usage } = useAuth()

  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16">
            <div className="flex items-center">
              <Link to="/dashboard" className="text-xl font-bold text-primary-600">
                LegalGen
              </Link>
              <div className="ml-10 flex space-x-4">
                <Link
                  to="/dashboard"
                  className="text-gray-900 px-3 py-2 rounded-md text-sm font-medium hover:text-primary-600"
                >
                  Documentos
                </Link>
                <Link
                  to="/pricing"
                  className="text-gray-900 px-3 py-2 rounded-md text-sm font-medium hover:text-primary-600"
                >
                  Planes
                </Link>
              </div>
            </div>
            <div className="flex items-center gap-4">
              {usage && (
                <div className="text-sm text-gray-600">
                  Plan: <span className="font-medium capitalize">{usage.plan_name || usage.plan}</span>
                  {usage.plan !== 'business' && usage.plan !== 'pro' && usage.plan !== 'starter' && (
                    <span className="ml-2 text-gray-500">
                      ({usage.documents_left} docs restantes)
                    </span>
                  )}
                </div>
              )}
              <div className="text-sm text-gray-600">{user?.email}</div>
              <button
                onClick={logout}
                className="text-gray-600 hover:text-gray-900 text-sm font-medium"
              >
                Cerrar sesión
              </button>
            </div>
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
        <Outlet />
      </main>
    </div>
  )
}