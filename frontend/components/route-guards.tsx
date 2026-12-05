import type { ReactNode } from 'react'
import { Link, Navigate, useLocation, useParams } from 'react-router-dom'
import { useAuth, type UserRole } from './auth-context'
import { LoadingSpinner } from './portal-parts'

export function ProtectedRoute({ children }: { children: ReactNode }) {
  const { status, refresh } = useAuth()
  const location = useLocation()
  if (status === 'unconfigured') return <div className="not-found"><h1>Sign-in is not connected</h1><p>Protected workspaces will be available when the backend authentication contract is configured.</p><Link to="/">Back to the preview</Link></div>
  if (status === 'loading') return <div className="not-found" role="status"><LoadingSpinner label="Checking your session…"/></div>
  if (status === 'error') return <div className="not-found" role="alert"><h1>Session unavailable</h1><p>We couldn’t check your session. Please try again.</p><button type="button" onClick={() => void refresh()}>Try again</button></div>
  if (status === 'unauthenticated') return <Navigate to="/login" replace state={{ from: location.pathname }}/>
  return children
}
export function RoleRoute({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const { role } = useParams()
  if (!role || !['student', 'mentor', 'admin'].includes(role)) return <Navigate to="/not-found" replace/>
  if (!user || user.role !== role as UserRole) return <Navigate to="/unauthorized" replace/>
  return children
}
