import axios from 'axios'
import type { AuthAdapter, AuthenticatedUser, UserRole } from '@/components/auth-context'

const TOKEN_STORAGE_KEY = 'interntrack_token'

export const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 15000,
})

export const UNAUTHORIZED_EVENT = 'interntrack:unauthorized'

export function getTokenExpirationMs(): number | null {
  if (typeof window === 'undefined') return null
  const token = window.localStorage.getItem(TOKEN_STORAGE_KEY)
  if (!token) return null
  const parts = token.split('.')
  if (parts.length !== 3) return null
  try {
    const base64 = parts[1].replace(/-/g, '+').replace(/_/g, '/')
    const padded = base64.padEnd(base64.length + ((4 - (base64.length % 4)) % 4), '=')
    const payload = JSON.parse(window.atob(padded)) as { exp?: number }
    return typeof payload.exp === 'number' ? payload.exp * 1000 : null
  } catch {
    return null
  }
}

api.interceptors.request.use(config => {
  const token = typeof window !== 'undefined' ? window.localStorage.getItem(TOKEN_STORAGE_KEY) : null
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  response => response,
  error => {
    if (typeof window !== 'undefined' && axios.isAxiosError(error) && error.response?.status === 401) {
      const reqUrl = String(error.config?.url || '')
      if (!reqUrl.includes('/auth/login') && !reqUrl.includes('/auth/google')) {
        window.localStorage.removeItem(TOKEN_STORAGE_KEY)
        window.dispatchEvent(new CustomEvent(UNAUTHORIZED_EVENT))
      }
    }
    return Promise.reject(error)
  },
)

export type ApiEnvelope<T> = {
  success: boolean
  message: string
  data: T
}

export type BackendUser = {
  id: number
  name: string
  email: string
  role: UserRole
  roll_number?: string
  department?: string
  is_active: boolean
  status: string
  created_at: string
  updated_at: string
}

export type Company = {
  id: number
  name: string
  website?: string
  location?: string
  description?: string
  contact_details?: string
  is_active: boolean
  status: string
  created_at: string
  updated_at: string
}

export type LifecycleStatus = 'draft' | 'applied' | 'offered' | 'joined' | 'completed' | 'cancelled'

export type Internship = {
  id: number
  student_id: number
  company_id: number
  role_title: string
  description?: string
  start_date?: string
  end_date?: string
  lifecycle_status: LifecycleStatus
  applied_at?: string
  offered_at?: string
  joined_at?: string
  completed_at?: string
  cancelled_at?: string
  cancellation_reason?: string
  offer_approval_status?: 'none' | 'pending' | 'approved' | 'rejected'
  offer_review_remark?: string
  status: string
  created_at: string
  updated_at: string
  company?: Company
  student?: BackendUser
  mentor?: BackendUser
}

export type InternshipDocument = {
  id: number
  internship_id: number
  student_id: number
  document_type: 'offer' | 'completion'
  original_filename: string
  mime_type: string
  file_size: number
  created_at: string
}

export type WeeklyLog = {
  id: number
  internship_id: number
  student_id: number
  week_no: number
  work_summary: string
  tasks_completed?: string
  skills_learned?: string
  challenges?: string
  next_week_plan?: string
  review_status: 'submitted' | 'approved' | 'rejected'
  reviewed_by?: number
  review_remark?: string
  submitted_at: string
  reviewed_at?: string
  student?: BackendUser
  internship?: Internship
}

export type MentorMapping = {
  id: number
  mentor_id: number
  student_id: number
  assigned_by: number
  status: string
  created_at: string
  mentor?: BackendUser
  student?: BackendUser
}

export type WeeklyLogExtension = {
  id: number
  internship_id: number
  student_id: number
  week_no: number
  extended_until: string
  reason?: string
  granted_by: number
  created_at: string
  student?: BackendUser
  internship?: Internship
}

export type TemporaryMentorRequest = {
  id: number
  student_id: number
  requesting_mentor_id?: number
  temporary_mentor_id?: number
  start_date: string
  end_date: string
  reason: string
  request_status: 'pending' | 'approved' | 'rejected'
  reviewed_by?: number
  review_remark?: string
  reviewed_at?: string
  created_at: string
  student?: BackendUser
  requesting_mentor?: BackendUser
  temporary_mentor?: BackendUser
}

export type Paginated<T> = {
  items: T[]
  total: number
  page: number
  page_size: number
}

export type StudentDashboardData = {
  total_internships: number
  in_progress: number
  completed: number
  pending_logs: number
  status_breakdown: { lifecycle_status: LifecycleStatus; count: number }[]
  recent_internships: Internship[]
  recent_feedback: WeeklyLog[]
}

export type MentorDashboardData = {
  assigned_students: number
  active_internships: number
  completed_internships: number
  pending_reviews: number
  pending_logs: WeeklyLog[]
  recent_reviews: WeeklyLog[]
}

export type AdminDashboardData = {
  total_students: number
  total_mentors: number
  active_companies: number
  total_internships: number
  active_internships: number
  completed_internships: number
  cancelled_internships: number
  pending_weekly_logs: number
  recent_internships: Internship[]
}

export type AdminReportsData = {
  status_distribution: { lifecycle_status: string; count: number }[]
  total_internships: number
  completed_internships: number
  in_progress: number
  cancelled_internships: number
  company_distribution: { company_id: number; company_name: string; count: number }[]
  student_progress: {
    student_id: number
    student_name: string
    roll_number: string
    total_internships: number
    completed_count: number
    logs_submitted: number
    logs_approved: number
  }[]
  total_students: number
  page: number
  page_size: number
}

export const authAdapter: AuthAdapter = {
  async currentUser(): Promise<AuthenticatedUser | null> {
    const token = typeof window !== 'undefined' ? window.localStorage.getItem(TOKEN_STORAGE_KEY) : null
    if (!token) return null
    try {
      const response = await api.get<ApiEnvelope<BackendUser>>('/auth/me')
      const user = response.data?.data
      if (!user) return null
      return { id: String(user.id), role: user.role, name: user.name }
    } catch (error) {
      if (axios.isAxiosError(error) && error.response?.status === 401) {
        window.localStorage.removeItem(TOKEN_STORAGE_KEY)
        return null
      }
      throw error
    }
  },

  async login(credentials: { email: string; password: string }): Promise<void> {
    const response = await api.post<ApiEnvelope<{ token: string; user: BackendUser }>>('/auth/login', credentials)
    const token = response.data?.data?.token
    if (!token) {
      throw new Error('Authentication token missing from server response.')
    }
    window.localStorage.setItem(TOKEN_STORAGE_KEY, token)
  },

  async loginWithGoogle(credential: string): Promise<void> {
    const response = await api.post<ApiEnvelope<{ token: string; user: BackendUser }>>('/auth/google', { credential })
    const token = response.data?.data?.token
    if (!token) {
      throw new Error('Authentication token missing from server response.')
    }
    window.localStorage.setItem(TOKEN_STORAGE_KEY, token)
  },

  async logout(): Promise<void> {
    try {
      await api.post('/auth/logout')
    } finally {
      window.localStorage.removeItem(TOKEN_STORAGE_KEY)
    }
  },
}

export type AuthConfigData = {
  google_enabled: boolean
  google_client_id: string
}

export async function fetchAuthConfig(): Promise<AuthConfigData> {
  const response = await api.get<ApiEnvelope<AuthConfigData>>('/auth/config')
  return response.data?.data ?? { google_enabled: false, google_client_id: '' }
}

export function formatDate(value?: string): string {
  if (!value) return '—'
  return value.slice(0, 10)
}
