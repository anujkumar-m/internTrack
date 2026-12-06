import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, ArrowRight, BarChart3, BriefcaseBusiness, Building2, ClipboardCheck, Download, GraduationCap, Loader2, Plus, Users } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { api, formatDate, type AdminDashboardData, type AdminReportsData, type ApiEnvelope, type BackendUser, type Company, type Internship, type MentorMapping, type Paginated, type TemporaryMentorRequest, type WeeklyLogExtension } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'
import { DataExplorer, type ExplorerRow } from './data-explorer'
import { InternshipDocumentsModal } from './internship-documents-modal'
import { BlankState, DashboardSkeleton, DetailRow, Field, LoadingSpinner, MetricCard, PageIntro, Panel, PanelLink, PrimaryLink, SecondaryLink, SkeletonBlock, TextAreaField, TextField } from './portal-parts'

const base = '/app/admin'

export function CompanyEdit() { return <CompanyForm edit/> }

export function AdminDashboard() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin-dashboard'],
    queryFn: async () => (await api.get<ApiEnvelope<AdminDashboardData>>('/admin/dashboard')).data.data,
  })

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="A clearer view of every journey." description="Keep your internship program connected, organized, and moving forward."/>
    {isLoading ? <DashboardSkeleton/> : <>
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
        <div className="small-empty"><span><Users size={19}/></span><div><strong>Support every student</strong><p>Assign mentors after student offer approval, or <Link className="panel-link" to={`${base}/approvals`}>review pending approvals</Link>.</p></div></div>
      </Panel>
    </div>
    </>}
  </>
}

