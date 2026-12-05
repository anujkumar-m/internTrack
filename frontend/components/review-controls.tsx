import { useId, useState } from 'react'
import { Loader2 } from 'lucide-react'
import { Field, TextAreaField, Unavailable } from './portal-parts'
import './form-feedback.css'
import { getApiError } from '@/lib/api-errors'

type ReviewDecision = 'approve' | 'reject'
export function ReviewControls({ onReview }: { onReview?: (decision: ReviewDecision, remark: string) => Promise<void> }) {
  const id = useId()
  const [remark, setRemark] = useState('')
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  async function review(decision: ReviewDecision) {
    if (!onReview || pending) return
    if (decision === 'reject' && !remark.trim()) { setError('A remark is required to reject a log.'); return }
    setError('')
    setPending(true)
    try { await onReview(decision, remark.trim()) } catch (caught) { setError(getApiError(caught, 'Unable to submit the review. Please try again.')) } finally { setPending(false) }
  }
  return <div className="portal-form single"><Field label="Review remark" hint="A remark is required when rejecting a log."><TextAreaField placeholder="Write your feedback..." value={remark} onChange={event => { setRemark(event.target.value); setError('') }} aria-invalid={!!error} aria-describedby={error ? id : undefined}/></Field>{error && <p className="validation-error" id={id} role="alert">{error}</p>}<div className="review-actions"><button className="portal-button secondary" type="button" disabled={!onReview || pending} onClick={() => void review('reject')}>Reject log</button><button className="portal-button primary" type="button" disabled={!onReview || pending} onClick={() => void review('approve')}>{pending ? <><Loader2 size={15} className="spin-icon"/> Submitting…</> : 'Approve log'}</button></div>{!onReview && <Unavailable>Review requires an authorized account</Unavailable>}</div>
}
