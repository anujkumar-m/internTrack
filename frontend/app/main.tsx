import React from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter, Navigate, Route, Routes, useParams } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Toaster } from 'sonner'
import { Showcase } from '@/components/showcase'
import { LoginPage } from '@/components/login-page'
import { AuthProvider } from '@/components/auth-context'
import { ProtectedRoute, RoleRoute } from '@/components/route-guards'
import { PortalFooter, PortalLayout, type PreviewRole } from '@/components/portal-layout'
import { StudentDashboard, StudentInternships, InternshipDetails, StudentLogs, StudentDocuments } from '@/components/student-pages'
import { InternshipForm, WeeklyLogForm } from '@/components/student-forms'
function InternshipEdit() { return <InternshipForm edit/> }
import { MentorDashboard, MentorStudents, MentorStudentDetails, MentorLogs, MentorReview } from '@/components/mentor-pages'
import { AdminDashboard, AdminInternships, AdminCompanies, CompanyForm, CompanyEdit, CompanyDetails, AdminUsers, UserDetails, AdminAssignments, AdminReports } from '@/components/admin-pages'
import './globals.css'

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } } })
const pages: Record<PreviewRole, Record<string, React.ComponentType>> = {
  student: { dashboard: StudentDashboard, internships: StudentInternships, 'internships/new': InternshipForm, 'internships/edit': InternshipEdit, 'internships/details': InternshipDetails, logs: StudentLogs, 'logs/new': WeeklyLogForm, documents: StudentDocuments },
  mentor: { dashboard: MentorDashboard, students: MentorStudents, 'students/details': MentorStudentDetails, logs: MentorLogs, 'logs/review': MentorReview },
  admin: { dashboard: AdminDashboard, internships: AdminInternships, companies: AdminCompanies, 'companies/new': CompanyForm, 'companies/edit': CompanyEdit, 'companies/details': CompanyDetails, users: AdminUsers, 'users/details': UserDetails, assignments: AdminAssignments, reports: AdminReports },
}
function PreviewPage() {
  const { role, '*': page = 'dashboard' } = useParams()
  if (role !== 'student' && role !== 'mentor' && role !== 'admin') return <Navigate to="/not-found" replace />
  const Page = pages[role][page]
  if (!Page) return <Navigate to="/not-found" replace />
  return <PortalLayout role={role}><Page/><PortalFooter/></PortalLayout>
}
function NotFound() { return <div className="not-found"><h1>Page not found</h1><p>This page doesn’t exist or isn’t available.</p><a href="/">Back to the preview</a></div> }
function Unauthorized() { return <div className="not-found"><h1>Access unavailable</h1><p>You don’t have access to this page. Sign in with an authorized account when authentication is connected.</p><a href="/login">Go to sign in</a></div> }
createRoot(document.getElementById('root')!).render(
  <React.StrictMode><QueryClientProvider client={queryClient}><AuthProvider><BrowserRouter><Routes><Route path="/" element={<Navigate to="/preview/student/dashboard" replace/>}/><Route path="/preview/:role/*" element={<PreviewPage/>}/><Route path="/app/:role/*" element={<ProtectedRoute><RoleRoute><PreviewPage/></RoleRoute></ProtectedRoute>}/><Route path="/showcase" element={<Showcase/>}/><Route path="/login" element={<LoginPage/>}/><Route path="/unauthorized" element={<Unauthorized/>}/><Route path="*" element={<NotFound/>}/></Routes><Toaster richColors position="bottom-right"/></BrowserRouter></AuthProvider></QueryClientProvider></React.StrictMode>,
)
