import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, ArrowRight, BriefcaseBusiness, CheckCircle2, ClipboardCheck, Clock3, GraduationCap, Loader2, MessageSquareText, Users } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { api, formatDate, type ApiEnvelope, type BackendUser, type Internship, type MentorDashboardData, type Paginated, type TemporaryMentorRequest, type WeeklyLog } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'
import { ReviewControls } from './review-controls'
import { DataExplorer, type ExplorerRow } from './data-explorer'
import { InternshipDocumentsModal } from './internship-documents-modal'
import { BlankState, DashboardSkeleton, DetailRow, Field, LoadingSpinner, MetricCard, PageIntro, Panel, PanelLink, SkeletonBlock, TextAreaField, TextField } from './portal-parts'

const base = '/app/mentor'

export function MentorDashboard() {
  const { data, isLoading } = useQuery({
    queryKey: ['mentor-dashboard'],
    queryFn: async () => (await api.get<ApiEnvelope<MentorDashboardData>>('/mentor/dashboard')).data.data,
  })

  return <>
    <PageIntro eyebrow="MENTOR WORKSPACE" title="Guidance that goes further." description="Stay close to your students’ progress and support them along the way."/>
    {isLoading ? <DashboardSkeleton/> : <>
    <div className="portal-metrics">
      <MetricCard icon={Users} label="Assigned students" detail="Students you support" value={data?.assigned_students ?? '—'}/>
      <MetricCard icon={BriefcaseBusiness} label="Active internships" detail="Experiences underway" value={data?.active_internships ?? '—'}/>
      <MetricCard icon={CheckCircle2} label="Completed" detail="Finished internships" value={data?.completed_internships ?? '—'}/>
      <MetricCard icon={Clock3} label="Pending reviews" detail="Logs awaiting feedback" value={data?.pending_reviews ?? '—'}/>
    </div>
    <div className="dashboard-grid">
      <Panel title="Pending weekly logs" subtitle="Stay up to date with student progress." action={<PanelLink to={`${base}/logs`}>Review logs</PanelLink>}>
        {data?.pending_logs?.length ? (
          <div>{data.pending_logs.map(log => (
            <DetailRow key={log.id} label={`${log.student?.name || `Student #${log.student_id}`} · Week ${log.week_no}`} value={formatDate(log.submitted_at)}/>
          ))}</div>
        ) : (
          <BlankState icon={ClipboardCheck} title="Nothing to review right now" description="Submitted weekly logs from your assigned students will appear here."/>
        )}
      </Panel>
      <Panel title="Assigned students" subtitle="Your active mentorships." action={<PanelLink to={`${base}/students`}>View students</PanelLink>}>
        <div className="small-empty"><span><GraduationCap size={19}/></span><div><strong>{data?.assigned_students ?? 0} assigned student(s)</strong><p>View their internship milestones and weekly logs.</p></div></div>
      </Panel>
    </div>
    <Panel className="portal-single-panel" title="Recently reviewed" subtitle="Your latest feedback, all in one place." action={<MessageSquareText size={18} className="panel-head-icon"/>}>
      {data?.recent_reviews?.length ? (
        <div>{data.recent_reviews.map(log => (
          <DetailRow key={log.id} label={`${log.student?.name || `Student #${log.student_id}`} · Week ${log.week_no} (${log.review_status})`} value={log.review_remark || 'Reviewed'}/>
        ))}</div>
      ) : (
        <div className="small-empty"><span><MessageSquareText size={19}/></span><div><strong>Feedback makes a difference</strong><p>Your recent reviews will appear here when available.</p></div></div>
      )}
    </Panel>
    </>}
  </>
}

export function MentorStudents() {
  const queryClient = useQueryClient()
  const { data, isLoading } = useQuery({
    queryKey: ['mentor-students'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/mentor/students?page_size=50')).data.data,
  })
  const { data: tempRequests } = useQuery({
    queryKey: ['mentor-temporary-requests'],
    queryFn: async () => (await api.get<ApiEnvelope<TemporaryMentorRequest[]>>('/mentor/temporary-requests')).data.data,
  })

  const [studentId, setStudentId] = useState('')
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')
  const [reason, setReason] = useState('')

  const requestMutation = useMutation({
    mutationFn: async () => {
      await api.post('/mentor/temporary-requests', {
        student_id: Number(studentId),
        start_date: startDate,
        end_date: endDate,
        reason: reason.trim(),
      })
    },
    onSuccess: async () => {
      toast.success('Temporary mentor request sent to admin.')
      setStudentId('')
      setStartDate('')
      setEndDate('')
      setReason('')
      await queryClient.invalidateQueries({ queryKey: ['mentor-temporary-requests'] })
    },
    onError: err => toast.error(getApiError(err, 'Failed to submit temporary mentor request.')),
  })

  function submitRequest(e: FormEvent) {
    e.preventDefault()
    if (!studentId || !startDate || !endDate || !reason.trim()) {
      toast.error('Select a student, start/end dates, and enter a reason.')
      return
    }
    requestMutation.mutate()
  }

  const students = data?.items || []
  const rows: ExplorerRow[] = students.map(student => ({
    id: String(student.id),
    status: student.is_active ? 'active' : 'inactive',
    searchText: `${student.name} ${student.email} ${student.roll_number || ''}`,
    cells: [
      student.name,
      student.roll_number || '—',
      student.email,
      student.department || '—',
      student.is_active ? 'Active' : 'Inactive',
      <Link key="act" className="panel-link" to={`${base}/students/details?id=${student.id}`}>Internships <ArrowRight size={14}/></Link>,
    ],
  }))

  return <>
    <PageIntro eyebrow="MENTOR WORKSPACE" title="Assigned students" description="Follow the students you support throughout their internship journey."/>
    <Panel title="Your students" subtitle="Only students actively assigned to your account are shown.">
      <DataExplorer available={!isLoading} loading={isLoading} rows={rows} searchLabel="Search students" headings={['Student', 'Roll number', 'Email', 'Department', 'Status', 'Action']} emptyTitle="No assigned students" emptyDescription="Students assigned to you by an administrator will appear here."/>
    </Panel>
    <div className="assignment-grid" style={{ marginTop: '1.5rem' }}>
      <Panel title="Request temporary mentor" subtitle="Unavailable? Request an admin to allocate temporary coverage for your student.">
        <form className="portal-form single" onSubmit={submitRequest}>
          <Field label="Assigned student">
            <select className="portal-input" value={studentId} onChange={e => setStudentId(e.target.value)}>
              <option value="">Select a student</option>
              {students.map(s => <option key={s.id} value={String(s.id)}>{s.name} ({s.roll_number || s.email})</option>)}
            </select>
          </Field>
          <Field label="Start date"><TextField type="date" value={startDate} onChange={e => setStartDate(e.target.value)} required/></Field>
          <Field label="End date"><TextField type="date" value={endDate} onChange={e => setEndDate(e.target.value)} required/></Field>
          <Field label="Reason"><TextAreaField placeholder="Reason for temporary coverage" value={reason} onChange={e => setReason(e.target.value)} required/></Field>
          <button type="submit" className="portal-button primary" disabled={requestMutation.isPending}>{requestMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Sending…</> : 'Send request to admin'}</button>
        </form>
      </Panel>
      <Panel title="My temporary mentor requests" subtitle="Status of requests you submitted.">
        {tempRequests?.length ? (
          <div>{tempRequests.map(req => (
            <DetailRow key={req.id} label={`${req.student?.name || `Student #${req.student_id}`} (${formatDate(req.start_date)} → ${formatDate(req.end_date)})`} value={`${req.request_status.toUpperCase()}${req.temporary_mentor ? ` · ${req.temporary_mentor.name}` : ''}`}/>
          ))}</div>
        ) : (
          <BlankState icon={Users} title="No requests yet" description="Your submitted temporary mentor requests will appear here."/>
        )}
      </Panel>
    </div>
  </>
}

export function MentorStudentDetails() {
  const [params] = useSearchParams()
  const studentId = params.get('id') || ''
  const queryClient = useQueryClient()
  const [docModal, setDocModal] = useState<{ id: number; title: string } | null>(null)

  const { data: studentsData } = useQuery({
    queryKey: ['mentor-students'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/mentor/students?page_size=50')).data.data,
  })

  const { data, isLoading } = useQuery({
    queryKey: ['mentor-student-internships', studentId],
    enabled: !!studentId,
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>(`/mentor/students/${studentId}/internships?page_size=50`)).data.data,
  })

  const completeMutation = useMutation({
    mutationFn: async (internshipId: number) => {
      await api.post(`/internships/${internshipId}/transition`, {
        action: 'complete',
        date: new Date().toISOString().slice(0, 10),
      })
    },
    onSuccess: async () => {
      toast.success('Internship marked as completed.')
      await queryClient.invalidateQueries({ queryKey: ['mentor-student-internships', studentId] })
      await queryClient.invalidateQueries({ queryKey: ['mentor-dashboard'] })
    },
    onError: err => toast.error(getApiError(err, 'Unable to mark internship completed.')),
  })

  const student = studentsData?.items?.find(s => String(s.id) === studentId) || data?.items?.[0]?.student

  const rows: ExplorerRow[] = (data?.items || []).map(item => ({
    id: String(item.id),
    status: item.lifecycle_status,
    searchText: `${item.company?.name || ''} ${item.role_title}`,
    cells: [
      item.company?.name || `Company #${item.company_id}`,
      item.role_title,
      item.lifecycle_status.toUpperCase(),
      formatDate(item.start_date),
      formatDate(item.end_date),
      <div key="docs" style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap', alignItems: 'center' }}>
        <button type="button" className="panel-link" onClick={() => setDocModal({ id: item.id, title: `${student ? `${student.name} — ` : ''}${item.role_title} — Uploaded documents` })}>View docs</button>
        {item.lifecycle_status === 'joined' && (
          <button type="button" className="portal-button secondary" disabled={completeMutation.isPending} onClick={() => completeMutation.mutate(item.id)}>
            {completeMutation.isPending ? <><Loader2 size={14} className="spin-icon"/> Completing…</> : 'Mark completed'}
          </button>
        )}
      </div>,
    ],
  }))

  return <>
    <Link className="portal-back" to={`${base}/students`}><ArrowLeft size={16}/> Back to students</Link>
    <PageIntro eyebrow="STUDENT MONITORING" title={student ? `${student.name} — Internships` : `Student #${studentId || '—'} internships`} description={student ? `${student.roll_number ? `Roll no: ${student.roll_number} · ` : ''}${student.department ? `${student.department} · ` : ''}Internship progress and uploaded documents.` : 'A closer look at internship progress and uploaded documents for your assigned student.'}/>
    <Panel title="Internships" subtitle="Records and documents for this assigned student.">
      <DataExplorer available={!isLoading && !!studentId} loading={isLoading} rows={rows} searchLabel="Search internships" statusOptions={['draft', 'applied', 'offered', 'joined', 'completed', 'cancelled']} headings={['Company', 'Role', 'Status', 'Start date', 'End date', 'Documents']} emptyTitle="No internships found" emptyDescription="This student has not registered any internships yet."/>
    </Panel>
    <InternshipDocumentsModal internshipId={docModal?.id ?? null} title={docModal?.title} onClose={() => setDocModal(null)}/>
  </>
}

export function MentorLogs() {
  const { data, isLoading } = useQuery({
    queryKey: ['mentor-pending-logs'],
    queryFn: async () => (await api.get<ApiEnvelope<WeeklyLog[]>>('/internships/mentor/pending-logs')).data.data,
  })

  const rows: ExplorerRow[] = (data || []).map(log => ({
    id: String(log.id),
    status: log.review_status,
    searchText: `${log.student?.name || ''} ${log.internship?.company?.name || ''} ${log.work_summary}`,
    cells: [
      log.student?.name || `Student #${log.student_id}`,
      log.internship?.company?.name || '—',
      `Week ${log.week_no}`,
      formatDate(log.submitted_at),
      log.work_summary,
      <Link key="rev" className="panel-link" to={`${base}/logs/review?id=${log.id}`}>Review <ArrowRight size={14}/></Link>,
    ],
  }))

  return <>
    <PageIntro eyebrow="MENTOR WORKSPACE" title="Pending reviews" description="Thoughtful feedback helps your students keep moving forward."/>
    <Panel title="Weekly logs to review" subtitle="Only submitted logs from your assigned students are shown.">
      <DataExplorer available={!isLoading} loading={isLoading} rows={rows} searchLabel="Search by student or company" headings={['Student', 'Company', 'Week', 'Submitted', 'Work summary', 'Action']} emptyTitle="No pending reviews" emptyDescription="Submitted weekly logs awaiting your review will appear here."/>
    </Panel>
  </>
}

export function MentorReview() {
  const [params] = useSearchParams()
  const logId = params.get('id') || ''
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const { data: pendingLogs, isLoading } = useQuery({
    queryKey: ['mentor-pending-logs'],
    queryFn: async () => (await api.get<ApiEnvelope<WeeklyLog[]>>('/internships/mentor/pending-logs')).data.data,
  })

  const log = pendingLogs?.find(item => String(item.id) === logId)

  async function handleReview(decision: 'approve' | 'reject', remark: string) {
    await api.post(`/internships/logs/${logId}/review`, { action: decision, remark })
    toast.success(`Weekly log ${decision === 'approve' ? 'approved' : 'rejected'}.`)
    await queryClient.invalidateQueries({ queryKey: ['mentor-pending-logs'] })
    await queryClient.invalidateQueries({ queryKey: ['mentor-dashboard'] })
    navigate(`${base}/logs`)
  }

  return <>
    <Link className="portal-back" to={`${base}/logs`}><ArrowLeft size={16}/> Back to pending reviews</Link>
    <PageIntro eyebrow="WEEKLY LOG REVIEW" title="Review weekly log" description="Read the update and share feedback with your student."/>
    {isLoading ? <Panel title="Loading log…"><LoadingSpinner label="Fetching weekly log details…"/><SkeletonBlock lines={5}/></Panel> : !log ? <BlankState title="Log not found in pending queue" description="Select a submitted log from Pending reviews."/> : (
      <div className="form-layout">
        <Panel title="Log details" subtitle={`Week ${log.week_no} submission`}>
          <DetailRow label="Student" value={log.student?.name || `Student #${log.student_id}`}/>
          <DetailRow label="Company" value={log.internship?.company?.name || '—'}/>
          <DetailRow label="Week number" value={String(log.week_no)}/>
          <DetailRow label="Submission date" value={formatDate(log.submitted_at)}/>
          <DetailRow label="Work summary" value={log.work_summary}/>
          <DetailRow label="Tasks completed" value={log.tasks_completed || '—'}/>
          <DetailRow label="Skills learned" value={log.skills_learned || '—'}/>
          <DetailRow label="Challenges" value={log.challenges || '—'}/>
          <DetailRow label="Next week’s plan" value={log.next_week_plan || '—'}/>
        </Panel>
        <Panel title="Your feedback" subtitle="Approve or reject this submission.">
          <ReviewControls onReview={handleReview}/>
        </Panel>
      </div>
    )}
  </>
}
