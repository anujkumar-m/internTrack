import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, ArrowRight, BriefcaseBusiness, CheckCircle2, ClipboardCheck, Clock3, GraduationCap, MessageSquareText, Users } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { api, formatDate, type ApiEnvelope, type BackendUser, type Internship, type MentorDashboardData, type Paginated, type WeeklyLog } from '@/lib/api'
import { ReviewControls } from './review-controls'
import { DataExplorer, type ExplorerRow } from './data-explorer'
import { BlankState, DetailRow, MetricCard, PageIntro, Panel, PanelLink } from './portal-parts'

const base = '/app/mentor'

export function MentorDashboard() {
  const { data } = useQuery({
    queryKey: ['mentor-dashboard'],
    queryFn: async () => (await api.get<ApiEnvelope<MentorDashboardData>>('/mentor/dashboard')).data.data,
  })

  return <>
    <PageIntro eyebrow="MENTOR WORKSPACE" title="Guidance that goes further." description="Stay close to your students’ progress and support them along the way."/>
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
  </>
}

export function MentorStudents() {
  const { data, isLoading } = useQuery({
    queryKey: ['mentor-students'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<BackendUser>>>('/mentor/students?page_size=50')).data.data,
  })

  const rows: ExplorerRow[] = (data?.items || []).map(student => ({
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
      <DataExplorer available={!isLoading} rows={rows} searchLabel="Search students" headings={['Student', 'Roll number', 'Email', 'Department', 'Status', 'Action']} emptyTitle={isLoading ? 'Loading students…' : 'No assigned students'} emptyDescription="Students assigned to you by an administrator will appear here."/>
    </Panel>
  </>
}

export function MentorStudentDetails() {
  const [params] = useSearchParams()
  const studentId = params.get('id') || ''

  const { data, isLoading } = useQuery({
    queryKey: ['mentor-student-internships', studentId],
    enabled: !!studentId,
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>(`/mentor/students/${studentId}/internships?page_size=50`)).data.data,
  })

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
    ],
  }))

  return <>
    <Link className="portal-back" to={`${base}/students`}><ArrowLeft size={16}/> Back to students</Link>
    <PageIntro eyebrow="STUDENT MONITORING" title={`Student #${studentId || '—'} internships`} description="A closer look at internship progress for your assigned student."/>
    <Panel title="Internships" subtitle="Records for this assigned student.">
      <DataExplorer available={!isLoading && !!studentId} rows={rows} searchLabel="Search internships" statusOptions={['draft', 'applied', 'offered', 'joined', 'completed', 'cancelled']} headings={['Company', 'Role', 'Status', 'Start date', 'End date']} emptyTitle={isLoading ? 'Loading…' : 'No internships found'} emptyDescription="This student has not registered any internships yet."/>
    </Panel>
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
      <DataExplorer available={!isLoading} rows={rows} searchLabel="Search by student or company" headings={['Student', 'Company', 'Week', 'Submitted', 'Work summary', 'Action']} emptyTitle={isLoading ? 'Loading pending logs…' : 'No pending reviews'} emptyDescription="Submitted weekly logs awaiting your review will appear here."/>
    </Panel>
  </>
}

export function MentorReview() {
  const [params] = useSearchParams()
  const logId = params.get('id') || ''
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const { data: pendingLogs } = useQuery({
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
    {!log ? <BlankState title="Log not found in pending queue" description="Select a submitted log from Pending reviews."/> : (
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
