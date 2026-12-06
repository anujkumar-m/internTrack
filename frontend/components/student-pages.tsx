import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, ArrowRight, BriefcaseBusiness, CalendarDays, CheckCircle2, CircleDashed, Clock3, Download, FileCheck2, FileText, GraduationCap, ListChecks, Loader2, MessageSquareText, Plus, Send, UploadCloud } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { api, formatDate, type ApiEnvelope, type Internship, type InternshipDocument, type LifecycleStatus, type Paginated, type StudentDashboardData, type WeeklyLog } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'
import { LifecycleActions, type LifecycleAction, type TransitionDetails } from './lifecycle-actions'
import { DataExplorer, type ExplorerRow } from './data-explorer'
import { BlankState, DashboardSkeleton, DetailRow, LoadingSpinner, MetricCard, PageIntro, Panel, PanelLink, PrimaryLink, SecondaryLink, SkeletonBlock } from './portal-parts'

const base = '/app/student'

function calculateRequiredWeeks(startDate?: string, endDate?: string): number {
  if (!startDate || !endDate) return 1
  const start = new Date(startDate.slice(0, 10) + 'T00:00:00Z').getTime()
  const end = new Date(endDate.slice(0, 10) + 'T00:00:00Z').getTime()
  if (Number.isNaN(start) || Number.isNaN(end) || end < start) return 1
  const days = Math.floor((end - start) / 86400000) + 1
  return Math.max(1, Math.ceil(days / 7))
}

function buildAllowedActions(status: LifecycleStatus, canJoin: boolean, canComplete: boolean): LifecycleAction[] {
  const actions: LifecycleAction[] = []
  if (status === 'draft') {
    actions.push({ id: 'apply', label: 'Mark as applied', description: 'Record that you have submitted your application.' })
  }
  if (status === 'applied') {
    actions.push({ id: 'offer', label: 'Record offer', description: 'Record that you have received an internship offer.', date: { label: 'Offer date', required: true }, document: { label: 'Offer letter (PDF only)', required: true, acceptedTypes: '.pdf', hint: 'Naming format: <RollNo>-ITO-<DD/MM/YYYY>.pdf (e.g. 7376232IT101-ITO-12/04/2026)' } })
  }
  if (status === 'offered' && canJoin) {
    actions.push({ id: 'join', label: 'Join internship', description: 'Confirm your joining date and attach your offer letter.', date: { label: 'Joining date', required: true }, document: { label: 'Offer letter (PDF only)', required: true, acceptedTypes: '.pdf', hint: 'Naming format: <RollNo>-ITO-<DD/MM/YYYY>.pdf (e.g. 7376232IT101-ITO-12/04/2026)' } })
  }
  if (status === 'joined' && canComplete) {
    actions.push({ id: 'complete', label: 'Complete internship', description: 'Confirm completion date and attach your completion certificate.', date: { label: 'Completion date', required: true }, document: { label: 'Completion certificate (PDF only)', required: true, acceptedTypes: '.pdf', hint: 'Naming format: <RollNo>-ITC-<DD/MM/YYYY>.pdf (e.g. 7376232IT101-ITC-12/04/2026)' } })
  }
  if (status === 'draft' || status === 'applied' || status === 'offered' || status === 'joined') {
    actions.push({ id: 'cancel', label: 'Cancel internship', description: 'Provide a reason for cancelling this internship.', reason: { label: 'Cancellation reason', required: true } })
  }
  return actions
}

