import { createContext, useCallback, useContext, useEffect, type ReactNode } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { getTokenExpirationMs, UNAUTHORIZED_EVENT } from '@/lib/api'

const INACTIVITY_TIMEOUT_MS = 60 * 60 * 1000 // 1 hour

export type UserRole = 'student' | 'mentor' | 'admin'
export type AuthenticatedUser = { id: string; role: UserRole; name?: string }
export type AuthAdapter = {
  currentUser: () => Promise<AuthenticatedUser | null>
  login: (credentials: { email: string; password: string }) => Promise<void>
  loginWithGoogle?: (credential: string) => Promise<void>
  logout: () => Promise<void>
}
type AuthStatus = 'unconfigured' | 'loading' | 'authenticated' | 'unauthenticated' | 'error'
type AuthContextValue = {
  status: AuthStatus
  user: AuthenticatedUser | null
  login: (credentials: { email: string; password: string }) => Promise<AuthenticatedUser | null>
  loginWithGoogle: (credential: string) => Promise<AuthenticatedUser | null>
  logout: () => Promise<void>
  refresh: () => Promise<void>
}
const AuthContext = createContext<AuthContextValue | null>(null)
const authQueryKey = ['authenticated-user'] as const

export function AuthProvider({ adapter, children }: { adapter?: AuthAdapter; children: ReactNode }) {
  const queryClient = useQueryClient()
  const session = useQuery({ queryKey: authQueryKey, queryFn: () => adapter!.currentUser(), enabled: !!adapter, retry: false, refetchOnWindowFocus: true })
  const status: AuthStatus = !adapter ? 'unconfigured' : session.isPending ? 'loading' : session.isError ? 'error' : session.data ? 'authenticated' : 'unauthenticated'

  const clearSession = useCallback(async () => {
    await queryClient.cancelQueries()
    queryClient.removeQueries({ predicate: query => query.queryKey[0] !== authQueryKey[0] })
    queryClient.setQueryData(authQueryKey, null)
  }, [queryClient])

  async function login(credentials: { email: string; password: string }) {
    if (!adapter) throw new Error('Authentication is not connected.')
    await queryClient.cancelQueries()
    await adapter.login(credentials)
    const user = await adapter.currentUser()
    queryClient.removeQueries({ predicate: query => query.queryKey[0] !== authQueryKey[0] })
    queryClient.setQueryData(authQueryKey, user)
    return user
  }
  async function loginWithGoogle(credential: string) {
    if (!adapter?.loginWithGoogle) throw new Error('Google Sign-In is not connected.')
    await queryClient.cancelQueries()
    await adapter.loginWithGoogle(credential)
    const user = await adapter.currentUser()
    queryClient.removeQueries({ predicate: query => query.queryKey[0] !== authQueryKey[0] })
    queryClient.setQueryData(authQueryKey, user)
    return user
  }
  const logout = useCallback(async () => {
    if (!adapter) return
    try { await adapter.logout() } finally {
      await clearSession()
    }
  }, [adapter, clearSession])
  async function refresh() {
    if (!adapter) return
    await queryClient.invalidateQueries({ queryKey: authQueryKey })
  }

  useEffect(() => {
    const handleUnauthorized = () => {
      void clearSession()
    }
    window.addEventListener(UNAUTHORIZED_EVENT, handleUnauthorized)
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, handleUnauthorized)
  }, [clearSession])

  useEffect(() => {
    if (status !== 'authenticated') return

    const expMs = getTokenExpirationMs()
    let expiryTimer: number | undefined
    if (expMs !== null) {
      const remainingMs = Math.max(0, expMs - Date.now())
      expiryTimer = window.setTimeout(() => {
        void logout()
      }, remainingMs)
    }

    let idleTimer: number | undefined
    const resetIdleTimer = () => {
      if (idleTimer !== undefined) window.clearTimeout(idleTimer)
      idleTimer = window.setTimeout(() => {
        void logout()
      }, INACTIVITY_TIMEOUT_MS)
    }
    resetIdleTimer()

    const events: (keyof WindowEventMap)[] = ['mousemove', 'mousedown', 'keydown', 'scroll', 'touchstart']
    for (const evt of events) {
      window.addEventListener(evt, resetIdleTimer, { passive: true })
    }

    return () => {
      if (expiryTimer !== undefined) window.clearTimeout(expiryTimer)
      if (idleTimer !== undefined) window.clearTimeout(idleTimer)
      for (const evt of events) {
        window.removeEventListener(evt, resetIdleTimer)
      }
    }
  }, [status, logout])

  return <AuthContext.Provider value={{ status, user: status === 'authenticated' ? session.data ?? null : null, login, loginWithGoogle, logout, refresh }}>{children}</AuthContext.Provider>
}
export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth must be used within AuthProvider.')
  return context
}
