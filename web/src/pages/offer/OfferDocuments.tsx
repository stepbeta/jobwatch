import type { ChangeEvent, FormEvent, RefObject } from 'react'
import { ActionIcon } from '../../components/icons'
import {
  ATTACHMENT_KINDS,
  attachmentKindLabel,
  fmtBytes,
  fmtDateTime,
  fmtPDFDate,
} from '../../format'
import type { Attachment, AttachmentKind } from '../../types'

// Presentational section: attachments, their kind filter and the upload row.
// Every handler and the upload file reference stay in OfferPage.
export function OfferDocuments({
  attachments,
  docFilter,
  setDocFilter,
  uploadOpen,
  setUploadOpen,
  uploadKind,
  setUploadKind,
  uploading,
  uploadFile,
  uploadInput,
  uploadDocument,
  chooseUploadFile,
  clearUploadFile,
  detachDocument,
  collapsed,
}: {
  attachments: Attachment[]
  docFilter: AttachmentKind | 'all'
  setDocFilter: (kind: AttachmentKind | 'all') => void
  uploadOpen: boolean
  setUploadOpen: (open: boolean) => void
  uploadKind: AttachmentKind
  setUploadKind: (kind: AttachmentKind) => void
  uploading: boolean
  uploadFile: { name: string; size: number } | null
  uploadInput: RefObject<HTMLInputElement | null>
  uploadDocument: (e: FormEvent) => void
  chooseUploadFile: (e: ChangeEvent<HTMLInputElement>) => void
  clearUploadFile: () => void
  detachDocument: (a: Attachment) => void
  collapsed: boolean
}) {
  // Documents are grouped by kind only when more than one kind is attached,
  // and the filter falls back to "all" when its kind is no longer present.
  const documentKinds = ATTACHMENT_KINDS.filter((kind) => attachments.some((a) => a.kind === kind))
  const activeDocFilter = documentKinds.includes(docFilter as AttachmentKind)
    ? (docFilter as AttachmentKind)
    : 'all'
  const visibleAttachments =
    activeDocFilter === 'all'
      ? attachments
      : attachments.filter((a) => a.kind === activeDocFilter)

  return (
    <details className="panel documents span-12" id="documents" open={collapsed ? undefined : true}>
      <summary>
        <span className="documents-summary">
          <span className="documents-summary-title">Documents</span>
          <span className="muted summary-count">
            {attachments.length} file{attachments.length === 1 ? '' : 's'}
          </span>
        </span>
      </summary>
      <div className="section-head">
        <p className="muted small documents-hint">
          PDFs attached to this offer. The PDF creation and modification dates come from the file
          itself; the first upload and attach times are recorded by JobWatch. The browser's file
          modification time is never stored or shown.
        </p>
        {attachments.length > 0 && !uploadOpen && (
          <button
            type="button"
            className="icon-button"
            aria-label="Add another document"
            title="Add another document"
            onClick={() => setUploadOpen(true)}
          >
            <ActionIcon name="plus" />
          </button>
        )}
      </div>
      {attachments.length === 0 ? (
        <p className="empty">No document is attached.</p>
      ) : (
        <>
          {documentKinds.length > 1 && (
            <div className="kind-filters" role="group" aria-label="Filter documents by kind">
              <button
                type="button"
                className="kind-filter"
                aria-pressed={activeDocFilter === 'all'}
                onClick={() => setDocFilter('all')}
              >
                All {attachments.length}
              </button>
              {documentKinds.map((kind) => (
                <button
                  key={kind}
                  type="button"
                  className="kind-filter"
                  aria-pressed={activeDocFilter === kind}
                  onClick={() => setDocFilter(kind)}
                >
                  {attachmentKindLabel(kind)}{' '}
                  {attachments.filter((a) => a.kind === kind).length}
                </button>
              ))}
            </div>
          )}
          <div className="documents-list">
            {visibleAttachments.map((a) => (
              <article className="document" key={a.id}>
                <div className="document-head">
                  <span className={`kind-badge kind-${a.kind}`}>{attachmentKindLabel(a.kind)}</span>
                  <strong>{a.filename}</strong>
                  <span className="muted small">{fmtBytes(a.size)}</span>
                  {a.pdf.page_count !== null && (
                    <span className="muted small">
                      {a.pdf.page_count} page{a.pdf.page_count === 1 ? '' : 's'}
                    </span>
                  )}
                </div>
                {a.pdf.title && <div className="muted small">PDF title: {a.pdf.title}</div>}
                <div className="document-dates small">
                  <span>PDF creation: {fmtPDFDate(a.pdf.creation_date)}</span>
                  <span>PDF modified: {fmtPDFDate(a.pdf.modification_date)}</span>
                  <span>First uploaded: {fmtDateTime(a.first_uploaded_at)}</span>
                  <span>Attached: {fmtDateTime(a.attached_at)}</span>
                </div>
                <div className="actions">
                  <a
                    className="icon-button"
                    href={a.download_url}
                    download={a.filename}
                    aria-label={`Download ${a.filename}`}
                    title={`Download ${a.filename}`}
                  >
                    <ActionIcon name="download" />
                  </a>
                  <button
                    type="button"
                    className="icon-button danger"
                    aria-label={`Detach ${a.filename}`}
                    title={`Detach ${a.filename}`}
                    onClick={() => detachDocument(a)}
                  >
                    <ActionIcon name="detach" />
                  </button>
                </div>
              </article>
            ))}
          </div>
        </>
      )}
      {(attachments.length === 0 || uploadOpen) && (
        <form className="document-upload" onSubmit={(e) => uploadDocument(e)}>
          <label className="document-kind">
            Kind
            <select
              value={uploadKind}
              onChange={(e) => setUploadKind(e.target.value as AttachmentKind)}
            >
              {ATTACHMENT_KINDS.map((kind) => (
                <option key={kind} value={kind}>
                  {attachmentKindLabel(kind)}
                </option>
              ))}
            </select>
          </label>
          <label className={`file-picker${uploadFile ? ' file-picker-chosen' : ''}`}>
            <input
              ref={uploadInput}
              type="file"
              accept="application/pdf,.pdf"
              aria-label="PDF file"
              onChange={chooseUploadFile}
            />
            {!uploadFile && <span className="file-picker-button">Choose PDF…</span>}
            {uploadFile && (
              <span className="file-chip" aria-live="polite" title={uploadFile.name}>
                <span className="file-chip-name">{uploadFile.name}</span>
                <span className="file-chip-size">
                  {fmtBytes(uploadFile.size)}
                </span>
              </span>
            )}
            {uploadFile && (
              <button
                type="button"
                className="file-chip-remove"
                aria-label="Remove chosen file"
                title="Remove chosen file"
                onClick={(e) => {
                  e.preventDefault()
                  e.stopPropagation()
                  clearUploadFile()
                }}
              >
                ×
              </button>
            )}
          </label>
          <button type="submit" className="primary" disabled={uploading || !uploadFile}>
            {uploading ? 'Uploading…' : 'Upload'}
          </button>
          <span className="muted small">PDF only, up to 2 MiB.</span>
        </form>
      )}
    </details>
  )
}