export function StudentDashboard() {
  const { data, isLoading } = useQuery({
    queryKey: ['student-dashboard'],
    queryFn: async () => (await api.get<ApiEnvelope<StudentDashboardData>>('/student/dashboard')).data.data,
  })

  const statusMap = new Map((data?.status_breakdown || []).map(item => [item.lifecycle_status, item.count]))

  return <>
    <PageIntro eyebrow="YOUR WORKSPACE" title="Your journey, all in one place." description="Keep track of your internships, progress, and the milestones ahead." action={<PrimaryLink to={`${base}/internships/new`}><Plus size={16}/> Add internship</PrimaryLink>}/>
    {isLoading ? <DashboardSkeleton/> : <>
    <div className="portal-metrics">
      <MetricCard icon={BriefcaseBusiness} label="Total internships" detail="All your opportunities" value={data?.total_internships ?? '—'}/>
      <MetricCard icon={Send} label="In progress" detail="Applied, offered or joined" value={data?.in_progress ?? '—'}/>
      <MetricCard icon={CheckCircle2} label="Completed" detail="Finished experiences" value={data?.completed ?? '—'}/>
      <MetricCard icon={ListChecks} label="Pending logs" detail="Submitted & awaiting review" value={data?.pending_logs ?? '—'}/>
    </div>
    <Panel className="portal-single-panel" title="Internships by status" subtitle="See where each opportunity stands.">
      <div className="admin-status-row">
        {(['draft', 'applied', 'offered', 'joined', 'completed'] as const).map(status => (
          <div key={status}><span>{status[0].toUpperCase() + status.slice(1)}</span><strong>{statusMap.get(status) ?? 0}</strong></div>
        ))}
      </div>
    </Panel>
    <div className="dashboard-grid">
      <Panel title="Your internship activity" subtitle="A little progress adds up." action={<PanelLink to={`${base}/internships`}>View internships</PanelLink>}>
        {data?.recent_internships?.length ? (
          <div>{data.recent_internships.map(item => (
            <DetailRow key={item.id} label={`${item.company?.name || 'Company'} · ${item.role_title}`} value={item.lifecycle_status.toUpperCase()}/>
          ))}</div>
        ) : (
          <BlankState icon={BriefcaseBusiness} title="No internships yet" description="Add your first internship to start tracking your progress."/>
        )}
      </Panel>
      <Panel title="Upcoming dates" subtitle="Keep your next steps in sight." action={<CalendarDays size={18} className="panel-head-icon"/>}>
        {data?.recent_internships?.length ? (
          <div>{data.recent_internships.map(item => (
            <DetailRow key={item.id} label={item.role_title} value={`${formatDate(item.start_date)} → ${formatDate(item.end_date)}`}/>
          ))}</div>
        ) : (
          <BlankState icon={CalendarDays} title="No dates to show yet" description="Upcoming internship dates will appear when you add an internship."/>
        )}
      </Panel>
    </div>
    <div className="dashboard-grid bottom-grid">
      <Panel title="Weekly progress" subtitle="A space to reflect on what you’re learning." action={<PanelLink to={`${base}/logs`}>View logs</PanelLink>}>
        <div className="small-empty"><span><ListChecks size={19}/></span><div><strong>Keep your mentor in the loop</strong><p>{data?.pending_logs ? `You have ${data.pending_logs} log(s) awaiting review.` : 'Submit weekly logs once an internship is joined.'}</p></div></div>
      </Panel>
      <Panel title="Mentor feedback" subtitle="Guidance for the journey ahead." action={<MessageSquareText size={18} className="panel-head-icon"/>}>
        {data?.recent_feedback?.length ? (
          <div>{data.recent_feedback.map(log => (
            <DetailRow key={log.id} label={`Week ${log.week_no} (${log.review_status})`} value={log.review_remark || 'Reviewed'}/>
          ))}</div>
        ) : (
          <div className="small-empty"><span><MessageSquareText size={19}/></span><div><strong>Feedback, all in one place</strong><p>Review remarks will appear here when available.</p></div></div>
        )}
      </Panel>
    </div>
    <div className="journey-strip"><div><span className="journey-icon"><GraduationCap size={21}/></span><div><strong>Every experience is a step forward.</strong><p>Your internship journey starts with one opportunity.</p></div></div><Link to={`${base}/internships`}>Explore internships <ArrowRight size={16}/></Link></div>
    </>}
  </>
}

export function StudentInternships() {
  const { data, isLoading } = useQuery({
    queryKey: ['student-internships'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>('/internships/mine?page_size=50')).data.data,
  })

  const rows: ExplorerRow[] = (data?.items || []).map(item => ({
    id: String(item.id),
    status: item.lifecycle_status,
    searchText: `${item.company?.name || ''} ${item.role_title} ${item.mentor?.name || ''}`,
    cells: [
      <span key="role"><strong>{item.company?.name || `Company #${item.company_id}`}</strong><br/><small>{item.role_title}</small></span>,
      item.lifecycle_status.toUpperCase(),
      item.mentor?.name || 'Not assigned',
      formatDate(item.start_date),
      formatDate(item.end_date),
      formatDate(item.updated_at),
      <Link key="act" className="panel-link" to={`${base}/internships/details?id=${item.id}`}>Details <ArrowRight size={14}/></Link>,
    ],
  }))

  return <>
    <PageIntro eyebrow="STUDENT WORKSPACE" title="My internships" description="A home for every opportunity, from application to completion." action={<PrimaryLink to={`${base}/internships/new`}><Plus size={16}/> Add internship</PrimaryLink>}/>
    <Panel title="All internships" subtitle="Your active internship records.">
      <DataExplorer searchLabel="Search by company, role, or mentor" available={!isLoading} loading={isLoading} rows={rows} statusOptions={['draft', 'applied', 'offered', 'joined', 'completed', 'cancelled']} headings={['Company & role', 'Status', 'Mentor', 'Start date', 'End date', 'Last updated', 'Action']} emptyTitle="No internships yet" emptyDescription="Create your first internship record using the button above."/>
    </Panel>
  </>
}

