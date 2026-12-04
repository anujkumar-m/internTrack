import { useId, useState, type FormEvent } from 'react'
import { ArrowLeft, BriefcaseBusiness, ListChecks } from 'lucide-react'
import { Link } from 'react-router-dom'
import { DisabledAction, FormNotice, PageIntro, Panel, SecondaryLink } from './portal-parts'
import './form-feedback.css'

const base = '/preview/student'
type InternshipValues = { role: string; startDate: string; endDate: string; description: string }
type WeeklyValues = { week: string; summary: string; tasks: string; skills: string; challenges: string; plan: string }
function FieldError({ id, message }: { id: string; message?: string }) { return message ? <span id={id} className="validation-error">{message}</span> : null }

export function InternshipForm({ edit = false }: { edit?: boolean }) {
  const prefix = useId()
  const [values, setValues] = useState<InternshipValues>({ role: '', startDate: '', endDate: '', description: '' })
  const [errors, setErrors] = useState<Partial<Record<keyof InternshipValues | 'company', string>>>({})
  const [checked, setChecked] = useState(false)
  function update(field: keyof InternshipValues, value: string) { setValues(current => ({ ...current, [field]: value })); setErrors(current => ({ ...current, [field]: undefined })); setChecked(false) }
  function validate(event: FormEvent) {
    event.preventDefault()
    const next: typeof errors = { company: 'The approved company list is not connected yet.' }
    if (!values.role.trim()) next.role = 'Enter the internship role.'
    if (values.startDate && values.endDate && values.endDate < values.startDate) next.endDate = 'End date must be on or after the start date.'
    setErrors(next)
    setChecked(true)
  }
  return <><Link className="portal-back" to={`${base}/internships`}><ArrowLeft size={16}/> Back to internships</Link><PageIntro eyebrow={edit ? 'EDIT INTERNSHIP' : 'NEW INTERNSHIP'} title={edit ? 'Edit internship' : 'Add an internship'} description={edit ? 'Update the details permitted for this internship.' : 'Tell us about the opportunity you want to keep track of.'}/><div className="form-layout"><Panel title="Internship details" subtitle="Start with the essentials. You can fill in the rest later."><FormNotice/><form className="portal-form" onSubmit={validate} noValidate><label className="portal-field"><span>Company</span><select className="portal-input" disabled aria-describedby={`${prefix}-company`}><option>Approved companies unavailable</option></select><small>Select an approved company once the company list is connected.</small><FieldError id={`${prefix}-company`} message={errors.company}/></label><label className="portal-field"><span>Internship role</span><input className="portal-input" placeholder="e.g. Software engineering intern" value={values.role} onChange={event => update('role', event.target.value)} aria-invalid={!!errors.role} aria-describedby={errors.role ? `${prefix}-role` : undefined}/><FieldError id={`${prefix}-role`} message={errors.role}/></label><label className="portal-field"><span>Start date</span><input className="portal-input" type="date" value={values.startDate} onChange={event => update('startDate', event.target.value)}/></label><label className="portal-field"><span>End date</span><input className="portal-input" type="date" value={values.endDate} onChange={event => update('endDate', event.target.value)} aria-invalid={!!errors.endDate} aria-describedby={errors.endDate ? `${prefix}-end` : undefined}/><FieldError id={`${prefix}-end`} message={errors.endDate}/></label><label className="portal-field wide"><span>Description</span><textarea className="portal-input portal-textarea" rows={4} placeholder="What will you be working on?" value={values.description} onChange={event => update('description', event.target.value)}/><small>Add a brief overview of the role.</small></label>{checked && <p className="validation-summary" role="status">Review the highlighted fields. Saving is unavailable until the backend is connected.</p>}<div className="form-actions"><SecondaryLink to={`${base}/internships`}>Cancel</SecondaryLink><button className="portal-button secondary" type="submit">Check fields</button><DisabledAction>Save internship</DisabledAction></div></form></Panel><aside className="form-aside"><div className="tip-icon"><BriefcaseBusiness size={19}/></div><h3>A good place to start</h3><p>Keep the important details of your internship together, so you can focus on the experience itself.</p><div className="tip-divider"/><strong>GOOD TO KNOW</strong><p>Companies are selected from the approved list. Your status is managed through dedicated actions.</p></aside></div></>
}
export function WeeklyLogForm() {
  const prefix = useId()
  const [values, setValues] = useState<WeeklyValues>({ week: '', summary: '', tasks: '', skills: '', challenges: '', plan: '' })
  const [errors, setErrors] = useState<Partial<Record<keyof WeeklyValues, string>>>({})
  const [checked, setChecked] = useState(false)
  function update(field: keyof WeeklyValues, value: string) { setValues(current => ({ ...current, [field]: value })); setErrors(current => ({ ...current, [field]: undefined })); setChecked(false) }
  function validate(event: FormEvent) {
    event.preventDefault()
    const next: typeof errors = {}
    const week = Number(values.week)
    if (!values.week || !Number.isSafeInteger(week) || week < 1) next.week = 'Enter a whole week number greater than zero.'
    if (!values.summary.trim()) next.summary = 'Enter a work summary.'
    setErrors(next)
    setChecked(true)
  }
  const fields: { key: keyof WeeklyValues; label: string; placeholder: string }[] = [{ key: 'summary', label: 'Work summary', placeholder: 'What did you work on this week?' }, { key: 'tasks', label: 'Tasks completed', placeholder: 'Share the tasks you completed.' }, { key: 'skills', label: 'Skills learned', placeholder: 'What did you learn or practice?' }, { key: 'challenges', label: 'Challenges faced', placeholder: 'Tell your mentor about any challenges.' }, { key: 'plan', label: 'Next week’s plan', placeholder: 'What will you focus on next?' }]
  return <><Link className="portal-back" to={`${base}/logs`}><ArrowLeft size={16}/> Back to weekly logs</Link><PageIntro eyebrow="WEEKLY PROGRESS" title="Write a weekly log" description="Capture what you worked on and what you learned along the way."/><div className="form-layout"><Panel title="Your weekly update" subtitle="A thoughtful summary helps your mentor support you."><FormNotice/><form className="portal-form" onSubmit={validate} noValidate><label className="portal-field"><span>Week number</span><input className="portal-input" type="number" min={1} step={1} placeholder="e.g. 1" value={values.week} onChange={event => update('week', event.target.value)} aria-invalid={!!errors.week} aria-describedby={errors.week ? `${prefix}-week` : undefined}/><FieldError id={`${prefix}-week`} message={errors.week}/></label>{fields.map(field => <label key={field.key} className="portal-field wide"><span>{field.label}</span><textarea className="portal-input portal-textarea" rows={4} placeholder={field.placeholder} value={values[field.key]} onChange={event => update(field.key, event.target.value)} aria-invalid={!!errors[field.key]} aria-describedby={errors[field.key] ? `${prefix}-${field.key}` : undefined}/><FieldError id={`${prefix}-${field.key}`} message={errors[field.key]}/></label>)}{checked && <p className="validation-summary" role="status">{Object.keys(errors).length ? 'Review the highlighted fields.' : 'The preview fields look good. Submission requires a connected backend.'}</p>}<div className="form-actions"><SecondaryLink to={`${base}/logs`}>Cancel</SecondaryLink><button className="portal-button secondary" type="submit">Check fields</button><DisabledAction>Submit weekly log</DisabledAction></div></form></Panel><aside className="form-aside"><div className="tip-icon"><ListChecks size={19}/></div><h3>Make it meaningful</h3><p>Share the work you did, the things you learned, and any questions your mentor can help with.</p><div className="tip-divider"/><strong>WEEKLY LOGS</strong><p>Submission and resubmission depend on your internship status and backend policy.</p></aside></div></>
}
