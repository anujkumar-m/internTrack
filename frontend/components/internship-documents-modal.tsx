import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Download, Eye, FileText } from 'lucide-react'
import { toast } from 'sonner'
import { api, formatDate, type ApiEnvelope, type InternshipDocument } from '@/lib/api'
import { getApiError } from '@/lib/api-errors'
import { Modal } from './design-system'
import { BlankState, LoadingSpinner, SkeletonBlock } from './portal-parts'

type Props = {
  internshipId: number | null
  title?: string
  onClose: () => void
}

export function InternshipDocumentsModal({ internshipId, title = 'Uploaded documents', onClose }: Props) {
  const [busyId, setBusyId] = useState<number | null>(null)

  const { data: documents, isLoading } = useQuery({
    queryKey: ['internship-documents', internshipId],
    enabled: internshipId !== null,
    queryFn: async () => (await api.get<ApiEnvelope<InternshipDocument[]>>(`/internships/${internshipId}/documents`)).data.data,
  })

  async function openDocument(doc: InternshipDocument, download: boolean) {
    if (!internshipId) return
    setBusyId(doc.id)
    try {
      const res = await api.get<Blob>(`/internships/${internshipId}/documents/${doc.id}`, { responseType: 'blob' })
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
    } finally {
      setBusyId(null)
    }
  }

  return (
    <Modal open={internshipId !== null} onClose={onClose} title={title}>
      {isLoading ? (
        <div style={{ display: 'grid', gap: '0.75rem' }}><LoadingSpinner label="Loading uploaded documents…"/><SkeletonBlock lines={3}/></div>
      ) : !documents?.length ? (
        <BlankState icon={FileText} title="No documents uploaded" description="Offer letters and completion certificates uploaded for this internship will appear here."/>
      ) : (
        <div style={{ display: 'grid', gap: '0.75rem' }}>
          {documents.map(doc => (
            <div key={doc.id} className="document-row" style={{ justifyContent: 'space-between', alignItems: 'center' }}>
              <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center' }}>
                <span><FileText size={18}/></span>
                <div>
                  <strong>{doc.document_type === 'offer' ? 'Offer letter' : 'Completion certificate'}</strong>
                  <p>{doc.original_filename} · {Math.max(1, Math.round(doc.file_size / 1024))} KB · {formatDate(doc.created_at)}</p>
                </div>
              </div>
              <div className="form-actions">
                <button type="button" className="portal-button primary" disabled={busyId === doc.id} onClick={() => void openDocument(doc, false)}>
                  <Eye size={14}/> View PDF
                </button>
                <button type="button" className="portal-button secondary" disabled={busyId === doc.id} onClick={() => void openDocument(doc, true)}>
                  <Download size={14}/> Download
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </Modal>
  )
}