export function InternshipDetails() {
  const [params] = useSearchParams()
  const id = params.get('id') || ''
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const { data: internship, isLoading } = useQuery({
    queryKey: ['internship', id],
    enabled: !!id,
    queryFn: async () => (await api.get<ApiEnvelope<Internship>>(`/internships/${id}`)).data.data,
  })

  const { data: documents } = useQuery({
    queryKey: ['internship-documents', id],
    enabled: !!id,
    queryFn: async () => (await api.get<ApiEnvelope<InternshipDocument[]>>(`/internships/${id}/documents`)).data.data,
  })

  const { data: logs } = useQuery({
    queryKey: ['internship-logs', id],
    enabled: !!id,
    queryFn: async () => (await api.get<ApiEnvelope<WeeklyLog[]>>(`/internships/${id}/logs`)).data.data,
  })

  const deleteMutation = useMutation({
    mutationFn: async () => {
      await api.delete(`/internships/${id}`)
    },
    onSuccess: async () => {
      toast.success('Draft internship deleted.')
      await queryClient.invalidateQueries({ queryKey: ['student-internships'] })
      await queryClient.invalidateQueries({ queryKey: ['student-dashboard'] })
      navigate(`${base}/internships`, { replace: true })
    },
    onError: err => toast.error(getApiError(err, 'Unable to delete internship.')),
  })

  async function handleTransition(action: LifecycleAction['id'], details: TransitionDetails) {
    if (details.document) {
      const form = new FormData()
      form.append('action', action)
      if (details.date) form.append('date', details.date)
      if (details.reason) form.append('reason', details.reason)
      form.append('document', details.document)
      await api.post(`/internships/${id}/transition`, form, { headers: { 'Content-Type': 'multipart/form-data' } })
    } else {
      await api.post(`/internships/${id}/transition`, { action, date: details.date, reason: details.reason })
    }
    toast.success(`Internship updated (${action}).`)
    await queryClient.invalidateQueries({ queryKey: ['internship', id] })
    await queryClient.invalidateQueries({ queryKey: ['internship-documents', id] })
    await queryClient.invalidateQueries({ queryKey: ['student-internships'] })
    await queryClient.invalidateQueries({ queryKey: ['student-dashboard'] })
  }

  const steps: LifecycleStatus[] = ['draft', 'applied', 'offered', 'joined', 'completed']
  const currentIdx = internship ? steps.indexOf(internship.lifecycle_status) : -1
  const offerDoc = documents?.find(d => d.document_type === 'offer')
  const completionDoc = documents?.find(d => d.document_type === 'completion')

  const requiredWeeks = internship ? calculateRequiredWeeks(internship.start_date, internship.end_date) : 1
  const approvedWeeksSet = new Set((logs || []).filter(l => l.review_status === 'approved').map(l => l.week_no))
  let approvedWeeks = 0
  for (let w = 1; w <= requiredWeeks; w++) {
    if (approvedWeeksSet.has(w)) approvedWeeks++
  }
  const allWeeksApproved = approvedWeeks >= requiredWeeks

  async function openInternshipDoc(doc: InternshipDocument, download: boolean) {
    try {
      const res = await api.get<Blob>(`/internships/${id}/documents/${doc.id}`, { responseType: 'blob' })
      const blob = new Blob([res.data], { type: doc.mime_type || 'application/pdf' })
      const url = window.URL.createObjectURL(blob)
      if (download) {
        const a = document.createElement('a')
        a.href = url
        a.download = doc.original_filename
        a.click()
        window.URL.revokeObjectURL(url)
      } else {
        window.open(url, '_blank', 'noopener,noreferrer')
      }
    } catch (err) {
      toast.error(getApiError(err, 'Unable to open document.'))
    }
  }

  return <>
    <Link className="portal-back" to={`${base}/internships`}><ArrowLeft size={16}/> Back to internships</Link>
    <PageIntro eyebrow="INTERNSHIP DETAILS" title={internship ? internship.role_title : 'Internship overview'} description="The details, documents, and milestones of your experience." action={internship && (internship.lifecycle_status === 'draft' || internship.lifecycle_status === 'applied') ? <div className="form-actions"><SecondaryLink to={`${base}/internships/edit?id=${internship.id}`}>Edit internship</SecondaryLink>{internship.lifecycle_status === 'draft' && <button type="button" className="portal-button secondary" disabled={deleteMutation.isPending} onClick={() => deleteMutation.mutate()}>{deleteMutation.isPending ? <><Loader2 size={14} className="spin-icon"/> Deleting…</> : 'Delete draft'}</button>}</div> : undefined}/>
    {!id ? <BlankState title="No internship selected" description="Select an internship from My internships to view its details."/> : isLoading ? <Panel title="Loading internship…"><LoadingSpinner label="Fetching internship details…"/><SkeletonBlock lines={5}/></Panel> : !internship ? <BlankState title="Internship not found" description="This record could not be loaded."/> : <>
      <Panel title="Internship progress" subtitle={`Current status: ${internship.lifecycle_status.toUpperCase()}`}>
        <div className="timeline">{steps.map((step, index) => (
          <div className="timeline-step" key={step}>
            <span>{index <= currentIdx ? <CheckCircle2 size={20}/> : <CircleDashed size={20}/>}</span>
            <div><strong>{step[0].toUpperCase() + step.slice(1)}</strong><small>{index <= currentIdx ? 'Reached' : 'Pending'}</small></div>
          </div>
        ))}</div>
        {internship.lifecycle_status === 'offered' && internship.offer_approval_status !== 'approved' && (
          <div className="soft-callout" style={{ marginBottom: '1rem' }}>
            <span><Clock3 size={19}/></span>
            <div>
              <strong>{internship.offer_approval_status === 'rejected' ? 'Offer letter rejected by admin' : 'Offer letter awaiting admin approval'}</strong>
              <p>{internship.offer_approval_status === 'rejected'
                ? `${internship.offer_review_remark || 'Please upload a corrected offer letter.'} `
                : 'An administrator must approve your uploaded offer letter before you can proceed to Join internship or be assigned a mentor.'}
                {internship.offer_approval_status === 'rejected' && <Link className="panel-link" to={`${base}/documents?internshipId=${internship.id}`}>Upload corrected offer letter</Link>}
              </p>
            </div>
          </div>
        )}
        {internship.lifecycle_status === 'joined' && !allWeeksApproved && (
          <div className="soft-callout" style={{ marginBottom: '1rem' }}>
            <span><Clock3 size={19}/></span>
            <div>
              <strong>Mentor approval required for all weekly logs ({approvedWeeks} / {requiredWeeks} weeks approved)</strong>
              <p>All {requiredWeeks} weekly log(s) must be submitted and approved by your mentor before Complete internship unlocks. <Link className="panel-link" to={`${base}/logs/new`}>Submit weekly log</Link></p>
            </div>
          </div>
        )}
        <LifecycleActions allowedActions={buildAllowedActions(internship.lifecycle_status, internship.offer_approval_status === 'approved', allWeeksApproved)} onTransition={handleTransition}/>
      </Panel>
      <div className="dashboard-grid details-grid">
        <Panel title="Internship information" subtitle="The essentials, in one place.">
          <DetailRow label="Company" value={internship.company?.name || `Company #${internship.company_id}`}/>
          <DetailRow label="Role" value={internship.role_title}/>
          <DetailRow label="Assigned mentor" value={internship.mentor ? `${internship.mentor.name} (${internship.mentor.email})` : 'Not assigned yet'}/>
          <DetailRow label="Description" value={internship.description || '—'}/>
          <DetailRow label="Start date" value={formatDate(internship.start_date)}/>
          <DetailRow label="End date" value={formatDate(internship.end_date)}/>
          <DetailRow label="Status" value={internship.lifecycle_status.toUpperCase()}/>
          <DetailRow label="Created" value={formatDate(internship.created_at)}/>
          <DetailRow label="Last updated" value={formatDate(internship.updated_at)}/>
        </Panel>
        <Panel title="Documents" subtitle="Important files for this internship.">
          <div className="document-row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
            <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center' }}>
              <span><FileText size={17}/></span>
              <div><strong>Offer letter</strong><p>{offerDoc ? offerDoc.original_filename : 'Not uploaded yet · Format: <RollNo>-ITO-<DD/MM/YYYY>.pdf'}</p></div>
            </div>
            {offerDoc && <div className="form-actions"><button type="button" className="panel-link" onClick={() => void openInternshipDoc(offerDoc, false)}>View PDF</button><button type="button" className="panel-link" onClick={() => void openInternshipDoc(offerDoc, true)}>Download</button></div>}
          </div>
          <div className="document-row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
            <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center' }}>
              <span><FileCheck2 size={17}/></span>
              <div><strong>Completion certificate</strong><p>{completionDoc ? completionDoc.original_filename : 'Not uploaded yet · Format: <RollNo>-ITC-<DD/MM/YYYY>.pdf'}</p></div>
            </div>
            {completionDoc && <div className="form-actions"><button type="button" className="panel-link" onClick={() => void openInternshipDoc(completionDoc, false)}>View PDF</button><button type="button" className="panel-link" onClick={() => void openInternshipDoc(completionDoc, true)}>Download</button></div>}
          </div>
          <PanelLink to={`${base}/documents?internshipId=${internship.id}`}>Manage documents</PanelLink>
        </Panel>
      </div>
    </>}
  </>
}

