import { useState, type FormEvent } from 'react'
import { ArrowRight, Eye, EyeOff, GraduationCap, Layers3, Sparkles } from 'lucide-react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { Button, Input } from './design-system'
import { useAuth } from './auth-context'
import { getApiError } from '@/lib/api-errors'

export function LoginPage() {
  const [showPassword, setShowPassword] = useState(false)
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const { status, user, login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()

  if (status === 'authenticated' && user) {
    return <Navigate to={`/app/${user.role}/dashboard`} replace />
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (status === 'unconfigured' || pending) return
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
  return <main className="auth-layout"><section className="auth-intro"><Link className="brand auth-brand" to="/"><span className="brand-mark"><GraduationCap size={20}/></span><span>intern<span className="brand-accent">track</span><small>INTERNSHIP MANAGEMENT</small></span></Link><div className="auth-intro-content"><span className="auth-eyebrow"><Sparkles size={15}/> A LITTLE MORE ORGANIZED</span><h1>Better journeys start here.</h1><p>One thoughtful space to keep internships, progress, and people connected.</p><div className="auth-graphic"><Layers3 size={36}/><div><strong>Every step, in one place.</strong><span>From the first application to the final milestone.</span></div></div></div><p className="auth-bottom">Built for meaningful progress.</p></section><section className="auth-form-side"><div className="auth-form"><span className="section-kicker">WELCOME TO INTERNTRACK</span><h2>Welcome back.</h2><p>Sign in to continue your internship journey.</p>{status === 'unconfigured' && <div className="auth-notice"><strong>Login is not connected yet.</strong><span>Authentication will be enabled when the backend contract is available.</span></div>}<form onSubmit={submit}><label>Email address<Input type="email" placeholder="you@example.com" autoComplete="email" required value={email} onChange={event => setEmail(event.target.value)}/></label><label>Password<div className="password-field"><Input type={showPassword ? 'text' : 'password'} placeholder="Enter your password" autoComplete="current-password" required value={password} onChange={event => setPassword(event.target.value)}/><button type="button" onClick={() => setShowPassword(!showPassword)} aria-label={showPassword ? 'Hide password' : 'Show password'}>{showPassword ? <EyeOff size={18}/> : <Eye size={18}/>}</button></div></label>{error && <p className="validation-error" role="alert">{error}</p>}<Button disabled={status === 'unconfigured' || pending} className="auth-submit" type="submit">{pending ? 'Signing in…' : 'Sign in'} <ArrowRight data-icon="inline-end"/></Button></form><p className="auth-help">Need access? Contact your institution administrator.</p></div><p className="auth-footer">© InternTrack · Made for meaningful progress</p></section></main>
}
