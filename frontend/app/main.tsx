import React from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Navigate, Route, Routes, useParams } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Toaster } from 'sonner'
import { LoginPage } from '@/components/login-page'
import { AuthProvider, useAuth } from '@/components/auth-context'
import { authAdapter } from '@/lib/api'
import { ProtectedRoute, RoleRoute } from '@/components/route-guards'
import { SessionLoadingScreen } from '@/components/portal-parts'
import { PortalFooter, PortalLayout, type PreviewRole } from '@/components/portal-layout'
import { StudentDashboard, StudentInternships, InternshipDetails, StudentLogs, StudentDocuments } from '@/components/student-pages'
import { InternshipForm, WeeklyLogForm } from '@/components/student-forms'
import { MentorDashboard, MentorStudents, MentorStudentDetails, MentorLogs, MentorReview } from '@/components/mentor-pages'
import { AdminDashboard, AdminApprovals, AdminInternships, AdminCompanies, CompanyForm, CompanyEdit, CompanyDetails, AdminUsers, UserForm, UserDetails, AdminAssignments, AdminTemporaryMentors, AdminReports } from '@/components/admin-pages'
import './globals.css'

function InternshipEdit() { return <InternshipForm edit/> }

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } } })
const pages: Record<PreviewRole, Record<string, React.ComponentType>> = {
  student: { dashboard: StudentDashboard, internships: StudentInternships, 'internships/new': InternshipForm, 'internships/edit': InternshipEdit, 'internships/details': InternshipDetails, logs: StudentLogs, 'logs/new': WeeklyLogForm, documents: StudentDocuments },
  mentor: { dashboard: MentorDashboard, students: MentorStudents, 'students/details': MentorStudentDetails, logs: MentorLogs, 'logs/review': MentorReview },
  admin: { dashboard: AdminDashboard, approvals: AdminApprovals, internships: AdminInternships, companies: AdminCompanies, 'companies/new': CompanyForm, 'companies/edit': CompanyEdit, 'companies/details': CompanyDetails, users: AdminUsers, 'users/new': UserForm, 'users/details': UserDetails, assignments: AdminAssignments, 'temporary-mentors': AdminTemporaryMentors, reports: AdminReports },
}

function WorkspacePage({ mode }: { mode: 'app' | 'preview' }) {
  const { role, '*': page = 'dashboard' } = useParams()
  if (role !== 'student' && role !== 'mentor' && role !== 'admin') return <Navigate to="/not-found" replace />
  const Page = pages[role][page]
  if (!Page) return <Navigate to="/not-found" replace />
  return <PortalLayout role={role} mode={mode}><Page/><PortalFooter/></PortalLayout>
}

function HomeRedirect() {
  const { status, user } = useAuth()
  if (status === 'loading') return <SessionLoadingScreen/>
  if (status === 'authenticated' && user) return <Navigate to={`/app/${user.role}/dashboard`} replace />
  return <Navigate to="/login" replace />
}

function NotFound() { return <div className="not-found"><h1>Page not found</h1><p>This page doesn’t exist or isn’t available.</p><a href="/">Back to InternTrack</a></div> }
function Unauthorized() { return <div className="not-found"><h1>Access unavailable</h1><p>You don’t have access to this page. Sign in with an authorized account.</p><a href="/login">Go to sign in</a></div> }

createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <QueryClientProvider client={queryClient}>
      <AuthProvider adapter={authAdapter}>
        <BrowserRouter>
          <Routes>
            <Route path="/" element={<HomeRedirect/>}/>
            <Route path="/preview/*" element={<Navigate to="/" replace/>}/>
            <Route path="/app/:role/*" element={<ProtectedRoute><RoleRoute><WorkspacePage mode="app"/></RoleRoute></ProtectedRoute>}/>
            <Route path="/login" element={<LoginPage/>}/>
            <Route path="/unauthorized" element={<Unauthorized/>}/>
            <Route path="*" element={<NotFound/>}/>
          </Routes>
          <Toaster richColors position="bottom-right"/>
        </BrowserRouter>
      </AuthProvider>
    </QueryClientProvider>
  </React.StrictMode>,
)