export function StudentLogs() {
  const { data: internshipsData } = useQuery({
    queryKey: ['student-internships'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>('/internships/mine?page_size=50')).data.data,
  })
  const internships = internshipsData?.items || []
  const [selectedId, setSelectedId] = useState<string>('')
  const activeId = selectedId || (internships.find(i => i.lifecycle_status === 'joined')?.id ? String(internships.find(i => i.lifecycle_status === 'joined')!.id) : internships[0] ? String(internships[0].id) : '')

  const { data: logs, isLoading } = useQuery({
    queryKey: ['internship-logs', activeId],
    enabled: !!activeId,
    queryFn: async () => (await api.get<ApiEnvelope<WeeklyLog[]>>(`/internships/${activeId}/logs`)).data.data,
  })

  const rows: ExplorerRow[] = (logs || []).map(log => ({
    id: String(log.id),
    status: log.review_status,
    searchText: `${log.week_no} ${log.work_summary} ${log.review_remark || ''}`,
    cells: [
      `Week ${log.week_no}`,
      log.work_summary,
      formatDate(log.submitted_at),
      log.review_status.toUpperCase(),
      <span key="fb">{log.review_remark || '—'}{log.review_status === 'rejected' && <> · <Link className="panel-link" to={`${base}/logs/new?resubmitId=${log.id}&internshipId=${activeId}`}>Resubmit</Link></>}</span>,
    ],
  }))

  return <>
    <PageIntro eyebrow="STUDENT WORKSPACE" title="Weekly logs" description="Share your progress each week once your internship is joined." action={<PrimaryLink to={`${base}/logs/new`}><Plus size={16}/> Submit weekly log</PrimaryLink>}/>
    <div className="soft-callout"><span><Clock3 size={19}/></span><div><strong>Progress starts after joining</strong><p>Weekly logs become available when your internship has reached joined status.</p></div></div>
    <Panel title="Your weekly updates" subtitle="Select an internship to view its logs and mentor feedback.">
      {internships.length > 0 && (
        <div className="portal-filters">
          <label className="filter-select">
            <span className="sr-only">Select internship</span>
            <select value={activeId} onChange={e => setSelectedId(e.target.value)}>
              {internships.map(item => <option key={item.id} value={String(item.id)}>{item.company?.name || `Company #${item.company_id}`} — {item.role_title} ({item.lifecycle_status})</option>)}
            </select>
          </label>
        </div>
      )}
      <DataExplorer searchLabel="Search weekly logs" available={!isLoading && !!activeId} loading={isLoading} rows={rows} statusOptions={['submitted', 'approved', 'rejected']} headings={['Week', 'Summary', 'Submitted', 'Status', 'Mentor feedback']} emptyTitle="No weekly logs yet" emptyDescription="Submitted weekly updates and mentor feedback will appear here."/>
    </Panel>
  </>
}