export function AdminApprovals() {
  const queryClient = useQueryClient()
  const [docModal, setDocModal] = useState<{ id: number; title: string } | null>(null)
  const [offerRemarks, setOfferRemarks] = useState<Record<number, string>>({})
  const [tempMentors, setTempMentors] = useState<Record<number, string>>({})
  const [tempRemarks, setTempRemarks] = useState<Record<number, string>>({})

  const { data: internshipsData, isLoading: loadingOffers } = useQuery({
    queryKey: ['admin-internships', 'offered'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>('/internships?status=offered&page_size=50')).data.data,
  })
  const { data: tempRequests, isLoading: loadingTemp } = useQuery({
    queryKey: ['admin-temporary-mentors'],
    queryFn: async () => (await api.get<ApiEnvelope<TemporaryMentorRequest[]>>('/admin/temporary-mentor-requests')).data.data,
  })
  const { data: mentorsData } = useQuery({
    queryKey: ['admin-users', 'mentor'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?role=mentor&is_active=true&page_size=50')).data.data,
  })

  const offerMutation = useMutation({
    mutationFn: async ({ id, action, remark }: { id: number; action: 'approve' | 'reject'; remark?: string }) => {
      await api.post(`/admin/internships/${id}/offer-review`, { action, remark })
    },
    onSuccess: async () => {
      toast.success('Student offer review saved.')
      await queryClient.invalidateQueries({ queryKey: ['admin-internships'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-offered-unassigned'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to review offer letter.')),
  })

  const tempMutation = useMutation({
    mutationFn: async ({ id, action, temporary_mentor_id, remark }: { id: number; action: 'approve' | 'reject'; temporary_mentor_id?: number; remark?: string }) => {
      await api.post(`/admin/temporary-mentor-requests/${id}/review`, { action, temporary_mentor_id, remark })
    },
    onSuccess: async () => {
      toast.success('Temporary mentor request reviewed.')
      await queryClient.invalidateQueries({ queryKey: ['admin-temporary-mentors'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to review temporary mentor request.')),
  })

  const offeredList = internshipsData?.items || []
  const pendingOffers = offeredList.filter(i => i.offer_approval_status === 'pending')
  const reviewedOffers = offeredList.filter(i => i.offer_approval_status === 'approved' || i.offer_approval_status === 'rejected')

  const allTemp = tempRequests || []
  const pendingTemp = allTemp.filter(r => r.request_status === 'pending')
  const reviewedTemp = allTemp.filter(r => r.request_status === 'approved' || r.request_status === 'rejected')
  const mentors = mentorsData?.items || []

  return <>
    <PageIntro eyebrow="ADMIN APPROVALS" title="Approvals & Mentor Allotment" description="Approve student offer letters before mentor assignment, and review mentor temporary allotment requests." action={<SecondaryLink to={`${base}/assignments`}>Go to Mentor assignments</SecondaryLink>}/>
    <div className="portal-metrics">
      <MetricCard icon={ClipboardCheck} label="Pending offer letters" detail="Awaiting offer approval" value={pendingOffers.length}/>
      <MetricCard icon={Users} label="Pending temp requests" detail="Mentor coverage requests" value={pendingTemp.length}/>
      <MetricCard icon={BriefcaseBusiness} label="Approved offers" detail="Ready for join & mentor" value={offeredList.filter(i => i.offer_approval_status === 'approved').length}/>
      <MetricCard icon={GraduationCap} label="Approved temp allotments" detail="Active/past coverage" value={allTemp.filter(r => r.request_status === 'approved').length}/>
    </div>

    <div className="assignment-grid">
      <Panel title="Student offer letter approvals" subtitle="Students cannot join or be assigned a mentor until their offer letter is approved.">
        {loadingOffers ? <div style={{ display: 'grid', gap: '0.75rem' }}><LoadingSpinner label="Loading offer approvals…"/><SkeletonBlock lines={4}/></div> : pendingOffers.length === 0 ? (
          <BlankState icon={ClipboardCheck} title="No pending offer letters" description="Uploaded student offer letters awaiting approval will appear here."/>
        ) : (
          <div style={{ display: 'grid', gap: '1rem' }}>
            {pendingOffers.map(item => (
              <div key={item.id} style={{ padding: '0.85rem', border: '1px solid #e2e8f0', borderRadius: '8px' }}>
                <DetailRow label="Student" value={`${item.student?.name || `Student #${item.student_id}`}${item.student?.roll_number ? ` (${item.student.roll_number})` : ''}`}/>
                <DetailRow label="Company & role" value={`${item.company?.name || `Company #${item.company_id}`} · ${item.role_title}`}/>
                <DetailRow label="Offered date" value={formatDate(item.offered_at || item.updated_at)}/>
                <div style={{ display: 'grid', gap: '0.5rem', marginTop: '0.5rem' }}>
                  <TextField placeholder="Remark (required if rejecting)" value={offerRemarks[item.id] || ''} onChange={e => setOfferRemarks(prev => ({ ...prev, [item.id]: e.target.value }))}/>
                  <div className="form-actions">
                    <button type="button" className="portal-button secondary" onClick={() => setDocModal({ id: item.id, title: `${item.student?.name || 'Student'} — Offer letter` })}>View PDF</button>
                    <button type="button" className="portal-button secondary" disabled={offerMutation.isPending} onClick={() => {
                      const r = (offerRemarks[item.id] || '').trim()
                      if (!r) { toast.error('Enter a rejection remark.'); return }
                      offerMutation.mutate({ id: item.id, action: 'reject', remark: r })
                    }}>Reject</button>
                    <button type="button" className="portal-button primary" disabled={offerMutation.isPending} onClick={() => offerMutation.mutate({ id: item.id, action: 'approve', remark: (offerRemarks[item.id] || '').trim() || undefined })}>Approve offer</button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </Panel>

      <Panel title="Mentor temporary allotment requests" subtitle="Review requests from assigned mentors and allot a temporary mentor.">
        {loadingTemp ? <div style={{ display: 'grid', gap: '0.75rem' }}><LoadingSpinner label="Loading mentor requests…"/><SkeletonBlock lines={4}/></div> : pendingTemp.length === 0 ? (
          <BlankState icon={Users} title="No pending temporary requests" description="Temporary mentor allotment requests sent by mentors will appear here."/>
        ) : (
          <div style={{ display: 'grid', gap: '1rem' }}>
            {pendingTemp.map(req => (
              <div key={req.id} style={{ padding: '0.85rem', border: '1px solid #e2e8f0', borderRadius: '8px' }}>
                <DetailRow label="Student" value={req.student?.name || `Student #${req.student_id}`}/>
                <DetailRow label="Requesting mentor" value={req.requesting_mentor?.name || `Mentor #${req.requesting_mentor_id}`}/>
                <DetailRow label="Coverage dates" value={`${formatDate(req.start_date)} → ${formatDate(req.end_date)}`}/>
                <DetailRow label="Reason" value={req.reason}/>
                <div style={{ display: 'grid', gap: '0.5rem', marginTop: '0.5rem' }}>
                  <select className="portal-input" value={tempMentors[req.id] || ''} onChange={e => setTempMentors(prev => ({ ...prev, [req.id]: e.target.value }))}>
                    <option value="">Select temporary mentor to allot</option>
                    {mentors.filter(m => m.id !== req.requesting_mentor_id).map(m => <option key={m.id} value={String(m.id)}>{m.name} ({m.email})</option>)}
                  </select>
                  <TextField placeholder="Remark (required if rejecting)" value={tempRemarks[req.id] || ''} onChange={e => setTempRemarks(prev => ({ ...prev, [req.id]: e.target.value }))}/>
                  <div className="form-actions">
                    <button type="button" className="portal-button secondary" disabled={tempMutation.isPending} onClick={() => {
                      const r = (tempRemarks[req.id] || '').trim()
                      if (!r) { toast.error('Enter a rejection remark.'); return }
                      tempMutation.mutate({ id: req.id, action: 'reject', remark: r })
                    }}>Reject</button>
                    <button type="button" className="portal-button primary" disabled={!tempMentors[req.id] || tempMutation.isPending} onClick={() => tempMutation.mutate({ id: req.id, action: 'approve', temporary_mentor_id: Number(tempMentors[req.id]), remark: (tempRemarks[req.id] || '').trim() || undefined })}>Approve & Allot</button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </Panel>
    </div>

    <div className="dashboard-grid" style={{ marginTop: '1.5rem' }}>
      <Panel title="Reviewed student offers" subtitle="Recently approved or rejected offer letters." action={<PanelLink to={`${base}/assignments`}>Assign mentors</PanelLink>}>
        {reviewedOffers.length ? (
          <div>{reviewedOffers.map(item => (
            <DetailRow key={item.id} label={`${item.student?.name || `Student #${item.student_id}`} · ${item.company?.name || ''}`} value={(item.offer_approval_status || '').toUpperCase()}/>
          ))}</div>
        ) : <BlankState icon={ClipboardCheck} title="No reviewed offers yet" description="Approved and rejected offers will appear here."/>}
      </Panel>
      <Panel title="Reviewed temporary allotments" subtitle="Recently approved or rejected mentor requests." action={<PanelLink to={`${base}/temporary-mentors`}>Manage all</PanelLink>}>
        {reviewedTemp.length ? (
          <div>{reviewedTemp.map(req => (
            <DetailRow key={req.id} label={`${req.student?.name || `Student #${req.student_id}`} → ${req.temporary_mentor?.name || 'None'}`} value={req.request_status.toUpperCase()}/>
          ))}</div>
        ) : <BlankState icon={Users} title="No reviewed requests yet" description="Reviewed temporary mentor requests will appear here."/>}
      </Panel>
    </div>
    <InternshipDocumentsModal internshipId={docModal?.id ?? null} title={docModal?.title} onClose={() => setDocModal(null)}/>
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
  const [stageTab, setStageTab] = useState<'all' | 'applied' | 'offered_joined' | 'completed'>('all')
  const [docModal, setDocModal] = useState<{ id: number; title: string } | null>(null)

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

  const reviewOfferMutation = useMutation({
    mutationFn: async ({ id, action, remark }: { id: number; action: 'approve' | 'reject'; remark?: string }) => {
      await api.post(`/admin/internships/${id}/offer-review`, { action, remark })
    },
    onSuccess: async () => {
      toast.success('Offer review saved.')
      await queryClient.invalidateQueries({ queryKey: ['admin-internships'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-offered-unassigned'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to review offer.')),
  })

  function handleRejectOffer(internshipId: number) {
    const remark = window.prompt('Enter rejection remark for the student:')
    if (!remark || !remark.trim()) return
    reviewOfferMutation.mutate({ id: internshipId, action: 'reject', remark: remark.trim() })
  }

  const allItems = data?.items || []
  const appliedCount = allItems.filter(i => i.lifecycle_status === 'applied').length
  const offeredJoinedCount = allItems.filter(i => i.lifecycle_status === 'offered' || i.lifecycle_status === 'joined').length
  const completedCount = allItems.filter(i => i.lifecycle_status === 'completed').length

  const stageFiltered = allItems.filter(item => {
    if (stageTab === 'applied') return item.lifecycle_status === 'applied'
    if (stageTab === 'offered_joined') return item.lifecycle_status === 'offered' || item.lifecycle_status === 'joined'
    if (stageTab === 'completed') return item.lifecycle_status === 'completed'
    return true
  })

  const joinedInternships = allItems.filter(i => i.lifecycle_status === 'joined')

  const rows: ExplorerRow[] = stageFiltered.map(item => ({
    id: String(item.id),
    status: item.lifecycle_status,
    searchText: `${item.student?.name || ''} ${item.student?.roll_number || ''} ${item.company?.name || ''} ${item.role_title} ${item.mentor?.name || ''}`,
    cells: [
      <span key="stu"><strong>{item.student?.name || `Student #${item.student_id}`}</strong>{item.student?.roll_number ? <><br/><small>{item.student.roll_number}</small></> : null}</span>,
      item.company?.name || `Company #${item.company_id}`,
      item.role_title,
      item.mentor?.name || 'Unassigned',
      <span key="st">{item.lifecycle_status.toUpperCase()}{item.lifecycle_status === 'offered' && item.offer_approval_status ? <><br/><small>Offer: {item.offer_approval_status.toUpperCase()}</small></> : null}</span>,
      formatDate(item.start_date),
      formatDate(item.end_date),
      <div key="docs" style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap', alignItems: 'center' }}>
        <button type="button" className="panel-link" onClick={() => setDocModal({ id: item.id, title: `${item.student?.name || 'Student'} — ${item.role_title} documents` })}>View docs</button>
        {item.lifecycle_status === 'offered' && item.offer_approval_status === 'pending' && <>
          <button type="button" className="portal-button primary" disabled={reviewOfferMutation.isPending} onClick={() => reviewOfferMutation.mutate({ id: item.id, action: 'approve' })}>{reviewOfferMutation.isPending ? <><Loader2 size={14} className="spin-icon"/> Saving…</> : 'Approve offer'}</button>
          <button type="button" className="portal-button secondary" disabled={reviewOfferMutation.isPending} onClick={() => handleRejectOffer(item.id)}>Reject</button>
        </>}
      </div>,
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
    <PageIntro eyebrow="ADMIN WORKSPACE" title="All internships" description="Monitor student stages (Applied, Offered / Joined, Completed) and review uploaded documents."/>
    <div className="portal-metrics">
      <MetricCard icon={BriefcaseBusiness} label="All active" detail="Total non-deleted records" value={allItems.length}/>
      <MetricCard icon={ClipboardCheck} label="Applied" detail="Awaiting offer" value={appliedCount}/>
      <MetricCard icon={Users} label="Offered / Joined" detail="Active placements" value={offeredJoinedCount}/>
      <MetricCard icon={Building2} label="Completed" detail="Finished internships" value={completedCount}/>
    </div>
    <Panel title="Student internship stages" subtitle="Filter by stage and inspect uploaded offer or completion PDFs.">
      <div className="form-actions" style={{ marginBottom: '1rem' }}>
        <button type="button" className={`portal-button ${stageTab === 'all' ? 'primary' : 'secondary'}`} onClick={() => setStageTab('all')}>All ({allItems.length})</button>
        <button type="button" className={`portal-button ${stageTab === 'applied' ? 'primary' : 'secondary'}`} onClick={() => setStageTab('applied')}>Applied ({appliedCount})</button>
        <button type="button" className={`portal-button ${stageTab === 'offered_joined' ? 'primary' : 'secondary'}`} onClick={() => setStageTab('offered_joined')}>Offered / Joined ({offeredJoinedCount})</button>
        <button type="button" className={`portal-button ${stageTab === 'completed' ? 'primary' : 'secondary'}`} onClick={() => setStageTab('completed')}>Completed ({completedCount})</button>
      </div>
      <DataExplorer available={!isLoading} loading={isLoading} rows={rows} searchLabel="Search students, roll numbers, companies, roles, or mentors" statusOptions={['draft', 'applied', 'offered', 'joined', 'completed', 'cancelled']} headings={['Student', 'Company', 'Role', 'Mentor', 'Status', 'Start date', 'End date', 'Documents']} emptyTitle="No internship records" emptyDescription="No student internships match this stage."/>
    </Panel>
    <InternshipDocumentsModal internshipId={docModal?.id ?? null} title={docModal?.title} onClose={() => setDocModal(null)}/>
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
          <button type="submit" className="portal-button primary" disabled={grantMutation.isPending}>{grantMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Granting…</> : 'Grant extension'}</button>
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
      <DataExplorer available={!isLoading} loading={isLoading} rows={rows} searchLabel="Search companies" statusOptions={['active', 'inactive']} headings={['Company', 'Website', 'Location', 'Status', 'Action']} emptyTitle="No companies found" emptyDescription="Add an approved company to get started."/>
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
    {isLoading ? <Panel title="Loading company…"><LoadingSpinner label="Fetching company details…"/><SkeletonBlock lines={4}/></Panel> : !company ? <BlankState title="Company not found" description="Select a company from the directory."/> : (
      <Panel title="Company information" subtitle="Details from the approved company directory.">
        <DetailRow label="Company name" value={company.name}/>
        <DetailRow label="Website" value={company.website || '—'}/>
        <DetailRow label="Location" value={company.location || '—'}/>
        <DetailRow label="Description" value={company.description || '—'}/>
        <DetailRow label="Contact details" value={company.contact_details || '—'}/>
        <DetailRow label="Status" value={company.is_active ? 'Active' : 'Inactive'}/>
        <div className="form-actions">
          <button type="button" className="portal-button secondary" disabled={toggleMutation.isPending} onClick={() => toggleMutation.mutate(!company.is_active)}>
            {toggleMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Updating…</> : company.is_active ? 'Deactivate company' : 'Activate company'}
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

  const { data: existing, isLoading: loadingExisting } = useQuery({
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
      {edit && loadingExisting ? (
        <Panel title="Loading company…"><LoadingSpinner label="Fetching company details…"/><SkeletonBlock lines={4}/></Panel>
      ) : (
        <Panel title="Company details" subtitle="Information students see when registering internships.">
          <form className="portal-form" onSubmit={submit}>
            <Field label="Company name"><TextField placeholder="Enter company name" value={name} onChange={e => setDraft(d => ({ ...d, name: e.target.value }))} required/></Field>
            <Field label="Website"><TextField placeholder="https://example.com" type="url" value={website} onChange={e => setDraft(d => ({ ...d, website: e.target.value }))}/></Field>
            <Field label="Location"><TextField placeholder="City or region" value={location} onChange={e => setDraft(d => ({ ...d, location: e.target.value }))}/></Field>
            <Field label="Description" wide><TextAreaField placeholder="A short description of the company." value={description} onChange={e => setDraft(d => ({ ...d, description: e.target.value }))}/></Field>
            <div className="form-actions">
              <SecondaryLink to={`${base}/companies`}>Cancel</SecondaryLink>
              <button type="submit" className="portal-button primary" disabled={saveMutation.isPending}>{saveMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Saving…</> : 'Save company'}</button>
            </div>
          </form>
        </Panel>
      )}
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
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Users" description="Find and manage the people in your internship program." action={<PrimaryLink to={`${base}/users/new`}><Plus size={16}/> Add user</PrimaryLink>}/>
    <Panel title="User directory" subtitle="Students, mentors, and administrators.">
      <DataExplorer available={!isLoading} loading={isLoading} rows={rows} searchLabel="Search users" statusOptions={['student', 'mentor', 'admin']} headings={['Name', 'Email', 'Role', 'Status', 'Action']} emptyTitle="No users found" emptyDescription="User accounts will appear here."/>
    </Panel>
  </>
}

export function UserForm() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<'student' | 'mentor' | 'admin'>('student')
  const [rollNumber, setRollNumber] = useState('')
  const [department, setDepartment] = useState('')

  const createMutation = useMutation({
    mutationFn: async () => {
      await api.post('/admin/users', {
        name: name.trim(),
        email: email.trim(),
        role,
        roll_number: role === 'student' && rollNumber.trim() ? rollNumber.trim() : undefined,
        department: department.trim() || undefined,
      })
    },
    onSuccess: async () => {
      toast.success('User created successfully.')
      await queryClient.invalidateQueries({ queryKey: ['admin-users'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
      navigate(`${base}/users`, { replace: true })
    },
    onError: err => toast.error(getApiError(err, 'Failed to create user.')),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim() || !email.trim()) {
      toast.error('Name and valid email are required.')
      return
    }
    createMutation.mutate()
  }

  return <>
    <Link className="portal-back" to={`${base}/users`}><ArrowLeft size={16}/> Back to users</Link>
    <PageIntro eyebrow="USER MANAGEMENT" title="Add a user" description="Create a new student, mentor, or administrator account."/>
    <div className="form-layout">
      <Panel title="Account details" subtitle="Users can sign in using Google Sign-In with their registered email.">
        <form className="portal-form" onSubmit={submit}>
          <Field label="Full name"><TextField placeholder="Enter full name" value={name} onChange={e => setName(e.target.value)} required/></Field>
          <Field label="Email address"><TextField type="email" placeholder="user@interntrack.edu" value={email} onChange={e => setEmail(e.target.value)} required/></Field>
          <Field label="Role">
            <select className="portal-input" value={role} onChange={e => setRole(e.target.value as 'student' | 'mentor' | 'admin')}>
              <option value="student">Student</option>
              <option value="mentor">Mentor</option>
              <option value="admin">Admin</option>
            </select>
          </Field>
          {role === 'student' && <Field label="Roll number"><TextField placeholder="e.g. 7376232IT101" value={rollNumber} onChange={e => setRollNumber(e.target.value)}/></Field>}
          <Field label="Department"><TextField placeholder="e.g. Information Technology" value={department} onChange={e => setDepartment(e.target.value)}/></Field>
          <div className="form-actions">
            <SecondaryLink to={`${base}/users`}>Cancel</SecondaryLink>
            <button type="submit" className="portal-button primary" disabled={createMutation.isPending}>{createMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Creating…</> : 'Create user'}</button>
          </div>
        </form>
      </Panel>
      <aside className="form-aside"><div className="tip-icon"><Users size={19}/></div><h3>Role-based access</h3><p>Students, mentors, and administrators receive workspace permissions matching their assigned role.</p></aside>
    </div>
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
    {isLoading ? <Panel title="Loading user…"><LoadingSpinner label="Fetching user details…"/><SkeletonBlock lines={4}/></Panel> : !user ? <BlankState title="User not found" description="Select a user from the directory."/> : (
      <Panel title="Account information" subtitle="Authorized administrator view.">
        <DetailRow label="Name" value={user.name}/>
        <DetailRow label="Email" value={user.email}/>
        <DetailRow label="Role" value={user.role.toUpperCase()}/>
        <DetailRow label="Department" value={user.department || '—'}/>
        <DetailRow label="Roll number" value={user.roll_number || '—'}/>
        <DetailRow label="Account status" value={user.is_active ? 'Active' : 'Inactive'}/>
        <div className="form-actions">
          <button type="button" className="portal-button secondary" disabled={toggleMutation.isPending} onClick={() => toggleMutation.mutate(!user.is_active)}>
            {toggleMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Updating…</> : user.is_active ? 'Deactivate account' : 'Activate account'}
          </button>
        </div>
      </Panel>
    )}
  </>
}

export function AdminAssignments() {
  const queryClient = useQueryClient()
  const [mentorId, setMentorId] = useState('')
  const [selectedInternshipId, setSelectedInternshipId] = useState('')
  const [offeredMentors, setOfferedMentors] = useState<Record<number, string>>({})

  const { data: mentorsData } = useQuery({
    queryKey: ['admin-users', 'mentor'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?role=mentor&is_active=true&page_size=50')).data.data,
  })
  const { data: mappingsData } = useQuery({
    queryKey: ['admin-mentor-mappings'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<MentorMapping>>>('/admin/mentor-mappings?page_size=50')).data.data,
  })
  const { data: offeredUnassigned, isLoading: loadingOffered } = useQuery({
    queryKey: ['admin-offered-unassigned'],
    queryFn: async () => (await api.get<ApiEnvelope<Internship[]>>('/admin/mentor-mappings/unassigned-offered')).data.data,
  })

  const assignMutation = useMutation({
    mutationFn: async (payload: { mentor_id: number; student_id: number; internship_id?: number }) => {
      await api.post('/admin/mentor-mappings', payload)
    },
    onSuccess: async () => {
      toast.success('Mentor assigned to internship.')
      setMentorId('')
      setSelectedInternshipId('')
      await queryClient.invalidateQueries({ queryKey: ['admin-mentor-mappings'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-offered-unassigned'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-internships'] })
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
      await queryClient.invalidateQueries({ queryKey: ['admin-offered-unassigned'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-internships'] })
      await queryClient.invalidateQueries({ queryKey: ['admin-dashboard'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to remove assignment.')),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    const target = (offeredUnassigned || []).find(item => String(item.id) === selectedInternshipId)
    if (!mentorId || !target) { toast.error('Select both a mentor and an offered internship.'); return }
    assignMutation.mutate({ mentor_id: Number(mentorId), student_id: target.student_id, internship_id: target.id })
  }

  const mentors = mentorsData?.items || []
  const offeredRows: ExplorerRow[] = (offeredUnassigned || []).map(item => ({
    id: String(item.id),
    searchText: `${item.student?.name || ''} ${item.student?.roll_number || ''} ${item.company?.name || ''} ${item.role_title}`,
    cells: [
      item.student?.name || `Student #${item.student_id}`,
      item.student?.roll_number || '—',
      item.company?.name || `Company #${item.company_id}`,
      item.role_title,
      formatDate(item.offered_at || item.updated_at),
      <div key="assign" style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
        <select className="portal-input" value={offeredMentors[item.id] || ''} onChange={e => setOfferedMentors(prev => ({ ...prev, [item.id]: e.target.value }))}>
          <option value="">Select mentor</option>
          {mentors.map(m => <option key={m.id} value={String(m.id)}>{m.name}</option>)}
        </select>
        <button type="button" className="portal-button primary" disabled={!offeredMentors[item.id] || assignMutation.isPending} onClick={() => assignMutation.mutate({ mentor_id: Number(offeredMentors[item.id]), student_id: item.student_id, internship_id: item.id })}>
          {assignMutation.isPending ? <><Loader2 size={14} className="spin-icon"/> Assigning…</> : 'Assign'}
        </button>
      </div>,
    ],
  }))

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Mentor assignments" description="Connect students with the mentors supporting each approved internship offer."/>
    <Panel title="Offered internships needing a mentor" subtitle="Approved offer internships (including new company offers for existing students) awaiting a mentor assignment." className="portal-single-panel">
      <DataExplorer available={!loadingOffered} loading={loadingOffered} rows={offeredRows} searchLabel="Search offered internships" headings={['Student', 'Roll number', 'Company', 'Role', 'Offered date', 'Assign mentor']} emptyTitle="All offered internships have mentors" emptyDescription="Internships with approved offers awaiting a mentor will appear here."/>
    </Panel>
    <div className="assignment-grid" style={{ marginTop: '1.5rem' }}>
      <Panel title="Create an assignment" subtitle="Choose a mentor and an offered internship.">
        <form className="portal-form single" onSubmit={submit}>
          <Field label="Mentor">
            <select className="portal-input" value={mentorId} onChange={e => setMentorId(e.target.value)}>
              <option value="">Select a mentor</option>
              {mentors.map(m => <option key={m.id} value={String(m.id)}>{m.name} ({m.email})</option>)}
            </select>
          </Field>
          <Field label="Student internship (approved offer)">
            <select className="portal-input" value={selectedInternshipId} onChange={e => setSelectedInternshipId(e.target.value)}>
              <option value="">Select an offered internship</option>
              {(offeredUnassigned || []).map(item => (
                <option key={item.id} value={String(item.id)}>
                  {item.student?.name || `Student #${item.student_id}`} — {item.company?.name || `Company #${item.company_id}`} ({item.role_title})
                </option>
              ))}
            </select>
          </Field>
          <button type="submit" className="portal-button primary" disabled={assignMutation.isPending}>{assignMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Assigning…</> : 'Assign mentor'}</button>
        </form>
      </Panel>
      <Panel title="Existing assignments" subtitle="Active student and mentor mappings.">
        {mappingsData?.items?.length ? (
          <div>{mappingsData.items.map(m => (
            <div key={m.id} className="detail-row">
              <span>{m.student?.name || `Student #${m.student_id}`} → <strong>{m.mentor?.name || `Mentor #${m.mentor_id}`}</strong></span>
              <button type="button" className="panel-link" disabled={deleteMutation.isPending} onClick={() => deleteMutation.mutate(m.id)}>{deleteMutation.isPending ? <Loader2 size={14} className="spin-icon"/> : null} Remove</button>
            </div>
          ))}</div>
        ) : (
          <BlankState icon={Users} title="No active assignments" description="Create an assignment on the left."/>
        )}
      </Panel>
    </div>
  </>
}

export function AdminTemporaryMentors() {
  const queryClient = useQueryClient()
  const [studentId, setStudentId] = useState('')
  const [tempMentorId, setTempMentorId] = useState('')
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')
  const [reason, setReason] = useState('')

  const [reviewMentors, setReviewMentors] = useState<Record<number, string>>({})
  const [reviewRemarks, setReviewRemarks] = useState<Record<number, string>>({})

  const { data: mentorsData } = useQuery({
    queryKey: ['admin-users', 'mentor'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?role=mentor&is_active=true&page_size=50')).data.data,
  })
  const { data: studentsData } = useQuery({
    queryKey: ['admin-users', 'student'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/admin/users?role=student&is_active=true&page_size=50')).data.data,
  })
  const { data: requests, isLoading } = useQuery({
    queryKey: ['admin-temporary-mentors'],
    queryFn: async () => (await api.get<ApiEnvelope<TemporaryMentorRequest[]>>('/admin/temporary-mentor-requests')).data.data,
  })

  const directMutation = useMutation({
    mutationFn: async () => {
      await api.post('/admin/temporary-mentor-requests', {
        student_id: Number(studentId),
        temporary_mentor_id: Number(tempMentorId),
        start_date: startDate,
        end_date: endDate,
        reason: reason.trim(),
      })
    },
    onSuccess: async () => {
      toast.success('Temporary mentor assigned.')
      setStudentId('')
      setTempMentorId('')
      setStartDate('')
      setEndDate('')
      setReason('')
      await queryClient.invalidateQueries({ queryKey: ['admin-temporary-mentors'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to assign temporary mentor.')),
  })

  const reviewMutation = useMutation({
    mutationFn: async ({ id, action, temporary_mentor_id, remark }: { id: number; action: 'approve' | 'reject'; temporary_mentor_id?: number; remark?: string }) => {
      await api.post(`/admin/temporary-mentor-requests/${id}/review`, { action, temporary_mentor_id, remark })
    },
    onSuccess: async () => {
      toast.success('Temporary mentor request reviewed.')
      await queryClient.invalidateQueries({ queryKey: ['admin-temporary-mentors'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to review request.')),
  })

  const revokeMutation = useMutation({
    mutationFn: async (id: number) => {
      await api.delete(`/admin/temporary-mentor-requests/${id}`)
    },
    onSuccess: async () => {
      toast.success('Temporary mentor assignment revoked.')
      await queryClient.invalidateQueries({ queryKey: ['admin-temporary-mentors'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to revoke assignment.')),
  })

  function submitDirect(e: FormEvent) {
    e.preventDefault()
    if (!studentId || !tempMentorId || !startDate || !endDate || !reason.trim()) {
      toast.error('Select student, temporary mentor, dates, and enter a reason.')
      return
    }
    directMutation.mutate()
  }

  const mentors = mentorsData?.items || []
  const pendingRequests = (requests || []).filter(r => r.request_status === 'pending')
  const allRows: ExplorerRow[] = (requests || []).map(r => ({
    id: String(r.id),
    status: r.request_status,
    searchText: `${r.student?.name || ''} ${r.requesting_mentor?.name || ''} ${r.temporary_mentor?.name || ''} ${r.reason}`,
    cells: [
      r.student?.name || `Student #${r.student_id}`,
      r.requesting_mentor?.name || 'Admin direct',
      r.temporary_mentor?.name || '—',
      `${formatDate(r.start_date)} → ${formatDate(r.end_date)}`,
      r.request_status.toUpperCase(),
      r.reason,
      <button key="rev" type="button" className="panel-link" disabled={revokeMutation.isPending} onClick={() => revokeMutation.mutate(r.id)}>{revokeMutation.isPending ? <Loader2 size={14} className="spin-icon"/> : null} Revoke</button>,
    ],
  }))

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Temporary mentor assignments" description="Review mentor coverage requests or directly allocate a temporary mentor in any case."/>
    <div className="assignment-grid">
      <Panel title="Direct temporary mentor allocation" subtitle="Assign temporary mentor coverage directly for any student.">
        <form className="portal-form single" onSubmit={submitDirect}>
          <Field label="Student">
            <select className="portal-input" value={studentId} onChange={e => setStudentId(e.target.value)}>
              <option value="">Select a student</option>
              {(studentsData?.items || []).map(s => <option key={s.id} value={String(s.id)}>{s.name} ({s.roll_number || s.email})</option>)}
            </select>
          </Field>
          <Field label="Temporary mentor">
            <select className="portal-input" value={tempMentorId} onChange={e => setTempMentorId(e.target.value)}>
              <option value="">Select a temporary mentor</option>
              {mentors.map(m => <option key={m.id} value={String(m.id)}>{m.name} ({m.email})</option>)}
            </select>
          </Field>
          <Field label="Start date"><TextField type="date" value={startDate} onChange={e => setStartDate(e.target.value)} required/></Field>
          <Field label="End date"><TextField type="date" value={endDate} onChange={e => setEndDate(e.target.value)} required/></Field>
          <Field label="Reason"><TextAreaField placeholder="Reason for temporary assignment" value={reason} onChange={e => setReason(e.target.value)} required/></Field>
          <button type="submit" className="portal-button primary" disabled={directMutation.isPending}>{directMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Assigning…</> : 'Allocate temporary mentor'}</button>
        </form>
      </Panel>
      <Panel title="Pending mentor requests" subtitle="Requests sent by assigned mentors awaiting your review.">
        {pendingRequests.length ? (
          <div style={{ display: 'grid', gap: '1rem' }}>
            {pendingRequests.map(req => (
              <div key={req.id} style={{ padding: '0.75rem', border: '1px solid #e2e8f0', borderRadius: '8px' }}>
                <DetailRow label="Student" value={req.student?.name || `Student #${req.student_id}`}/>
                <DetailRow label="Requested by" value={req.requesting_mentor?.name || `Mentor #${req.requesting_mentor_id}`}/>
                <DetailRow label="Dates" value={`${formatDate(req.start_date)} → ${formatDate(req.end_date)}`}/>
                <DetailRow label="Reason" value={req.reason}/>
                <div style={{ display: 'grid', gap: '0.5rem', marginTop: '0.5rem' }}>
                  <select className="portal-input" value={reviewMentors[req.id] || ''} onChange={e => setReviewMentors(prev => ({ ...prev, [req.id]: e.target.value }))}>
                    <option value="">Select temporary mentor to allocate</option>
                    {mentors.filter(m => m.id !== req.requesting_mentor_id).map(m => <option key={m.id} value={String(m.id)}>{m.name}</option>)}
                  </select>
                  <TextField placeholder="Remark (required if rejecting)" value={reviewRemarks[req.id] || ''} onChange={e => setReviewRemarks(prev => ({ ...prev, [req.id]: e.target.value }))}/>
                  <div className="form-actions">
                    <button type="button" className="portal-button secondary" disabled={reviewMutation.isPending} onClick={() => reviewMutation.mutate({ id: req.id, action: 'reject', remark: reviewRemarks[req.id] })}>Reject</button>
                    <button type="button" className="portal-button primary" disabled={!reviewMentors[req.id] || reviewMutation.isPending} onClick={() => reviewMutation.mutate({ id: req.id, action: 'approve', temporary_mentor_id: Number(reviewMentors[req.id]), remark: reviewRemarks[req.id] })}>{reviewMutation.isPending ? <><Loader2 size={14} className="spin-icon"/> Saving…</> : 'Approve & Allocate'}</button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <BlankState icon={Users} title="No pending requests" description="Temporary mentor requests from mentors will appear here."/>
        )}
      </Panel>
    </div>
    <Panel title="All temporary mentor allocations" subtitle="Active and historical temporary assignments." className="portal-single-panel" >
      <DataExplorer available={!isLoading} loading={isLoading} rows={allRows} searchLabel="Search temporary assignments" statusOptions={['pending', 'approved', 'rejected']} headings={['Student', 'Requested by', 'Temporary mentor', 'Dates', 'Status', 'Reason', 'Action']} emptyTitle="No temporary assignments" emptyDescription="Temporary mentor allocations will appear here."/>
    </Panel>
  </>
}

export function AdminReports() {
  const [exporting, setExporting] = useState(false)
  const { data, isLoading } = useQuery({
    queryKey: ['admin-reports'],
    queryFn: async () => (await api.get<ApiEnvelope<AdminReportsData>>('/admin/reports')).data.data,
  })

  async function exportCSV() {
    setExporting(true)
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
    } finally {
      setExporting(false)
    }
  }

  return <>
    <PageIntro eyebrow="ADMIN WORKSPACE" title="Reports" description="Program-wide internship analytics and exports." action={<button type="button" className="portal-button secondary" disabled={exporting} onClick={() => void exportCSV()}>{exporting ? <><Loader2 size={16} className="spin-icon"/> Exporting…</> : <><Download size={16}/> Export CSV</>}</button>}/>
    {isLoading ? <DashboardSkeleton/> : <div className="report-grid">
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
    </div>}
  </>
}
