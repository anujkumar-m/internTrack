import { useId, useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, BriefcaseBusiness, ListChecks, Loader2 } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { toast } from 'sonner'
import { api, type ApiEnvelope, type Company, type Internship, type Paginated } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'
import { LoadingSpinner, PageIntro, Panel, SecondaryLink, SkeletonBlock } from './portal-parts'
import './form-feedback.css'

const base = '/app/student'
type InternshipValues = { companyId: string; role: string; startDate: string; endDate: string; description: string }
type WeeklyValues = { internshipId: string; week: string; summary: string; tasks: string; skills: string; challenges: string; plan: string }
function FieldError({ id, message }: { id: string; message?: string }) { return message ? <span id={id} className="validation-error">{message}</span> : null }

export function InternshipForm({ edit = false }: { edit?: boolean }) {
  const prefix = useId()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const editId = params.get('id') || ''
  const queryClient = useQueryClient()

  const { data: companies, isLoading: loadingCompanies } = useQuery({
    queryKey: ['active-companies'],
    queryFn: async () => (await api.get<ApiEnvelope<Company[]>>('/companies/active')).data.data,
  })

  const { data: existing, isLoading: loadingExisting } = useQuery({
    queryKey: ['internship', editId],
    enabled: edit && !!editId,
    queryFn: async () => (await api.get<ApiEnvelope<Internship>>(`/internships/${editId}`)).data.data,
  })

  const [draft, setDraft] = useState<Partial<InternshipValues>>({})
  const [errors, setErrors] = useState<Partial<Record<keyof InternshipValues, string>>>({})

  const values: InternshipValues = {
    companyId: draft.companyId ?? (existing ? String(existing.company_id) : ''),
    role: draft.role ?? existing?.role_title ?? '',
    startDate: draft.startDate ?? (existing?.start_date ? existing.start_date.slice(0, 10) : ''),
    endDate: draft.endDate ?? (existing?.end_date ? existing.end_date.slice(0, 10) : ''),
    description: draft.description ?? existing?.description ?? '',
  }

  const saveMutation = useMutation({
    mutationFn: async (payload: { company_id: number; role_title: string; start_date?: string; end_date?: string; description?: string }) => {
      if (edit && editId) {
        return (await api.put<ApiEnvelope<Internship>>(`/internships/${editId}`, payload)).data.data
      }
      return (await api.post<ApiEnvelope<Internship>>('/internships', payload)).data.data
    },
    onSuccess: async saved => {
      toast.success(edit ? 'Internship updated.' : 'Internship created.')
      await queryClient.invalidateQueries({ queryKey: ['student-internships'] })
      await queryClient.invalidateQueries({ queryKey: ['student-dashboard'] })
      navigate(`${base}/internships/details?id=${saved.id}`)
    },
    onError: err => toast.error(getApiError(err, 'Unable to save internship.')),
  })

  function update(field: keyof InternshipValues, value: string) {
    setDraft(current => ({ ...current, [field]: value }))
    setErrors(current => ({ ...current, [field]: undefined }))
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    const next: typeof errors = {}
    if (!values.companyId) next.companyId = 'Select an approved company.'
    if (!values.role.trim()) next.role = 'Enter the internship role.'
    if (!values.startDate) next.startDate = 'Select a start date.'
    if (!values.endDate) next.endDate = 'Select an end date.'
    if (values.startDate && values.endDate && values.endDate < values.startDate) next.endDate = 'End date must be on or after the start date.'
    setErrors(next)
    if (Object.keys(next).length > 0) return

    saveMutation.mutate({
      company_id: Number(values.companyId),
      role_title: values.role.trim(),
      start_date: values.startDate || undefined,
      end_date: values.endDate || undefined,
      description: values.description.trim() || undefined,
    })
  }

  return <>
    <Link className="portal-back" to={`${base}/internships`}><ArrowLeft size={16}/> Back to internships</Link>
    <PageIntro eyebrow={edit ? 'EDIT INTERNSHIP' : 'NEW INTERNSHIP'} title={edit ? 'Edit internship' : 'Add an internship'} description={edit ? 'Update the details permitted for this internship.' : 'Register an internship from the approved company directory.'}/>
    <div className="form-layout">
      <Panel title="Internship details" subtitle="Start with the essentials. You can manage status transitions afterwards.">
        {loadingCompanies || (edit && loadingExisting) ? (
          <div style={{ display: 'grid', gap: '0.75rem' }}><LoadingSpinner label="Loading internship form…"/><SkeletonBlock lines={5}/></div>
        ) : (
        <form className="portal-form" onSubmit={submit} noValidate>
          <label className="portal-field">
            <span>Company</span>
            <select className="portal-input" value={values.companyId} onChange={e => update('companyId', e.target.value)} aria-describedby={`${prefix}-company`}>
              <option value="">Select an approved company</option>
              {(companies || []).map(c => <option key={c.id} value={String(c.id)}>{c.name}{c.location ? ` (${c.location})` : ''}</option>)}
            </select>
            <FieldError id={`${prefix}-company`} message={errors.companyId}/>
          </label>
          <label className="portal-field">
            <span>Internship role</span>
            <input className="portal-input" placeholder="e.g. Software engineering intern" value={values.role} onChange={e => update('role', e.target.value)} aria-invalid={!!errors.role} aria-describedby={errors.role ? `${prefix}-role` : undefined}/>
            <FieldError id={`${prefix}-role`} message={errors.role}/>
          </label>
          <label className="portal-field">
            <span>Start date</span>
            <input className="portal-input" type="date" required value={values.startDate} onChange={e => update('startDate', e.target.value)} aria-invalid={!!errors.startDate} aria-describedby={errors.startDate ? `${prefix}-start` : undefined}/>
            <FieldError id={`${prefix}-start`} message={errors.startDate}/>
          </label>
          <label className="portal-field">
            <span>End date</span>
            <input className="portal-input" type="date" value={values.endDate} onChange={e => update('endDate', e.target.value)} aria-invalid={!!errors.endDate} aria-describedby={errors.endDate ? `${prefix}-end` : undefined}/>
            <FieldError id={`${prefix}-end`} message={errors.endDate}/>
          </label>
          <label className="portal-field wide">
            <span>Description</span>
            <textarea className="portal-input portal-textarea" rows={4} placeholder="What will you be working on?" value={values.description} onChange={e => update('description', e.target.value)}/>
          </label>
          <div className="form-actions">
            <SecondaryLink to={`${base}/internships`}>Cancel</SecondaryLink>
            <button className="portal-button primary" type="submit" disabled={saveMutation.isPending}>{saveMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Saving…</> : 'Save internship'}</button>
          </div>
        </form>
        )}
      </Panel>
      <aside className="form-aside"><div className="tip-icon"><BriefcaseBusiness size={19}/></div><h3>A good place to start</h3><p>Companies are selected from the approved directory, and status changes are handled via dedicated lifecycle actions.</p></aside>
    </div>
  </>
}

