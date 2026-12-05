import { useState, type FormEvent } from 'react'
import { Loader2 } from 'lucide-react'
import { Modal } from './design-system'
import { Field, TextAreaField, Unavailable } from './portal-parts'
import './lifecycle.css'
import { getApiError } from '@/lib/api-errors'

export type LifecycleAction = {
  id: 'apply' | 'offer' | 'join' | 'complete' | 'cancel'
  label: string
  description: string
  date?: { label: string; required: boolean }
  document?: { label: string; required: boolean; acceptedTypes?: string; maxBytes?: number; hint?: string }
  reason?: { label: string; required: boolean }
}
export type TransitionDetails = { date?: string; document?: File; reason?: string }

type Props = {
  allowedActions: LifecycleAction[]
  onTransition?: (action: LifecycleAction['id'], details: TransitionDetails) => Promise<void>
}

export function LifecycleActions({ allowedActions, onTransition }: Props) {
  const [selected, setSelected] = useState<LifecycleAction | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [date, setDate] = useState('')
  const [document, setDocument] = useState<File | undefined>()
  const [reason, setReason] = useState('')

  function close() {
    if (pending) return
    setSelected(null)
    setError('')
    setDate('')
    setDocument(undefined)
    setReason('')
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!selected || !onTransition || pending) return
    if (selected.document?.required && !document) { setError('Select the required document.'); return }
    if (document && selected.document?.maxBytes && document.size > selected.document.maxBytes) { setError('The selected document exceeds the permitted file size.'); return }
    if (document && selected.document?.acceptedTypes) {
      const accepted = selected.document.acceptedTypes.split(',').map(type => type.trim().toLowerCase()).filter(Boolean)
      const matches = accepted.some(type => type.startsWith('.') ? document.name.toLowerCase().endsWith(type) : type.endsWith('/*') ? document.type.toLowerCase().startsWith(type.slice(0, -1)) : document.type.toLowerCase() === type)
      if (accepted.length && !matches) { setError('Choose a permitted file type.'); return }
    }
    if (selected.reason?.required && !reason.trim()) { setError('Enter the required reason.'); return }
    setPending(true)
    setError('')
    try {
      await onTransition(selected.id, { date: date || undefined, document, reason: reason.trim() || undefined })
      setSelected(null)
      setDate('')
      setDocument(undefined)
      setReason('')
    } catch (caught) {
      setError(getApiError(caught, 'Unable to complete the action. Please try again.'))
    } finally { setPending(false) }
  }

  if (!allowedActions.length || !onTransition) return <Unavailable>Actions depend on the current status and backend permissions</Unavailable>
  return <><div className="lifecycle-actions">{allowedActions.map(action => <button className="portal-button secondary" type="button" key={action.id} onClick={() => setSelected(action)}>{action.label}</button>)}</div><Modal open={!!selected} onClose={close} title={selected?.label || 'Confirm action'}>{selected && <form className="lifecycle-form" onSubmit={submit}><p className="modal-copy">{selected.description}</p>{selected.date && <Field label={selected.date.label}><input className="portal-input" type="date" required={selected.date.required} value={date} onChange={event => setDate(event.target.value)}/></Field>}{selected.document && <Field label={selected.document.label} hint={selected.document.hint}><input className="portal-input" type="file" accept={selected.document.acceptedTypes} required={selected.document.required} onChange={event => setDocument(event.target.files?.[0])}/></Field>}{selected.reason && <Field label={selected.reason.label}><TextAreaField placeholder="Add a reason" value={reason} onChange={event => setReason(event.target.value)} required={selected.reason.required}/></Field>}{error && <p className="lifecycle-error" role="alert">{error}</p>}<div className="modal-actions"><button className="portal-button secondary" type="button" onClick={close} disabled={pending}>Cancel</button><button className="portal-button primary" type="submit" disabled={pending}>{pending ? <><Loader2 size={15} className="spin-icon"/> Saving…</> : selected.label}</button></div></form>}</Modal></>
}
