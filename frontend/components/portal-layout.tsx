import { useState, type ReactNode } from 'react'
import { Link, NavLink, useLocation, useNavigate } from 'react-router-dom'
import { BarChart3, BookOpen, BriefcaseBusiness, Building2, ChevronDown, ChevronLeft, ClipboardCheck, FileChartColumn, FileText, GraduationCap, LayoutDashboard, LogIn, LogOut, Menu, PanelLeftClose, ShieldCheck, UserCheck, Users, X } from 'lucide-react'
import { useAuth } from './auth-context'
import './portal.css'

export type PreviewRole = 'student' | 'mentor' | 'admin'
const navigation = {
  student: [
    { name: 'Overview', path: 'dashboard', icon: LayoutDashboard },
    { name: 'My internships', path: 'internships', icon: BriefcaseBusiness },
    { name: 'Weekly logs', path: 'logs', icon: BookOpen },
    { name: 'Documents', path: 'documents', icon: FileText },
  ],
  mentor: [
    { name: 'Overview', path: 'dashboard', icon: LayoutDashboard },
    { name: 'Assigned students', path: 'students', icon: Users },
    { name: 'Pending reviews', path: 'logs', icon: ClipboardCheck },
  ],
  admin: [
    { name: 'Overview', path: 'dashboard', icon: LayoutDashboard },
    { name: 'Approvals', path: 'approvals', icon: ClipboardCheck },
    { name: 'All internships', path: 'internships', icon: BriefcaseBusiness },
    { name: 'Companies', path: 'companies', icon: Building2 },
    { name: 'Users', path: 'users', icon: Users },
    { name: 'Mentor assignments', path: 'assignments', icon: GraduationCap },
    { name: 'Temporary mentors', path: 'temporary-mentors', icon: UserCheck },
    { name: 'Reports', path: 'reports', icon: BarChart3 },
  ],
} as const
const labels = { student: 'Student', mentor: 'Mentor', admin: 'Administrator' }

function PortalSidebar({ role, mode, close, collapsed }: { role: PreviewRole; mode: 'app' | 'preview'; close?: () => void; collapsed: boolean }) {
  const { user } = useAuth()
  const basePrefix = `/${mode}/${role}`
  return <>
    <div className="portal-brand"><Link className="brand" to={`${basePrefix}/dashboard`}><span className="brand-mark"><GraduationCap size={20}/></span>{!collapsed && <span>intern<span className="brand-accent">track</span><small>INTERNSHIP MANAGEMENT</small></span>}</Link>{close && <button className="portal-close" onClick={close} aria-label="Close navigation"><X size={20}/></button>}</div>
    <div className="portal-side-body"><span className="portal-nav-caption">{collapsed ? 'MENU' : 'WORKSPACE'}</span><nav className="portal-nav" aria-label={`${labels[role]} navigation`}>{navigation[role].map(({ name, path, icon: Icon }) => <NavLink key={path} to={`${basePrefix}/${path}`} onClick={close} title={collapsed ? name : undefined} className={({ isActive }) => isActive ? 'portal-nav-link active' : 'portal-nav-link'}><Icon size={18}/>{!collapsed && <span>{name}</span>}</NavLink>)}</nav>
      {!collapsed && !user && <><span className="portal-nav-caption portal-resources">ACCOUNT</span><Link className="portal-nav-link" to="/login" onClick={close}><LogIn size={18}/><span>Sign in</span></Link></>}
    </div>
    {!collapsed && <div className="portal-side-note"><span><ShieldCheck size={18}/></span><div><strong>{mode === 'app' && user ? `${user.name || labels[role]}` : 'Preview workspace'}</strong><p>{mode === 'app' && user ? `Signed in as ${user.role}` : 'No account connected'}</p></div></div>}
  </>
}

export function PortalLayout({ role, mode = 'app', children }: { role: PreviewRole; mode?: 'app' | 'preview'; children: ReactNode }) {
  const [mobileOpen, setMobileOpen] = useState(false)
  const [collapsed, setCollapsed] = useState(false)
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const basePrefix = `/${mode}/${role}`
  const page = navigation[role].find(item => location.pathname.startsWith(`${basePrefix}/${item.path}`))?.name || 'Overview'
  const initials = (user?.name || labels[role]).split(' ').map(part => part[0]).join('').slice(0, 2).toUpperCase()

  async function handleLogout() {
    await logout()
    navigate('/login', { replace: true })
  }

  return <div className={`portal-shell ${collapsed ? 'portal-collapsed' : ''}`}>
    <aside className="portal-sidebar"><PortalSidebar role={role} mode={mode} collapsed={collapsed}/><button className="portal-collapse" onClick={() => setCollapsed(!collapsed)} aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}><PanelLeftClose size={16}/>{!collapsed && <><span>Collapse sidebar</span><ChevronLeft size={14}/></>}</button></aside>
    {mobileOpen && <div className="portal-overlay" onClick={() => setMobileOpen(false)}><aside className="portal-mobile-sidebar" onClick={event => event.stopPropagation()}><PortalSidebar role={role} mode={mode} collapsed={false} close={() => setMobileOpen(false)}/></aside></div>}
    <div className="portal-main"><header className="portal-topbar"><div className="portal-top-left"><button className="portal-menu" aria-label="Open navigation" onClick={() => setMobileOpen(true)}><Menu size={20}/></button><div className="portal-breadcrumb"><span>{labels[role]} workspace</span><span>/</span><strong>{page}</strong></div></div><div className="portal-top-right">{mode === 'preview' ? <><span className="portal-preview-tag"><span/> FRONTEND PREVIEW</span><label className="role-picker"><span className="sr-only">Choose a workspace preview</span><select value={role} onChange={event => navigate(`/preview/${event.target.value}/dashboard`)}><option value="student">Student view</option><option value="mentor">Mentor view</option><option value="admin">Admin view</option></select><ChevronDown size={14}/></label><Link className="portal-signin" to="/login"><LogIn size={16}/><span>Sign in</span></Link><span className="portal-avatar" aria-label="Guest">G</span></> : <><span className="portal-preview-tag"><span/> {labels[role].toUpperCase()}</span><button type="button" className="portal-signin" onClick={() => void handleLogout()}><LogOut size={16}/><span>Sign out</span></button><span className="portal-avatar" title={user?.name || labels[role]}>{initials}</span></>}</div></header><main className="portal-content">{children}</main></div>
  </div>
}
export function PortalFooter() { return <footer className="portal-footer"><span>InternTrack <span className="footer-dot">·</span> Made for meaningful progress</span><span><FileChartColumn size={14}/> Connected to Go API</span></footer> }