export function WeeklyLogForm() {
  const prefix = useId()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const resubmitId = params.get('resubmitId') || ''
  const paramInternshipId = params.get('internshipId') || ''
  const queryClient = useQueryClient()

  const { data: internshipsData, isLoading: loadingInternships } = useQuery({
    queryKey: ['student-internships'],
    queryFn: async () => (await api.get<ApiEnvelope<Paginated<Internship>>>('/internships/mine?page_size=50')).data.data,
  })
  const joinedInternships = (internshipsData?.items || []).filter(i => i.lifecycle_status === 'joined')

  const [values, setValues] = useState<WeeklyValues>({ internshipId: paramInternshipId, week: '', summary: '', tasks: '', skills: '', challenges: '', plan: '' })
  const [errors, setErrors] = useState<Partial<Record<keyof WeeklyValues, string>>>({})

  const activeInternshipId = values.internshipId || (joinedInternships[0] ? String(joinedInternships[0].id) : '')
  const activeInternship = joinedInternships.find(i => String(i.id) === activeInternshipId)

  function getWeekRangeHint(): string {
    if (!activeInternship?.start_date || !activeInternship?.end_date || !values.week) return 'Each week can only be submitted during its scheduled week unless an admin grants an extension.'
    const weekNum = Number(values.week)
    if (!Number.isSafeInteger(weekNum) || weekNum < 1) return ''
    const start = new Date(activeInternship.start_date.slice(0, 10) + 'T00:00:00Z')
    const end = new Date(activeInternship.end_date.slice(0, 10) + 'T00:00:00Z')
    const wStart = new Date(start.getTime() + (weekNum - 1) * 7 * 86400000)
    const wEnd = new Date(Math.min(end.getTime(), wStart.getTime() + 6 * 86400000))
    if (wStart > end) return 'This week number is beyond your internship end date.'
    return `Week ${weekNum} window: ${wStart.toISOString().slice(0, 10)} to ${wEnd.toISOString().slice(0, 10)} (submit Friday–Sunday only)`
  }

  const submitMutation = useMutation({
    mutationFn: async () => {
      if (resubmitId) {
        await api.put(`/logs/${resubmitId}`, {
          work_summary: values.summary.trim(),
          tasks_completed: values.tasks.trim() || undefined,
          skills_learned: values.skills.trim() || undefined,
          challenges: values.challenges.trim() || undefined,
          next_week_plan: values.plan.trim() || undefined,
        })
        return
      }
      await api.post(`/internships/${activeInternshipId}/logs`, {
        week_no: Number(values.week),
        work_summary: values.summary.trim(),
        tasks_completed: values.tasks.trim() || undefined,
        skills_learned: values.skills.trim() || undefined,
        challenges: values.challenges.trim() || undefined,
        next_week_plan: values.plan.trim() || undefined,
      })
    },
    onSuccess: async () => {
      toast.success(resubmitId ? 'Weekly log resubmitted.' : 'Weekly log submitted.')
      await queryClient.invalidateQueries({ queryKey: ['internship-logs', activeInternshipId] })
      await queryClient.invalidateQueries({ queryKey: ['student-dashboard'] })
      navigate(`${base}/logs`, { replace: true })
    },
    onError: err => toast.error(getApiError(err, 'Unable to submit weekly log.')),
  })

  function update(field: keyof WeeklyValues, value: string) {
    setValues(current => ({ ...current, [field]: value }))
    setErrors(current => ({ ...current, [field]: undefined }))
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    const next: typeof errors = {}
    if (!resubmitId) {
      if (!activeInternshipId) next.internshipId = 'You must have a joined internship to submit a weekly log.'
      const week = Number(values.week)
      if (!values.week || !Number.isSafeInteger(week) || week < 1) next.week = 'Enter a whole week number greater than zero.'
    }
    if (!values.summary.trim()) next.summary = 'Enter a work summary.'
    setErrors(next)
    if (Object.keys(next).length > 0) return
    submitMutation.mutate()
  }

  const fields: { key: keyof WeeklyValues; label: string; placeholder: string }[] = [
    { key: 'summary', label: 'Work summary', placeholder: 'What did you work on this week?' },
    { key: 'tasks', label: 'Tasks completed', placeholder: 'Share the tasks you completed.' },
    { key: 'skills', label: 'Skills learned', placeholder: 'What did you learn or practice?' },
    { key: 'challenges', label: 'Challenges faced', placeholder: 'Tell your mentor about any challenges.' },
    { key: 'plan', label: 'Next week’s plan', placeholder: 'What will you focus on next?' },
  ]

  return <>
    <Link className="portal-back" to={`${base}/logs`}><ArrowLeft size={16}/> Back to weekly logs</Link>
    <PageIntro eyebrow="WEEKLY PROGRESS" title={resubmitId ? 'Resubmit weekly log' : 'Write a weekly log'} description="Capture what you worked on and what you learned along the way."/>
    <div className="form-layout">
      <Panel title="Your weekly update" subtitle="A thoughtful summary helps your mentor support you.">
        {loadingInternships ? (
          <div style={{ display: 'grid', gap: '0.75rem' }}><LoadingSpinner label="Loading joined internships…"/><SkeletonBlock lines={5}/></div>
        ) : (
        <form className="portal-form" onSubmit={submit} noValidate>
          {!resubmitId && <>
            <label className="portal-field">
              <span>Joined internship</span>
              <select className="portal-input" value={activeInternshipId} onChange={e => update('internshipId', e.target.value)} disabled={joinedInternships.length === 0}>
                {joinedInternships.length === 0 ? <option value="">No joined internships available</option> : joinedInternships.map(i => <option key={i.id} value={String(i.id)}>{i.company?.name || `Company #${i.company_id}`} — {i.role_title}</option>)}
              </select>
              <FieldError id={`${prefix}-int`} message={errors.internshipId}/>
            </label>
            <label className="portal-field">
              <span>Week number</span>
              <input className="portal-input" type="number" min={1} step={1} placeholder="e.g. 1" value={values.week} onChange={e => update('week', e.target.value)} aria-invalid={!!errors.week} aria-describedby={errors.week ? `${prefix}-week` : undefined}/>
              <small>{getWeekRangeHint()}</small>
              <FieldError id={`${prefix}-week`} message={errors.week}/>
            </label>
          </>}
          {fields.map(field => (
            <label key={field.key} className="portal-field wide">
              <span>{field.label}</span>
              <textarea className="portal-input portal-textarea" rows={4} placeholder={field.placeholder} value={values[field.key]} onChange={e => update(field.key, e.target.value)} aria-invalid={!!errors[field.key]} aria-describedby={errors[field.key] ? `${prefix}-${field.key}` : undefined}/>
              <FieldError id={`${prefix}-${field.key}`} message={errors[field.key]}/>
            </label>
          ))}
          <div className="form-actions">
            <SecondaryLink to={`${base}/logs`}>Cancel</SecondaryLink>
            <button className="portal-button primary" type="submit" disabled={submitMutation.isPending || joinedInternships.length === 0}>{submitMutation.isPending ? <><Loader2 size={15} className="spin-icon"/> Submitting…</> : 'Submit weekly log'}</button>
          </div>
        </form>
        )}
      </Panel>
      <aside className="form-aside"><div className="tip-icon"><ListChecks size={19}/></div><h3>Make it meaningful</h3><p>Weekly logs can be submitted once an internship reaches joined status, with one active submission per week.</p></aside>
    </div>
  </>
}
