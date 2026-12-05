import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, ArrowRight, BarChart3, BriefcaseBusiness, Building2, ClipboardCheck, Download, GraduationCap, Plus, Users } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { api, formatDate, type AdminDashboardData, type AdminReportsData, type ApiEnvelope, type BackendUser, type Company, type Internship, type MentorMapping, type Paginated, type WeeklyLogExtension } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'
import { DataExplorer, type ExplorerRow } from './data-explorer'
import { BlankState, DetailRow, Field, MetricCard, PageIntro, Panel, PanelLink, PrimaryLink, SecondaryLink, TextAreaField, TextField } from './portal-parts'

const base = '/app/admin'

export function CompanyEdit() { return <CompanyForm edit/> }

export function AdminDashboard() {
  const { data } = useQuery({
    queryKey: ['admin-dashboard'],
    queryFn: async () => (await api.get<ApiEnvelope<AdminDashboardData>>('/admin/dashboard')).data.data,
  })

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="A clearer view of every journey." description="Keep your internship program connected, organized, and moving forward."/>
    <div className="portal-metrics">
      <MetricCard icon={GraduationCap} label="Students" detail="Active student accounts" value={data?.total_students ?? '—'}/>
      <MetricCard icon={Users} label="Mentors" detail="Active mentor accounts" value={data?.total_mentors ?? '—'}/>
      <MetricCard icon={Building2} label="Approved companies" detail="Available for internships" value={data?.active_companies ?? '—'}/>
      <MetricCard icon={BriefcaseBusiness} label="Total internships" detail="Across all statuses" value={data?.total_internships ?? '—'}/>
    </div>
    <div className="dashboard-grid">
      <Panel title="Internship overview" subtitle="Live program status counts." action={<PanelLink to={`${base}/internships`}>View internships</PanelLink>}>
        <div className="admin-status-row">
          <div><span>Active</span><strong>{data?.active_internships ?? 0}</strong></div>
          <div><span>Completed</span><strong>{data?.completed_internships ?? 0}</strong></div>
          <div><span>Cancelled</span><strong>{data?.cancelled_internships ?? 0}</strong></div>
          <div><span>Pending logs</span><strong>{data?.pending_weekly_logs ?? 0}</strong></div>
        </div>
      </Panel>
      <Panel title="Program activity" subtitle="Recently updated internships." action={<ClipboardCheck size={18} className="panel-head-icon"/>}>
        {data?.recent_internships?.length ? (
          <div>{data.recent_internships.map(item => (
            <DetailRow key={item.id} label={`${item.student?.name || `Student #${item.student_id}`} · ${item.role_title}`} value={item.lifecycle_status.toUpperCase()}/>
          ))}</div>
        ) : (
          <BlankState icon={ClipboardCheck} title="No recent activity" description="Recent internship updates will appear here."/>
        )}
      </Panel>
    </div>
    <div className="dashboard-grid bottom-grid">
      <Panel title="Companies" subtitle="Keep your approved company list up to date." action={<PanelLink to={`${base}/companies`}>Manage</PanelLink>}>
        <div className="small-empty"><span><Building2 size={19}/></span><div><strong>{data?.active_companies ?? 0} active company(ies)</strong><p>Manage organizations in the approved directory.</p></div></div>
      </Panel>
      <Panel title="Mentor assignments" subtitle="Bring students and mentors together." action={<PanelLink to={`${base}/assignments`}>Manage</PanelLink>}>
        <div className="small-empty"><span><Users size={19}/></span><div><strong>Support every student</strong><p>Assign mentors to students and monitor progress.</p></div></div>
      </Panel>
    </div>
  </>
}

export function AdminInternships() {
  const queryClient = useQueryClient()
  const { data, isLoading } = useQuery({
    queryKey: ['admin-internships'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>('/internships?page_size=50')).data.data,
  })
  const { data: extensions } = useQuery({
    queryKey: ['admin-log-extensions'],
    queryFn: async () => (await api.get<ApiEnvelope<WeeklyLogExtension[]>>('/admin/log-extensions')).data.data,
  })

  const [extInternshipId, setExtInternshipId] = useState('')
  const [extWeekNo, setExtWeekNo] = useState('')
  const [extUntil, setExtUntil] = useState('')
  const [extReason, setExtReason] = useState('')

  const grantMutation = useMutation({
    mutationFn: async () => {
      await api.post('/admin/log-extensions', {
        internship_id: Number(extInternshipId),
        week_no: Number(extWeekNo),
        extended_until: extUntil,
        reason: extReason.trim() || undefined,
      })
    },
    onSuccess: async () => {
      toast.success('Weekly log extension granted.')
      setExtWeekNo('')
      setExtUntil('')
      setExtReason('')
      await queryClient.invalidateQueries({ queryKey: ['admin-log-extensions'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to grant extension.')),
  })

  const joinedInternships = (data?.items || []).filter(i => i.lifecycle_status === 'joined')

  const rows: ExplorerRow[] = (data?.items || []).map(item => ({
    id: String(item.id),
    status: item.lifecycle_status,
    searchText: `${item.student?.name || ''} ${item.company?.name || ''} ${item.role_title}`,
    cells: [
      item.student?.name || `Student #${item.student_id}`,
      item.company?.name || `Company #${item.company_id}`,
      item.role_title,
      item.lifecycle_status.toUpperCase(),
      formatDate(item.start_date),
      formatDate(item.end_date),
    ],
  }))

  function submitExtension(e: FormEvent) {
    e.preventDefault()
    if (!extInternshipId || !extWeekNo || !extUntil) {
      toast.error('Select an internship, week number, and extended deadline date.')
      return
    }
    grantMutation.mutate()
  }

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="All internships" description="Monitor internship progress across your institution."/>
    <Panel title="Internship records" subtitle="All active (non-deleted) internship records.">
      <DataExplorer available={!isLoading} rows={rows} searchLabel="Search students, companies or roles" statusOptions={['draft', 'applied', 'offered', 'joined', 'completed', 'cancelled']} headings={['Student', 'Company', 'Role', 'Status', 'Start date', 'End date']} emptyTitle={isLoading ? 'Loading internships…' : 'No internship records'} emptyDescription="Student internship records will appear here once created."/>
    </Panel>
    <div className="assignment-grid" style={{ marginTop: '1.5rem' }}>
      <Panel title="Grant weekly log extension" subtitle="Allow a student to submit a missed weekly log after its deadline.">
        <form className="portal-form single" onSubmit={submitExtension}>
          <Field label="Joined internship">
            <select className="portal-input" value={extInternshipId} onChange={e => setExtInternshipId(e.target.value)}>
              <option value="">Select a joined internship</option>
              {joinedInternships.map(i => (
                <option key={i.id} value={String(i.id)}>{i.student?.name || `Student #${i.student_id}`} — {i.company?.name || `Company #${i.company_id}`} ({i.role_title})</option>
              ))}
            </select>
          </Field>
          <Field label="Week number"><TextField type="number" min={1} step={1} placeholder="e.g. 1" value={extWeekNo} onChange={e => setExtWeekNo(e.target.value)}/></Field>
          <Field label="Extended until"><TextField type="date" value={extUntil} onChange={e => setExtUntil(e.target.value)}/></Field>
          <Field label="Reason (optional)"><TextAreaField placeholder="Reason for extension" value={extReason} onChange={e => setExtReason(e.target.value)}/></Field>
          <button type="submit" className="portal-button primary" disabled={grantMutation.isPending}>{grantMutation.isPending ? 'Granting…' : 'Grant extension'}</button>
        </form>
      </Panel>
      <Panel title="Active log extensions" subtitle="Deadlines extended by administrators.">
        {extensions?.length ? (
          <div>{extensions.map(ext => (
            <DetailRow key={ext.id} label={`${ext.student?.name || `Student #${ext.student_id}`} · Week ${ext.week_no}`} value={`Until ${formatDate(ext.extended_until)}`}/>
          ))}</div>
        ) : (
          <BlankState icon={Users} title="No extensions granted" description="Granted weekly log extensions will appear here."/>
        )}
      </Panel>
    </div>
  </>
}

export function AdminCompanies() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin-companies'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Company>>>('/admin/companies?page_size=50')).data.data,
  })

  const rows: ExplorerRow[] = (data?.items || []).map(c => ({
    id: String(c.id),
    status: c.is_active ? 'active' : 'inactive',
    searchText: `${c.name} ${c.location || ''}`,
    cells: [
      c.name,
      c.website || '—',
      c.location || '—',
      c.is_active ? 'Active' : 'Inactive',
      <Link key="det" className="panel-link" to={`${base}/companies/details?id=${c.id}`}>Details <ArrowRight size={14}/></Link>,
    ],
  }))

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Companies" description="Manage the approved organizations in your internship program." action={<PrimaryLink to={`${base}/companies/new`}><Plus size={16}/> Add company</PrimaryLink>}/>
    <Panel title="Company directory" subtitle="Approved organizations available to students.">
      <DataExplorer available={!isLoading} rows={rows} searchLabel="Search companies" statusOptions={['active', 'inactive']} headings={['Company', 'Website', 'Location', 'Status', 'Action']} emptyTitle={isLoading ? 'Loading companies…' : 'No companies found'} emptyDescription="Add an approved company to get started."/>
    </Panel>
  </>
}

export function CompanyDetails() {
  const [params] = useSearchParams()
  const id = params.get('id') || ''
  const queryClient = useQueryClient()

  const { data: company, isLoading } = useQuery({
    queryKey: ['admin-company', id],
    enabled: !!id,
    queryFn: async () => (await api.get<ApiEnvelope<Company>>(`/admin/companies/${id}`)).data.data,
  })

  const toggleMutation = useMutation({
    mutationFn: async (isActive: boolean) => {
      await api.patch(`/admin/companies/${id}/status`, { is_active: isActive })
    },
    onSuccess: async () => {
      toast.success('Company status updated.')
      await queryClient.invalidateQueries({ queryKey: ['admin-company', id] })
      await queryClient.invalidateQueries({ queryKey: ['admin-companies'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to update company status.')),
  })

  return <>
    <Link className="portal-back" to={`${base}/companies`}><ArrowLeft size={16}/> Back to companies</Link>
    <PageIntro eyebrow="COMPANY MANAGEMENT" title={company?.name || 'Company details'} description="View and manage an approved company." action={company ? <SecondaryLink to={`${base}/companies/edit?id=${company.id}`}>Edit company</SecondaryLink> : undefined}/>
    {isLoading ? <Panel title="Loading…"><p>Fetching company details…</p></Panel> : !company ? <BlankState title="Company not found" description="Select a company from the directory."/> : (
      <Panel title="Company information" subtitle="Details from the approved company directory.">
        <DetailRow label="Company name" value={company.name}/>
        <DetailRow label="Website" value={company.website || '—'}/>
        <DetailRow label="Location" value={company.location || '—'}/>
        <DetailRow label="Description" value={company.description || '—'}/>
        <DetailRow label="Contact details" value={company.contact_details || '—'}/>
        <DetailRow label="Status" value={company.is_active ? 'Active' : 'Inactive'}/>
        <div className="form-actions">
          <button type="button" className="portal-button secondary" disabled={toggleMutation.isPending} onClick={() => toggleMutation.mutate(!company.is_active)}>
            {company.is_active ? 'Deactivate company' : 'Activate company'}
          </button>
        </div>
      </Panel>
    )}
  </>
}

export function CompanyForm({ edit = false }: { edit?: boolean }) {
  const [params] = useSearchParams()
  const editId = params.get('id') || ''
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const { data: existing } = useQuery({
    queryKey: ['admin-company', editId],
    enabled: edit && !!editId,
    queryFn: async () => (await api.get<ApiEnvelope<Company>>(`/admin/companies/${editId}`)).data.data,
  })

  const [draft, setDraft] = useState<{ name?: string; website?: string; location?: string; description?: string }>({})
  const name = draft.name ?? existing?.name ?? ''
  const website = draft.website ?? existing?.website ?? ''
  const location = draft.location ?? existing?.location ?? ''
  const description = draft.description ?? existing?.description ?? ''

  const saveMutation = useMutation({
    mutationFn: async () => {
      const payload = {
        name: name.trim(),
        website: website.trim() || undefined,
        location: location.trim() || undefined,
        description: description.trim() || undefined,
      }
      if (edit && editId) {
        return (await api.put<ApiEnvelope<Company>>(`/admin/companies/${editId}`, payload)).data.data
      }
      return (await api.post<ApiEnvelope<Company>>('/admin/companies', payload)).data.data
    },
    onSuccess: async saved => {
      toast.success(edit ? 'Company updated.' : 'Company created.')
      await queryClient.invalidateQueries({ queryKey: ['admin-companies'] })
      await queryClient.invalidateQueries({ queryKey: ['active-companies'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
      navigate(`${base}/companies/details?id=${saved.id}`)
    },
    onError: err => toast.error(getApiError(err, 'Failed to save company.')),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) { toast.error('Company name is required.'); return }
    saveMutation.mutate()
  }

  return <>
    <Link className="portal-back" to={`${base}/companies`}><ArrowLeft size={16}/> Back to companies</Link>
    <PageIntro eyebrow="COMPANY MANAGEMENT" title={edit ? 'Edit company' : 'Add a company'} description={edit ? 'Update company details.' : 'Create an organization in your approved company directory.'}/>
    <div className="form-layout">
      <Panel title="Company details" subtitle="Information students see when registering internships.">
        <form className="portal-form" onSubmit={submit}>
          <Field label="Company name"><TextField placeholder="Enter company name" value={name} onChange={e => setDraft(d => ({ ...d, name: e.target.value }))} required/></Field>
          <Field label="Website"><TextField placeholder="https://example.com" type="url" value={website} onChange={e => setDraft(d => ({ ...d, website: e.target.value }))}/></Field>
          <Field label="Location"><TextField placeholder="City or region" value={location} onChange={e => setDraft(d => ({ ...d, location: e.target.value }))}/></Field>
          <Field label="Description" wide><TextAreaField placeholder="A short description of the company." value={description} onChange={e => setDraft(d => ({ ...d, description: e.target.value }))}/></Field>
          <div className="form-actions">
            <SecondaryLink to={`${base}/companies`}>Cancel</SecondaryLink>
            <button type="submit" className="portal-button primary" disabled={saveMutation.isPending}>{saveMutation.isPending ? 'Saving…' : 'Save company'}</button>
          </div>
        </form>
      </Panel>
      <aside className="form-aside"><div className="tip-icon"><Building2 size={19}/></div><h3>A trusted directory</h3><p>Students select companies from this approved list.</p></aside>
    </div>
  </>
}

export function AdminUsers() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin-users'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?page_size=50')).data.data,
  })

  const rows: ExplorerRow[] = (data?.items || []).map(u => ({
    id: String(u.id),
    status: u.role,
    searchText: `${u.name} ${u.email} ${u.role}`,
    cells: [
      u.name,
      u.email,
      u.role.toUpperCase(),
      u.is_active ? 'Active' : 'Inactive',
      <Link key="det" className="panel-link" to={`${base}/users/details?id=${u.id}`}>Details <ArrowRight size={14}/></Link>,
    ],
  }))

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Users" description="Find and manage the people in your internship program."/>
    <Panel title="User directory" subtitle="Students, mentors, and administrators.">
      <DataExplorer available={!isLoading} rows={rows} searchLabel="Search users" statusOptions={['student', 'mentor', 'admin']} headings={['Name', 'Email', 'Role', 'Status', 'Action']} emptyTitle={isLoading ? 'Loading users…' : 'No users found'} emptyDescription="User accounts will appear here."/>
    </Panel>
  </>
}

export function UserDetails() {
  const [params] = useSearchParams()
  const id = params.get('id') || ''
  const queryClient = useQueryClient()

  const { data: user, isLoading } = useQuery({
    queryKey: ['admin-user', id],
    enabled: !!id,
    queryFn: async () => (await api.get<ApiEnvelope<BackendUser>>(`/admin/users/${id}`)).data.data,
  })

  const toggleMutation = useMutation({
    mutationFn: async (isActive: boolean) => {
      await api.patch(`/admin/users/${id}/status`, { is_active: isActive })
    },
    onSuccess: async () => {
      toast.success('User status updated.')
      await queryClient.invalidateQueries({ queryKey: ['admin-user', id] })
      await queryClient.invalidateQueries({ queryKey: ['admin-users'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to update user status.')),
  })

  return <>
    <Link className="portal-back" to={`${base}/users`}><ArrowLeft size={16}/> Back to users</Link>
    <PageIntro eyebrow="USER MANAGEMENT" title={user?.name || 'User details'} description="View and manage account status."/>
    {isLoading ? <Panel title="Loading…"><p>Fetching user details…</p></Panel> : !user ? <BlankState title="User not found" description="Select a user from the directory."/> : (
      <Panel title="Account information" subtitle="Authorized administrator view.">
        <DetailRow label="Name" value={user.name}/>
        <DetailRow label="Email" value={user.email}/>
        <DetailRow label="Role" value={user.role.toUpperCase()}/>
        <DetailRow label="Department" value={user.department || '—'}/>
        <DetailRow label="Roll number" value={user.roll_number || '—'}/>
        <DetailRow label="Account status" value={user.is_active ? 'Active' : 'Inactive'}/>
        <div className="form-actions">
          <button type="button" className="portal-button secondary" disabled={toggleMutation.isPending} onClick={() => toggleMutation.mutate(!user.is_active)}>
            {user.is_active ? 'Deactivate account' : 'Activate account'}
          </button>
        </div>
      </Panel>
    )}
  </>
}

export function AdminAssignments() {
  const queryClient = useQueryClient()
  const [mentorId, setMentorId] = useState('')
  const [studentId, setStudentId] = useState('')

  const { data: mentorsData } = useQuery({
    queryKey: ['admin-users', 'mentor'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?role=mentor&is_active=true&page_size=50')).data.data,
  })
  const { data: studentsData } = useQuery({
    queryKey: ['admin-users', 'student'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?role=student&is_active=true&page_size=50')).data.data,
  })
  const { data: mappingsData } = useQuery({
    queryKey: ['admin-mentor-mappings'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<MentorMapping>>>('/admin/mentor-mappings?page_size=50')).data.data,
  })

  const assignMutation = useMutation({
    mutationFn: async () => {
      await api.post('/admin/mentor-mappings', { mentor_id: Number(mentorId), student_id: Number(studentId) })
    },
    onSuccess: async () => {
      toast.success('Mentor assigned to student.')
      setMentorId('')
      setStudentId('')
      await queryClient.invalidateQueries({ queryKey: ['admin-mentor-mappings'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to assign mentor.')),
  })

  const deleteMutation = useMutation({
    mutationFn: async (mappingId: number) => {
      await api.delete(`/admin/mentor-mappings/${mappingId}`)
    },
    onSuccess: async () => {
      toast.success('Mentor assignment removed.')
      await queryClient.invalidateQueries({ queryKey: ['admin-mentor-mappings'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to remove assignment.')),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!mentorId || !studentId) { toast.error('Select both a mentor and a student.'); return }
    assignMutation.mutate()
  }

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Mentor assignments" description="Connect students with the mentors supporting their progress."/>
    <div className="assignment-grid">
      <Panel title="Create an assignment" subtitle="Choose a mentor and a student.">
        <form className="portal-form single" onSubmit={submit}>
          <Field label="Mentor">
            <select className="portal-input" value={mentorId} onChange={e => setMentorId(e.target.value)}>
              <option value="">Select a mentor</option>
              {(mentorsData?.items || []).map(m => <option key={m.id} value={String(m.id)}>{m.name} ({m.email})</option>)}
            </select>
          </Field>
          <Field label="Student">
            <select className="portal-input" value={studentId} onChange={e => setStudentId(e.target.value)}>
              <option value="">Select a student</option>
              {(studentsData?.items || []).map(s => <option key={s.id} value={String(s.id)}>{s.name} ({s.roll_number || s.email})</option>)}
            </select>
          </Field>
          <button type="submit" className="portal-button primary" disabled={assignMutation.isPending}>{assignMutation.isPending ? 'Assigning…' : 'Assign mentor'}</button>
        </form>
      </Panel>
      <Panel title="Existing assignments" subtitle="Active student and mentor mappings.">
        {mappingsData?.items?.length ? (
          <div>{mappingsData.items.map(m => (
            <div key={m.id} className="detail-row">
              <span>{m.student?.name || `Student #${m.student_id}`} → <strong>{m.mentor?.name || `Mentor #${m.mentor_id}`}</strong></span>
              <button type="button" className="panel-link" onClick={() => deleteMutation.mutate(m.id)}>Remove</button>
            </div>
          ))}</div>
        ) : (
          <BlankState icon={Users} title="No active assignments" description="Create an assignment on the left."/>
        )}
      </Panel>
    </div>
  </>
}

export function AdminReports() {
  const { data } = useQuery({
    queryKey: ['admin-reports'],
    queryFn: async () => (await api.get<ApiEnvelope<AdminReportsData>>('/admin/reports')).data.data,
  })

  async function exportCSV() {
    try {
      const res = await api.get<Blob>('/admin/reports/export', { responseType: 'blob' })
      const url = window.URL.createObjectURL(res.data)
      const a = document.createElement('a')
      a.href = url
      a.download = 'interntrack-internships-report.csv'
      a.click()
      window.URL.revokeObjectURL(url)
    } catch (err) {
      toast.error(getApiError(err, 'Failed to export CSV.'))
    }
  }

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Reports" description="Program-wide internship analytics and exports." action={<button type="button" className="portal-button secondary" onClick={() => void exportCSV()}><Download size={16}/> Export CSV</button>}/>
    <div className="report-grid">
      <Panel title="Internship status" subtitle="Breakdown of internships by lifecycle status.">
        {data?.status_distribution?.length ? (
          <div>{data.status_distribution.map(s => <DetailRow key={s.lifecycle_status} label={s.lifecycle_status.toUpperCase()} value={String(s.count)}/>)}</div>
        ) : <BlankState icon={BarChart3} title="No data yet" description="Status distribution appears when internships exist."/>}
      </Panel>
      <Panel title="Completion statistics" subtitle="Overall internship completion metrics.">
        <DetailRow label="Total internships" value={String(data?.total_internships ?? 0)}/>
        <DetailRow label="In progress" value={String(data?.in_progress ?? 0)}/>
        <DetailRow label="Completed" value={String(data?.completed_internships ?? 0)}/>
        <DetailRow label="Cancelled" value={String(data?.cancelled_internships ?? 0)}/>
      </Panel>
      <Panel title="Company-wise distribution" subtitle="Internships across approved companies.">
        {data?.company_distribution?.length ? (
          <div>{data.company_distribution.map(c => <DetailRow key={c.company_id} label={c.company_name} value={String(c.count)}/>)}</div>
        ) : <BlankState icon={BarChart3} title="No company data yet" description="Company counts appear when internships exist."/>}
      </Panel>
      <Panel title="Student progress" subtitle="Internship and weekly log summary per student.">
        {data?.student_progress?.length ? (
          <div>{data.student_progress.map(sp => (
            <DetailRow key={sp.student_id} label={`${sp.student_name} (${sp.roll_number || 'N/A'})`} value={`${sp.total_internships} intern · ${sp.logs_approved}/${sp.logs_submitted} logs approved`}/>
          ))}</div>
        ) : <BlankState icon={BarChart3} title="No student data yet" description="Student summaries appear here."/>}
      </Panel>
    </div>
  </>
}
