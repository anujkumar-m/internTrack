import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowRight, Eye, EyeOff, GraduationCap, Layers3, Loader2, Sparkles } from 'lucide-react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { Button, Input } from './design-system'
import { useAuth } from './auth-context'
import { fetchAuthConfig } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'

declare global {
  interface Window {
    google?: {
      accounts?: {
        id?: {
          initialize: (options: {
            client_id: string
            callback: (response: { credential?: string }) => void
          }) => void
          renderButton: (
            parent: HTMLElement,
            options: {
              theme?: 'outline' | 'filled_blue' | 'filled_black'
              size?: 'large' | 'medium' | 'small'
              width?: number
              text?: 'signin_with' | 'signup_with' | 'continue_with' | 'signin'
              shape?: 'rectangular' | 'pill' | 'circle' | 'square'
            },
          ) => void
        }
      }
    }
  }
}

export function LoginPage() {
  const [showPassword, setShowPassword] = useState(false)
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [pending, setPending] = useState(false)
  const [googlePending, setGooglePending] = useState(false)
  const [error, setError] = useState('')
  const { status, user, login, loginWithGoogle } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const googleButtonRef = useRef<HTMLDivElement | null>(null)

  const { data: authConfig } = useQuery({
    queryKey: ['auth-config'],
    queryFn: fetchAuthConfig,
    retry: false,
    staleTime: 5 * 60 * 1000,
  })

  const googleClientId = authConfig?.google_client_id || ''

  const handleGoogleCredentialRef = useRef<(credential?: string) => Promise<void>>(async () => {})
  useEffect(() => {
    handleGoogleCredentialRef.current = async (credential?: string) => {
      if (!credential || status === 'unconfigured' || pending || googlePending) return
      setError('')
      setGooglePending(true)
      try {
        const signedInUser = await loginWithGoogle(credential)
        if (!signedInUser) {
          setError('Google Sign-In succeeded, but your session could not be restored.')
          return
        }
        const from = typeof location.state?.from === 'string' ? location.state.from : ''
        const target = from.startsWith(`/app/${signedInUser.role}/`) ? from : `/app/${signedInUser.role}/dashboard`
        navigate(target, { replace: true })
      } catch (caught) {
        setError(getApiError(caught, 'Unable to sign in with Google. Please try again.'))
      } finally {
        setGooglePending(false)
      }
    }
  })

  useEffect(() => {
    if (!googleClientId || !googleButtonRef.current) return

    let cancelled = false
    const renderGoogleButton = () => {
      if (cancelled || !googleButtonRef.current || !window.google?.accounts?.id) return
      googleButtonRef.current.innerHTML = ''
      window.google.accounts.id.initialize({
        client_id: googleClientId,
        callback: response => {
          void handleGoogleCredentialRef.current(response.credential)
        },
      })
      const btnWidth = Math.min(390, Math.max(240, googleButtonRef.current.clientWidth || 340))
      window.google.accounts.id.renderButton(googleButtonRef.current, {
        theme: 'outline',
        size: 'large',
        width: btnWidth,
        text: 'continue_with',
        shape: 'rectangular',
      })
    }

    if (window.google?.accounts?.id) {
      renderGoogleButton()
      return () => {
        cancelled = true
      }
    }

    const existingScript = document.querySelector<HTMLScriptElement>('script[src="https://accounts.google.com/gsi/client"]')
    if (existingScript) {
      existingScript.addEventListener('load', renderGoogleButton)
      return () => {
        cancelled = true
        existingScript.removeEventListener('load', renderGoogleButton)
      }
    }

    const script = document.createElement('script')
    script.src = 'https://accounts.google.com/gsi/client'
    script.async = true
    script.defer = true
    script.onload = renderGoogleButton
    document.head.appendChild(script)

    return () => {
      cancelled = true
      script.onload = null
    }
  }, [googleClientId])

  if (status === 'authenticated' && user) {
    return <Navigate to={`/app/${user.role}/dashboard`} replace />
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (status === 'unconfigured' || pending || googlePending) return
    setError('')
    setPending(true)
    try {
      const signedInUser = await login({ email: email.trim(), password })
      if (!signedInUser) { setError('Sign-in succeeded, but your session could not be restored.'); return }
      const from = typeof location.state?.from === 'string' ? location.state.from : ''
      const target = from.startsWith(`/app/${signedInUser.role}/`) ? from : `/app/${signedInUser.role}/dashboard`
      navigate(target, { replace: true })
    } catch (caught) { setError(getApiError(caught, 'Unable to sign in. Please try again.')) } finally { setPending(false) }
  }

  return <main className="auth-layout"><section className="auth-intro"><Link className="brand auth-brand" to="/"><span className="brand-mark"><GraduationCap size={20}/></span><span>intern<span className="brand-accent">track</span><small>INTERNSHIP MANAGEMENT</small></span></Link><div className="auth-intro-content"><span className="auth-eyebrow"><Sparkles size={15}/> A LITTLE MORE ORGANIZED</span><h1>Better journeys start here.</h1><p>One thoughtful space to keep internships, progress, and people connected.</p><div className="auth-graphic"><Layers3 size={36}/><div><strong>Every step, in one place.</strong><span>From the first application to the final milestone.</span></div></div></div><p className="auth-bottom">Built for meaningful progress.</p></section><section className="auth-form-side"><div className="auth-form"><span className="section-kicker">WELCOME TO INTERNTRACK</span><h2>Welcome back.</h2><p>Sign in to continue your internship journey.</p>{status === 'unconfigured' && <div className="auth-notice"><strong>Login is not connected yet.</strong><span>Authentication will be enabled when the backend contract is available.</span></div>}<form onSubmit={submit}><label>Email address<Input type="email" placeholder="you@example.com" autoComplete="email" required value={email} onChange={event => setEmail(event.target.value)}/></label><label>Password<div className="password-field"><Input type={showPassword ? 'text' : 'password'} placeholder="Enter your password" autoComplete="current-password" required value={password} onChange={event => setPassword(event.target.value)}/><button type="button" onClick={() => setShowPassword(!showPassword)} aria-label={showPassword ? 'Hide password' : 'Show password'}>{showPassword ? <EyeOff size={18}/> : <Eye size={18}/>}</button></div></label>{error && <p className="validation-error" role="alert">{error}</p>}<Button disabled={status === 'unconfigured' || pending || googlePending} className="auth-submit" type="submit">{pending ? <><Loader2 size={16} className="spin-icon"/> Signing in…</> : <>Sign in <ArrowRight data-icon="inline-end"/></>}</Button></form><div className="auth-divider"><span>or</span></div><div className="google-signin-wrap">{googlePending ? <Button type="button" variant="outline" className="google-fallback-btn" disabled><Loader2 size={16} className="spin-icon"/> Signing in with Google…</Button> : googleClientId ? <div ref={googleButtonRef} className="google-btn-host"/> : <Button type="button" variant="outline" className="google-fallback-btn" onClick={() => setError('Google Sign-In requires GOOGLE_CLIENT_ID in backend/.env.')}><svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true"><path fill="#4285F4" d="M23.745 12.27c0-.7-.06-1.4-.19-2.07H12v4.51h6.6c-.29 1.52-1.14 2.82-2.4 3.68v3.05h3.88c2.27-2.09 3.665-5.17 3.665-9.17Z"/><path fill="#34A853" d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.88-3.05c-1.08.72-2.45 1.16-4.05 1.16-3.12 0-5.77-2.11-6.72-4.96H1.29v3.14C3.26 21.3 7.31 24 12 24Z"/><path fill="#FBBC05" d="M5.28 14.24c-.24-.72-.38-1.49-.38-2.24s.14-1.52.38-2.24V6.62H1.29C.47 8.24 0 10.06 0 12s.47 3.76 1.29 5.38l3.99-3.14Z"/><path fill="#EA4335" d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.42-3.42C17.95 1.19 15.24 0 12 0 7.31 0 3.26 2.7 1.29 6.62l3.99 3.14c.95-2.85 3.6-4.96 6.72-4.96Z"/></svg> Continue with Google</Button>}</div><p className="auth-help">Need access? Contact your institution administrator.</p></div><p className="auth-footer">© InternTrack · Made for meaningful progress</p></section></main>
}