export function StudentDocuments() {
  const [params] = useSearchParams()
  const queryClient = useQueryClient()
  const [downloadingId, setDownloadingId] = useState<number | null>(null)
  const { data: internshipsData, isLoading: loadingInternships } = useQuery({
    queryKey: ['student-internships'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>('/internships/mine?page_size=50')).data.data,
  })
  const internships = internshipsData?.items || []
  const [selectedId, setSelectedId] = useState<string>(params.get('internshipId') || '')
  const activeId = selectedId || (internships[0] ? String(internships[0].id) : '')

  const { data: documents, isLoading: loadingDocs } = useQuery({
    queryKey: ['internship-documents', activeId],
    enabled: !!activeId,
    queryFn: async () => (await api.get<ApiEnvelope<InternshipDocument[]>>(`/internships/${activeId}/documents`)).data.data,
  })

  const uploadMutation = useMutation({
    mutationFn: async ({ type, file }: { type: 'offer' | 'completion'; file: File }) => {
      const form = new FormData()
      form.append('file', file)
      const endpoint = type === 'offer' ? `/internships/${activeId}/offer-document` : `/internships/${activeId}/completion-document`
      await api.post(endpoint, form, { headers: { 'Content-Type': 'multipart/form-data' } })
    },
    onSuccess: async () => {
      toast.success('Document uploaded successfully.')
      await queryClient.invalidateQueries({ queryKey: ['internship-documents', activeId] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to upload document.')),
  })

  async function downloadDoc(doc: InternshipDocument) {
    setDownloadingId(doc.id)
    try {
      const res = await api.get<Blob>(`/internships/${activeId}/documents/${doc.id}`, { responseType: 'blob' })
      const url = window.URL.createObjectURL(res.data)
      const link = document.createElement('a')
      link.href = url
      link.download = doc.original_filename
      link.click()
      window.URL.revokeObjectURL(url)
    } catch (err) {
      toast.error(getApiError(err, 'Failed to download document.'))
    } finally {
      setDownloadingId(null)
    }
  }

  const offerDoc = documents?.find(d => d.document_type === 'offer')
  const completionDoc = documents?.find(d => d.document_type === 'completion')

  return <>
    <PageIntro eyebrow="STUDENT WORKSPACE" title="Documents" description="Upload and manage your offer letters and completion certificates."/>
    {internships.length > 0 && (
      <div className="portal-filters">
        <label className="filter-select">
          <span className="sr-only">Select internship</span>
          <select value={activeId} onChange={e => setSelectedId(e.target.value)}>
            {internships.map(item => <option key={item.id} value={String(item.id)}>{item.company?.name || `Company #${item.company_id}`} — {item.role_title}</option>)}
          </select>
        </label>
      </div>
    )}
    {loadingInternships || (!!activeId && loadingDocs) ? (
      <Panel title="Loading documents…"><LoadingSpinner label="Fetching internship documents…"/><SkeletonBlock lines={4}/></Panel>
    ) : (
      <div className="document-cards">
        {[
          { type: 'offer' as const, title: 'Offer letter', text: 'Your internship offer or joining document.', formatHint: 'File name format: <RollNo>-ITO-<DD-MM-YYYY>.pdf (e.g. 7376232IT101-ITO-12/04/2026)', icon: FileText, existing: offerDoc },
          { type: 'completion' as const, title: 'Completion certificate', text: 'Proof of your completed internship.', formatHint: 'File name format: <RollNo>-ITC-<DD-MM-YYYY>.pdf (e.g. 7376232IT101-ITC-12/04/2026)', icon: FileCheck2, existing: completionDoc },
        ].map(({ type, title, text, formatHint, icon: Icon, existing }) => (
          <Panel key={type} title={title} subtitle={text}>
            <div className="upload-box">
              <Icon size={25}/>
              <strong>{existing ? existing.original_filename : 'No document uploaded'}</strong>
              <p>{existing ? `${Math.round(existing.file_size / 1024)} KB · Uploaded ${formatDate(existing.created_at)}` : 'PDF only, up to 5 MB.'}</p>
              <p><small>{formatHint}</small></p>
              <div className="form-actions">
                <label className="portal-button secondary" style={{ cursor: activeId ? 'pointer' : 'not-allowed' }}>
                  {uploadMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Uploading…</> : <><UploadCloud size={15}/> Upload PDF</>}
                  <input type="file" hidden accept=".pdf" disabled={!activeId || uploadMutation.isPending} onChange={e => { const f = e.target.files?.[0]; if (f) uploadMutation.mutate({ type, file: f }) }}/>
                </label>
                {existing && <button type="button" className="portal-button primary" disabled={downloadingId === existing.id} onClick={() => void downloadDoc(existing)}>{downloadingId === existing.id ? <><Loader2 size={15} className="spin-icon"/> Downloading…</> : <><Download size={15}/> Download</>}</button>}
              </div>
            </div>
          </Panel>
        ))}
      </div>
    )}
  </>
}
