import type { FormEvent } from 'react'
import { eventLabel, fmtDate, fmtDateTime } from '../../format'
import { ActionIcon, EventIcon } from '../../components/icons'
import type { Note, OfferDetail } from '../../types'
import { ClampedText } from './ClampedText'

export interface EditingNote {
  id: number
  body: string
}

// Presentational section: the offer notes, their inline editor, the pinned-event
// cue and the add-note form. State and handlers stay in OfferPage.
export function OfferNotes({
  notes,
  events,
  editingNote,
  setEditingNote,
  saveNote,
  deleteNote,
  focusEvent,
  noteBody,
  setNoteBody,
  notePin,
  setNotePin,
  addNote,
  collapsed,
}: {
  notes: Note[]
  events: OfferDetail['events']
  editingNote: EditingNote | null
  setEditingNote: (note: EditingNote | null) => void
  saveNote: () => void
  deleteNote: (noteId: number) => void
  focusEvent: (eventId: number) => void
  noteBody: string
  setNoteBody: (body: string) => void
  notePin: string
  setNotePin: (pin: string) => void
  addNote: (e: FormEvent) => void
  collapsed: boolean
}) {
  const pinLabel = (eventId: number | null): string | null => {
    if (eventId === null) return null
    const ev = events.find((e) => e.id === eventId)
    if (!ev) return `event #${eventId}`
    return `${eventLabel(ev.type)} · ${fmtDateTime(ev.occurred_at)}`
  }

  return (
    <details className="panel span-6" id="notes" open={collapsed ? undefined : true}>
      <summary>
        <span className="section-summary">
          <h2 className="section-summary-title">Notes</h2>
          <span className="muted section-summary-count">{notes.length} note(s)</span>
        </span>
      </summary>
      {notes.length === 0 ? (
        <p className="empty">No notes yet.</p>
      ) : (
        <div className="notes">
          {notes.map((n) => {
            const pinnedEvent =
              n.pinned_event_id === null
                ? undefined
                : events.find((e) => e.id === n.pinned_event_id)
            return (
              <article className={`note${pinnedEvent ? ' note-pinned' : ''}`} key={n.id}>
                {editingNote?.id === n.id ? (
                  <>
                    <textarea
                      value={editingNote.body}
                      onChange={(e) => setEditingNote({ id: n.id, body: e.target.value })}
                      rows={4}
                    />
                    <div className="actions">
                      <button type="button" className="primary" onClick={() => saveNote()}>
                        Save
                      </button>
                      <button type="button" onClick={() => setEditingNote(null)}>
                        Cancel
                      </button>
                    </div>
                  </>
                ) : (
                  <>
                    <ClampedText text={n.body} />
                    <div className="note-meta">
                      <span className="muted small">{fmtDateTime(n.created_at)}</span>
                      {pinnedEvent ? (
                        <button
                          type="button"
                          className="note-pin-cue"
                          title="Show this event in the timeline"
                          onClick={() => focusEvent(pinnedEvent.id)}
                        >
                          <EventIcon type={pinnedEvent.type} />
                          <span>
                            {eventLabel(pinnedEvent.type)} · {fmtDate(pinnedEvent.occurred_at)}
                          </span>
                        </button>
                      ) : (
                        n.pinned_event_id !== null && (
                          <span className="muted small">pinned to {pinLabel(n.pinned_event_id)}</span>
                        )
                      )}
                    </div>
                    <div className="actions">
                      <button
                        type="button"
                        className="icon-button"
                        aria-label="Edit note"
                        title="Edit note"
                        onClick={() => setEditingNote({ id: n.id, body: n.body })}
                      >
                        <ActionIcon name="edit" />
                      </button>
                      <button
                        type="button"
                        className="icon-button danger"
                        aria-label="Delete note"
                        title="Delete note"
                        onClick={() => deleteNote(n.id)}
                      >
                        <ActionIcon name="trash" />
                      </button>
                    </div>
                  </>
                )}
              </article>
            )
          })}
        </div>
      )}
      <form className="stack" onSubmit={(e) => addNote(e)}>
        <label>
          New note
          <textarea
            value={noteBody}
            onChange={(e) => setNoteBody(e.target.value)}
            rows={3}
            placeholder="what to remember"
          />
        </label>
        <label>
          Pin to event
          <select value={notePin} onChange={(e) => setNotePin(e.target.value)}>
            <option value="">Not pinned</option>
            {events.map((ev) => (
              <option key={ev.id} value={ev.id}>
                {eventLabel(ev.type)} · {fmtDateTime(ev.occurred_at)}
              </option>
            ))}
          </select>
        </label>
        <button type="submit" className="primary" disabled={!noteBody.trim()}>
          Add note
        </button>
      </form>
    </details>
  )
}
