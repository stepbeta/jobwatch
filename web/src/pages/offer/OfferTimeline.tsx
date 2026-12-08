import type { FormEvent } from 'react'
import { EVENT_TYPES, eventLabel, fmtDateTime } from '../../format'
import { ActionIcon, EventIcon } from '../../components/icons'
import type { EventType, Note, OfferDetail } from '../../types'

export interface EditingEvent {
  id: number
  type: EventType
  description: string
  date: string
  time: string
}

// Presentational section: the event timeline, its inline editor and the
// add-event form. Editing state and handlers stay in OfferPage.
export function OfferTimeline({
  events,
  notesByEvent,
  editingEvent,
  setEditingEvent,
  savingEvent,
  saveEvent,
  startEventEdit,
  deleteEvent,
  expandedEventNotes,
  toggleEventNotes,
  highlightEventID,
  eventType,
  setEventType,
  eventDate,
  setEventDate,
  eventTime,
  setEventTime,
  eventDesc,
  setEventDesc,
  rejectionShortcut,
  setRejectionShortcut,
  addEvent,
  collapsed,
}: {
  events: OfferDetail['events']
  notesByEvent: Map<number, Note[]>
  editingEvent: EditingEvent | null
  setEditingEvent: (event: EditingEvent | null) => void
  savingEvent: boolean
  saveEvent: (e: FormEvent) => void
  startEventEdit: (ev: OfferDetail['events'][number]) => void
  deleteEvent: (eventId: number) => void
  expandedEventNotes: number[]
  toggleEventNotes: (eventId: number) => void
  highlightEventID: number | null
  eventType: EventType
  setEventType: (type: EventType) => void
  eventDate: string
  setEventDate: (date: string) => void
  eventTime: string
  setEventTime: (time: string) => void
  eventDesc: string
  setEventDesc: (desc: string) => void
  rejectionShortcut: boolean
  setRejectionShortcut: (value: boolean) => void
  addEvent: (e: FormEvent) => void
  collapsed: boolean
}) {
  return (
    <details className="panel span-6" id="timeline" open={collapsed ? undefined : true}>
      <summary>
        <span className="section-summary">
          <h2 className="section-summary-title">Timeline</h2>
          <span className="muted section-summary-count">{events.length} event(s)</span>
        </span>
      </summary>
      {events.length === 0 ? (
        <p className="empty">No events yet.</p>
      ) : (
        <ol className="timeline">
          {events.map((ev) => {
            const pinnedNotes = notesByEvent.get(ev.id) ?? []
            const notesOpen = expandedEventNotes.includes(ev.id)
            return (
              <li
                key={ev.id}
                id={`event-${ev.id}`}
                tabIndex={-1}
                className={highlightEventID === ev.id ? 'timeline-highlight' : undefined}
              >
                <span className="timeline-dot" />
                <div className="timeline-body">
                  {editingEvent?.id === ev.id ? (
                    <form className="stack event-edit" onSubmit={(e) => saveEvent(e)}>
                      <div className="row">
                        <label>
                          Type
                          <select
                            value={editingEvent.type}
                            onChange={(e) =>
                              setEditingEvent({
                                ...editingEvent,
                                type: e.target.value as EventType,
                              })
                            }
                          >
                            {EVENT_TYPES.map((t) => (
                              <option key={t} value={t}>
                                {eventLabel(t)}
                              </option>
                            ))}
                          </select>
                        </label>
                        <label>
                          Occurred at
                          <span className="date-time">
                            <input
                              type="date"
                              required
                              aria-label="Occurred at date"
                              value={editingEvent.date}
                              onChange={(e) =>
                                setEditingEvent({ ...editingEvent, date: e.target.value })
                              }
                            />
                            <input
                              type="time"
                              aria-label="Occurred at time (optional)"
                              value={editingEvent.time}
                              onChange={(e) =>
                                setEditingEvent({ ...editingEvent, time: e.target.value })
                              }
                            />
                          </span>
                        </label>
                      </div>
                      <label>
                        Description
                        <textarea
                          rows={2}
                          value={editingEvent.description}
                          onChange={(e) =>
                            setEditingEvent({ ...editingEvent, description: e.target.value })
                          }
                          placeholder="optional"
                        />
                      </label>
                      <div className="actions">
                        <button type="submit" className="primary" disabled={savingEvent}>
                          {savingEvent ? 'Saving…' : 'Save'}
                        </button>
                        <button
                          type="button"
                          disabled={savingEvent}
                          onClick={() => setEditingEvent(null)}
                        >
                          Cancel
                        </button>
                      </div>
                    </form>
                  ) : (
                    <>
                      <div className="timeline-head">
                        <div className="timeline-title">
                          <EventIcon type={ev.type} />
                          <strong>{eventLabel(ev.type)}</strong>{' '}
                          <span className="muted small">{fmtDateTime(ev.occurred_at)}</span>
                        </div>
                        <div className="timeline-actions">
                          {pinnedNotes.length > 0 && (
                            <button
                              type="button"
                              className="note-count"
                              aria-expanded={notesOpen}
                              aria-label={`${pinnedNotes.length} pinned note${pinnedNotes.length === 1 ? '' : 's'}`}
                              title={`${pinnedNotes.length} pinned note${pinnedNotes.length === 1 ? '' : 's'}`}
                              onClick={() => toggleEventNotes(ev.id)}
                            >
                              <ActionIcon name="note" />
                              {pinnedNotes.length}
                            </button>
                          )}
                          <button
                            type="button"
                            className="icon-button"
                            aria-label="Edit event"
                            title="Edit event"
                            onClick={() => startEventEdit(ev)}
                          >
                            <ActionIcon name="edit" />
                          </button>
                          <button
                            type="button"
                            className="icon-button danger"
                            aria-label="Delete event"
                            title="Delete event"
                            onClick={() => deleteEvent(ev.id)}
                          >
                            <ActionIcon name="trash" />
                          </button>
                        </div>
                      </div>
                      {ev.description && <div>{ev.description}</div>}
                      {notesOpen && (
                        <div className="event-notes">
                          {pinnedNotes.map((n) => (
                            <div className="event-note" key={n.id}>
                              <p>{n.body}</p>
                              <span className="muted small">{fmtDateTime(n.created_at)}</span>
                            </div>
                          ))}
                        </div>
                      )}
                    </>
                  )}
                </div>
              </li>
            )
          })}
        </ol>
      )}
      <form className="stack" onSubmit={(e) => addEvent(e)}>
        <div className="row">
          <label>
            Type
            <select value={eventType} onChange={(e) => setEventType(e.target.value as EventType)}>
              {EVENT_TYPES.map((t) => (
                <option key={t} value={t}>
                  {eventLabel(t)}
                </option>
              ))}
            </select>
          </label>
          <label>
            Occurred at
            <span className="date-time">
              <input
                type="date"
                required
                aria-label="Occurred at date"
                value={eventDate}
                onChange={(e) => setEventDate(e.target.value)}
              />
              <input
                type="time"
                aria-label="Occurred at time (optional)"
                value={eventTime}
                onChange={(e) => setEventTime(e.target.value)}
              />
            </span>
          </label>
        </div>
        <label>
          Description
          <input
            value={eventDesc}
            onChange={(e) => setEventDesc(e.target.value)}
            placeholder="optional"
          />
        </label>
        {eventType === 'message_received' && (
          <label className="checkbox-inline">
            <input
              type="checkbox"
              checked={rejectionShortcut}
              onChange={(e) => setRejectionShortcut(e.target.checked)}
            />
            This is a rejection
          </label>
        )}
        <button type="submit" className="primary">
          Add event
        </button>
      </form>
    </details>
  )
}
