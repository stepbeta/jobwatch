import { useCallback, useEffect, useRef, useState, type ChangeEvent, type FormEvent } from 'react'
import { api, errorMessage } from '../api'
import { ConfirmDialog, type ConfirmRequest } from '../components/ConfirmDialog'
import { Link } from '../components/Link'
import { useOfferFavicon } from '../favicon'
import { offerDocumentTitle, useDocumentTitle } from '../title'
import { appLabel, eventTimestamp, splitLocalInput, toLocalInput } from '../format'
import type { NoticeAction, NoticeKind } from '../App'
import { OfferContacts, type EditingContact } from './offer/OfferContacts'
import { OfferDescription } from './offer/OfferDescription'
import { OfferDocuments } from './offer/OfferDocuments'
import { OfferHeader } from './offer/OfferHeader'
import { OfferLinks } from './offer/OfferLinks'
import { OfferNotes, type EditingNote } from './offer/OfferNotes'
import { OfferStateHistory } from './offer/OfferStateHistory'
import { OfferTimeline, type EditingEvent } from './offer/OfferTimeline'
import { sourceSummary, readDismissedDuplicates, writeDismissedDuplicates } from './offer/utils'
import { readOfferTemplate, type SectionID } from '../layout/offerTemplate'
import type {
  ApplicationState,
  Attachment,
  AttachmentKind,
  Contact,
  EventType,
  Offer,
  OfferDetail,
  OfferState,
  SnapshotDiff,
} from '../types'

export function OfferPage({
  id,
  onNotice,
}: {
  id: number
  onNotice: (kind: NoticeKind, text: string, action?: NoticeAction) => void
}) {
  const [detail, setDetail] = useState<OfferDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [template] = useState(readOfferTemplate)

  const [appState, setAppState] = useState<ApplicationState>('none')
  const [offerState, setOfferState] = useState<OfferState>('active')
  const [location, setLocation] = useState('')
  const [saving, setSaving] = useState(false)

  const [eventType, setEventType] = useState<EventType>('cv_sent')
  const [eventDate, setEventDate] = useState(() => splitLocalInput(toLocalInput(new Date())).date)
  const [eventTime, setEventTime] = useState(() => splitLocalInput(toLocalInput(new Date())).time)
  const [eventDesc, setEventDesc] = useState('')
  const [rejectionShortcut, setRejectionShortcut] = useState(false)
  const [editingEvent, setEditingEvent] = useState<EditingEvent | null>(null)
  const [savingEvent, setSavingEvent] = useState(false)
  const [expandedEventNotes, setExpandedEventNotes] = useState<number[]>([])
  const [highlightEventID, setHighlightEventID] = useState<number | null>(null)

  const [noteBody, setNoteBody] = useState('')
  const [notePin, setNotePin] = useState('')
  const [editingNote, setEditingNote] = useState<EditingNote | null>(null)

  const [splitMode, setSplitMode] = useState(false)
  const [splitIDs, setSplitIDs] = useState<number[]>([])
  const [splitTitle, setSplitTitle] = useState('')
  const [splitLocation, setSplitLocation] = useState('')
  const [splitting, setSplitting] = useState(false)

  const [mergeOpen, setMergeOpen] = useState(false)
  const [mergeCandidates, setMergeCandidates] = useState<Offer[]>([])
  const [mergeTargetID, setMergeTargetID] = useState('')
  const [mergeLoading, setMergeLoading] = useState(false)
  const [mergeBusy, setMergeBusy] = useState(false)
  const [mergeError, setMergeError] = useState('')
  const [confirm, setConfirm] = useState<ConfirmRequest | null>(null)
  const [dismissedDuplicates, setDismissedDuplicates] = useState<number[]>([])

  const [editingDescription, setEditingDescription] = useState(false)
  const [descriptionDraft, setDescriptionDraft] = useState('')
  const [savingDescription, setSavingDescription] = useState(false)

  const [uploadKind, setUploadKind] = useState<AttachmentKind>('cv')
  const [uploading, setUploading] = useState(false)
  const [uploadFile, setUploadFile] = useState<{ name: string; size: number } | null>(null)
  const [uploadOpen, setUploadOpen] = useState(false)
  const [docFilter, setDocFilter] = useState<AttachmentKind | 'all'>('all')
  const uploadInput = useRef<HTMLInputElement>(null)

  const [contactOpen, setContactOpen] = useState(false)
  const [contactName, setContactName] = useState('')
  const [contactRole, setContactRole] = useState('')
  const [contactLink, setContactLink] = useState('')
  const [addingContact, setAddingContact] = useState(false)
  const [editingContact, setEditingContact] = useState<EditingContact | null>(null)
  const [savingContact, setSavingContact] = useState(false)

  const [selectedSnapshotID, setSelectedSnapshotID] = useState<number | null>(null)
  const [snapshotTexts, setSnapshotTexts] = useState<Record<number, string>>({})
  const [snapshotDiffs, setSnapshotDiffs] = useState<Record<string, SnapshotDiff>>({})
  const [loadingSnapshotTextID, setLoadingSnapshotTextID] = useState<number | null>(null)
  const [loadingSnapshotDiffKey, setLoadingSnapshotDiffKey] = useState<string | null>(null)

  const loaded = detail && detail.offer.id === id ? detail : null
  useDocumentTitle(
    loaded
      ? offerDocumentTitle(
          loaded.offer.title || 'Untitled offer',
          loaded.company?.name ?? loaded.offer.company_name,
        )
      : 'Offer — JobWatch',
  )
  useOfferFavicon(loaded ? appState : 'none')

  const load = useCallback(async (): Promise<OfferDetail | null> => {
    try {
      const d = await api.getOffer(id)
      setDetail(d)
      setSelectedSnapshotID((prev) => {
        if (prev !== null && d.snapshots.some((s) => s.id === prev)) return prev
        return d.snapshots.length > 0 ? d.snapshots[d.snapshots.length - 1].id : null
      })
      setAppState(d.offer.application_state)
      setOfferState(d.offer.offer_state)
      setLocation(d.offer.location ?? '')
      setError('')
      return d
    } catch (e) {
      setError(errorMessage(e))
      return null
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    setLoading(true)
    setSplitMode(false)
    setSplitIDs([])
    setMergeOpen(false)
    setEditingDescription(false)
    setEditingEvent(null)
    setExpandedEventNotes([])
    setHighlightEventID(null)
    setSelectedSnapshotID(null)
    setSnapshotTexts({})
    setSnapshotDiffs({})
    setLoadingSnapshotTextID(null)
    setLoadingSnapshotDiffKey(null)
    setContactOpen(false)
    setEditingContact(null)
    setDismissedDuplicates(readDismissedDuplicates(id))
    void load()
  }, [load])

  async function setHidden(hidden: boolean) {
    try {
      await api.patchOffer(id, { hidden })
      await load()
      onNotice(
        'success',
        hidden ? 'Offer hidden.' : 'Offer restored.',
        hidden
          ? { label: 'Undo', onClick: () => void setHidden(false) }
          : undefined,
      )
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    }
  }

  async function saveStates(e: FormEvent) {
    e.preventDefault()
    setSaving(true)
    try {
      await api.patchOffer(id, {
        application_state: appState,
        offer_state: offerState,
        location: location.trim() === '' ? null : location.trim(),
      })
      await load()
      onNotice('success', 'Offer updated.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    } finally {
      setSaving(false)
    }
  }

  function startDescriptionEdit() {
    const snaps = detail?.snapshots ?? []
    const active =
      snaps.find((s) => s.id === selectedSnapshotID) ?? snaps[snaps.length - 1]
    let text = ''
    if (active) {
      text =
        active.id === detail?.latest_snapshot?.id
          ? detail?.latest_snapshot?.raw_text ?? ''
          : snapshotTexts[active.id] ?? ''
    }
    setDescriptionDraft(text)
    setEditingDescription(true)
  }

  async function saveDescription() {
    setSavingDescription(true)
    try {
      await api.patchOffer(id, { description: descriptionDraft })
      setEditingDescription(false)
      const d = await load()
      setSelectedSnapshotID(
        d && d.snapshots.length > 0 ? d.snapshots[d.snapshots.length - 1].id : null,
      )
      onNotice('success', 'Description updated.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    } finally {
      setSavingDescription(false)
    }
  }

  // Fetch the selected version's text only when it is not the latest one
  // (the detail response already carries the latest full text).
  useEffect(() => {
    if (!detail || detail.offer.id !== id || detail.snapshots.length === 0) return
    const foundIndex = detail.snapshots.findIndex((s) => s.id === selectedSnapshotID)
    const activeIndex = foundIndex >= 0 ? foundIndex : detail.snapshots.length - 1
    const active = detail.snapshots[activeIndex]
    if (!active || active.id === detail.latest_snapshot?.id || snapshotTexts[active.id] !== undefined) {
      return
    }
    let cancelled = false
    setLoadingSnapshotTextID(active.id)
    api
      .getSnapshotText(id, active.id)
      .then((text) => {
        if (!cancelled) setSnapshotTexts((prev) => ({ ...prev, [active.id]: text }))
      })
      .catch((err) => {
        if (!cancelled) {
          const text = errorMessage(err)
          setError(text)
          onNotice('error', text)
        }
      })
      .finally(() => {
        if (!cancelled) setLoadingSnapshotTextID(null)
      })
    return () => {
      cancelled = true
    }
  }, [detail, id, selectedSnapshotID, snapshotTexts, onNotice])

  // Fetch the diff between the selected version and the one before it.
  useEffect(() => {
    if (!detail || detail.offer.id !== id || detail.snapshots.length === 0) return
    const foundIndex = detail.snapshots.findIndex((s) => s.id === selectedSnapshotID)
    const activeIndex = foundIndex >= 0 ? foundIndex : detail.snapshots.length - 1
    const active = detail.snapshots[activeIndex]
    const previous = activeIndex > 0 ? detail.snapshots[activeIndex - 1] : undefined
    if (!active || !previous) return
    const key = `${previous.id}:${active.id}`
    if (snapshotDiffs[key]) return
    let cancelled = false
    setLoadingSnapshotDiffKey(key)
    api
      .getSnapshotDiff(id, previous.id, active.id)
      .then((res) => {
        if (!cancelled) setSnapshotDiffs((prev) => ({ ...prev, [key]: res.snapshot_diff }))
      })
      .catch((err) => {
        if (!cancelled) {
          const text = errorMessage(err)
          setError(text)
          onNotice('error', text)
        }
      })
      .finally(() => {
        if (!cancelled) setLoadingSnapshotDiffKey(null)
      })
    return () => {
      cancelled = true
    }
  }, [detail, id, selectedSnapshotID, snapshotDiffs, onNotice])

  async function addEvent(e: FormEvent) {
    e.preventDefault()
    if (!eventDate) {
      onNotice('error', 'Occurred at date is required.')
      return
    }
    try {
      // The rejection shortcut records a single `rejected` event instead of
      // a message_received, so the timeline has no duplicate entry.
      const type: EventType =
        eventType === 'message_received' && rejectionShortcut ? 'rejected' : eventType
      const res = await api.createEvent(id, {
        type,
        description: eventDesc.trim() || undefined,
        occurred_at: eventTimestamp(eventDate, eventTime) || undefined,
      })
      setEventDesc('')
      setRejectionShortcut(false)
      const now = splitLocalInput(toLocalInput(new Date()))
      setEventDate(now.date)
      setEventTime(now.time)
      await load()
      onNotice(
        'success',
        res.state_changed
          ? `Timeline event added. Application state is now ${appLabel(res.application_state)}.`
          : 'Timeline event added.',
      )
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    }
  }

  function startEventEdit(ev: OfferDetail['events'][number]) {
    const local = splitLocalInput(toLocalInput(new Date(ev.occurred_at)))
    setEditingEvent({
      id: ev.id,
      type: ev.type,
      description: ev.description ?? '',
      date: local.date,
      time: local.time,
    })
  }

  // The PATCH always sends all three editable fields: the form shows the
  // complete event, so there is no partial-field ambiguity. An empty
  // description is sent as null, which clears it.
  async function saveEvent(e: FormEvent) {
    e.preventDefault()
    if (!editingEvent) return
    if (!editingEvent.date) {
      onNotice('error', 'Occurred at date is required.')
      return
    }
    setSavingEvent(true)
    try {
      await api.updateEvent(id, editingEvent.id, {
        type: editingEvent.type,
        description: editingEvent.description.trim() || null,
        occurred_at: eventTimestamp(editingEvent.date, editingEvent.time),
      })
      setEditingEvent(null)
      await load()
      onNotice('success', 'Timeline event updated.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    } finally {
      setSavingEvent(false)
    }
  }

  function toggleEventNotes(eventId: number) {
    setExpandedEventNotes((ids) =>
      ids.includes(eventId) ? ids.filter((v) => v !== eventId) : [...ids, eventId],
    )
  }

  function focusEvent(eventId: number) {
    setHighlightEventID(eventId)
    const el = document.getElementById(`event-${eventId}`)
    if (el) el.scrollIntoView({ behavior: 'smooth', block: 'center' })
  }

  useEffect(() => {
    if (highlightEventID === null) return
    const timer = window.setTimeout(() => setHighlightEventID(null), 1800)
    return () => window.clearTimeout(timer)
  }, [highlightEventID])

  function deleteEvent(eventId: number) {
    setConfirm({
      title: 'Delete timeline event',
      message: 'Delete this timeline event? Notes pinned to it keep their text but lose the pin.',
      confirmLabel: 'Delete event',
      onConfirm: async () => {
        await api.deleteEvent(id, eventId)
        setExpandedEventNotes((ids) => ids.filter((v) => v !== eventId))
        setEditingEvent((current) => (current?.id === eventId ? null : current))
        await load()
        onNotice('success', 'Timeline event deleted.')
      },
    })
  }

  async function addNote(e: FormEvent) {
    e.preventDefault()
    if (!noteBody.trim()) return
    try {
      await api.createNote({
        entity_type: 'offer',
        entity_id: id,
        body: noteBody.trim(),
        pinned_event_id: notePin ? Number(notePin) : null,
      })
      setNoteBody('')
      setNotePin('')
      await load()
      onNotice('success', 'Note added.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    }
  }

  async function saveNote() {
    if (!editingNote) return
    try {
      await api.updateNote(editingNote.id, { body: editingNote.body })
      setEditingNote(null)
      await load()
      onNotice('success', 'Note updated.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    }
  }

  function deleteNote(noteId: number) {
    setConfirm({
      title: 'Delete note',
      message: 'Delete this note? This cannot be undone.',
      confirmLabel: 'Delete note',
      onConfirm: async () => {
        await api.deleteNote(noteId)
        await load()
        onNotice('success', 'Note deleted.')
      },
    })
  }

  async function uploadDocument(e: FormEvent) {
    e.preventDefault()
    const file = uploadInput.current?.files?.[0]
    if (!file) {
      onNotice('error', 'Choose a PDF to upload.')
      return
    }
    setUploading(true)
    try {
      await api.uploadAttachment(id, file, uploadKind)
      if (uploadInput.current) uploadInput.current.value = ''
      setUploadFile(null)
      setUploadOpen(false)
      await load()
      onNotice('success', 'Document attached.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    } finally {
      setUploading(false)
    }
  }

  function chooseUploadFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    setUploadFile(file ? { name: file.name, size: file.size } : null)
  }

  // Clearing resets the input value too, so choosing the same file again
  // still fires a change event.
  function clearUploadFile() {
    if (uploadInput.current) uploadInput.current.value = ''
    setUploadFile(null)
  }

  function detachDocument(a: Attachment) {
    setConfirm({
      title: 'Detach document',
      message: `Detach "${a.filename}" from this offer? The stored file is deleted only when no other offer references it.`,
      confirmLabel: 'Detach document',
      onConfirm: async () => {
        await api.deleteAttachment(id, a.id)
        await load()
        onNotice('success', 'Document detached.')
      },
    })
  }

  async function addContact(e: FormEvent) {
    e.preventDefault()
    const name = contactName.trim()
    if (!name) return
    setAddingContact(true)
    try {
      await api.createContact(id, {
        name,
        role: contactRole.trim() || null,
        link: contactLink.trim() || null,
      })
      setContactName('')
      setContactRole('')
      setContactLink('')
      setContactOpen(false)
      await load()
      onNotice('success', 'Contact added.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    } finally {
      setAddingContact(false)
    }
  }

  function startContactEdit(c: Contact) {
    setEditingContact({ id: c.id, name: c.name, role: c.role ?? '', link: c.link ?? '' })
  }

  async function saveContact(e: FormEvent) {
    e.preventDefault()
    if (!editingContact) return
    const name = editingContact.name.trim()
    if (!name) return
    setSavingContact(true)
    try {
      await api.updateContact(id, editingContact.id, {
        name,
        role: editingContact.role.trim() || null,
        link: editingContact.link.trim() || null,
      })
      setEditingContact(null)
      await load()
      onNotice('success', 'Contact updated.')
    } catch (err) {
      const text = errorMessage(err)
      setError(text)
      onNotice('error', text)
    } finally {
      setSavingContact(false)
    }
  }

  function deleteContact(c: Contact) {
    setConfirm({
      title: 'Delete contact',
      message: `Delete ${c.name} from this offer? This cannot be undone.`,
      confirmLabel: 'Delete contact',
      onConfirm: async () => {
        await api.deleteContact(id, c.id)
        await load()
        onNotice('success', 'Contact deleted.')
      },
    })
  }

  function startSplit() {
    if (!detail) return
    setSplitMode(true)
    setSplitIDs([])
    setSplitTitle(detail.offer.title)
    setSplitLocation(detail.offer.location ?? '')
  }

  function cancelSplit() {
    setSplitMode(false)
    setSplitIDs([])
  }

  function toggleSplitID(provID: number) {
    setSplitIDs((ids) =>
      ids.includes(provID) ? ids.filter((v) => v !== provID) : [...ids, provID],
    )
  }

  async function splitSelected() {
    if (splitIDs.length === 0) return
    setSplitting(true)
    setError('')
    try {
      const res = await api.splitOffer(id, {
        provenance_ids: splitIDs,
        title: splitTitle.trim() || undefined,
        location: splitLocation.trim() === '' ? null : splitLocation.trim(),
      })
      window.location.hash = `#/offers/${res.offer.id}`
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSplitting(false)
    }
  }

  function dismissDuplicate(candidateID: number) {
    const next = Array.from(new Set([...dismissedDuplicates, candidateID]))
    setDismissedDuplicates(next)
    writeDismissedDuplicates(id, next)
  }

  function dismissAllDuplicates(candidates: OfferDetail['possible_duplicates']) {
    const next = Array.from(
      new Set([...dismissedDuplicates, ...candidates.map((c) => c.id)]),
    )
    setDismissedDuplicates(next)
    writeDismissedDuplicates(id, next)
  }

  async function openMerge(preferredID?: number) {
    if (!detail || !detail.company) return
    setMergeOpen(true)
    setMergeLoading(true)
    setMergeError('')
    setMergeCandidates([])
    setMergeTargetID('')
    try {
      const res = await api.listOffers({
        company_id: detail.company.id,
        include_hidden: true,
        limit: 200,
      })
      const candidates = res.offers.filter((o) => o.id !== id)
      const suggested = new Set(detail.possible_duplicates.map((d) => d.id))
      const preferred = preferredID !== undefined && candidates.some((o) => o.id === preferredID)
        ? preferredID
        : candidates.find((o) => suggested.has(o.id))?.id ?? candidates[0]?.id
      setMergeCandidates(candidates)
      setMergeTargetID(preferred ? String(preferred) : '')
    } catch (err) {
      setMergeError(errorMessage(err))
    } finally {
      setMergeLoading(false)
    }
  }

  async function confirmMerge() {
    const target = Number(mergeTargetID)
    if (!target) return
    setMergeBusy(true)
    setMergeError('')
    try {
      const res = await api.mergeOffer(id, target)
      window.location.hash = `#/offers/${res.offer.id}`
    } catch (err) {
      setMergeError(errorMessage(err))
    } finally {
      setMergeBusy(false)
    }
  }

  if (loading && !detail) {
    return (
      <p className="muted page" aria-busy="true">
        Loading offer…
      </p>
    )
  }
  if (!detail) {
    return (
      <div className="page">
        <div className="error-box">{error || 'Offer not found'}</div>
        <Link to="/">← Back to dashboard</Link>
      </div>
    )
  }

  // Both visual directions are derived from the detail payload: notes
  // carry pinned_event_id, so no extra request is needed.
  const notesByEvent = new Map<number, OfferDetail['notes']>()
  for (const n of detail.notes) {
    if (n.pinned_event_id === null) continue
    const list = notesByEvent.get(n.pinned_event_id) ?? []
    list.push(n)
    notesByEvent.set(n.pinned_event_id, list)
  }

  const snapshots = detail.snapshots
  const selectedIndex = snapshots.findIndex((s) => s.id === selectedSnapshotID)
  const activeIndex = selectedIndex >= 0 ? selectedIndex : snapshots.length - 1
  const activeSnapshot = activeIndex >= 0 ? snapshots[activeIndex] : undefined
  const previousSnapshot = activeIndex > 0 ? snapshots[activeIndex - 1] : undefined
  const activeIsLatest = activeSnapshot !== undefined && activeSnapshot.id === detail.latest_snapshot?.id
  const selectedText = !activeSnapshot
    ? ''
    : activeIsLatest
      ? detail.latest_snapshot?.raw_text ?? ''
      : snapshotTexts[activeSnapshot.id] ?? ''
  const selectedTextReady =
    !activeSnapshot || activeIsLatest || snapshotTexts[activeSnapshot.id] !== undefined
  const diffKey =
    activeSnapshot && previousSnapshot ? `${previousSnapshot.id}:${activeSnapshot.id}` : ''
  const selectedDiff = diffKey ? snapshotDiffs[diffKey] : undefined
  const textLoading = activeSnapshot !== undefined && loadingSnapshotTextID === activeSnapshot.id
  const diffLoading = diffKey !== '' && loadingSnapshotDiffKey === diffKey
  const lastStateChange = detail.state_changes[detail.state_changes.length - 1]
  const currentStageSeconds = lastStateChange
    ? Math.max(0, (Date.now() - Date.parse(lastStateChange.occurred_at)) / 1000)
    : null
  const duplicateByID = new Map(detail.possible_duplicates.map((d) => [d.id, d]))
  // Dismissals are advisory and browser-local: the suggestion list is filtered
  // before render, while the merge picker still offers every same-company offer.
  const duplicates = detail.possible_duplicates.filter(
    (c) => !dismissedDuplicates.includes(c.id),
  )

  function renderSection(sectionID: SectionID, collapsed: boolean) {
    switch (sectionID) {
      case 'description':
        return (
          <OfferDescription
            snapshotCount={detail!.snapshot_count}
            latestSnapshot={detail!.latest_snapshot}
            snapshots={snapshots}
            activeSnapshot={activeSnapshot}
            activeIndex={activeIndex}
            previousSnapshot={previousSnapshot}
            selectedText={selectedText}
            selectedTextReady={selectedTextReady}
            textLoading={textLoading}
            diffLoading={diffLoading}
            selectedDiff={selectedDiff}
            collapsed={collapsed}
            editingDescription={editingDescription}
            setEditingDescription={setEditingDescription}
            descriptionDraft={descriptionDraft}
            setDescriptionDraft={setDescriptionDraft}
            savingDescription={savingDescription}
            saveDescription={() => void saveDescription()}
            startDescriptionEdit={startDescriptionEdit}
            setSelectedSnapshotID={setSelectedSnapshotID}
          />
        )
      case 'links':
        return (
          <OfferLinks
            provenance={detail!.provenance}
            duplicates={duplicates}
            mergeLoading={mergeLoading}
            openMerge={(preferredID) => void openMerge(preferredID)}
            dismissDuplicate={dismissDuplicate}
            dismissAllDuplicates={dismissAllDuplicates}
            splitMode={splitMode}
            splitIDs={splitIDs}
            toggleSplitID={toggleSplitID}
            splitTitle={splitTitle}
            setSplitTitle={setSplitTitle}
            splitLocation={splitLocation}
            setSplitLocation={setSplitLocation}
            splitting={splitting}
            splitSelected={() => void splitSelected()}
            collapsed={collapsed}
          />
        )
      case 'timeline':
        return (
          <OfferTimeline
            events={detail!.events}
            notesByEvent={notesByEvent}
            editingEvent={editingEvent}
            setEditingEvent={setEditingEvent}
            savingEvent={savingEvent}
            saveEvent={saveEvent}
            startEventEdit={startEventEdit}
            deleteEvent={deleteEvent}
            expandedEventNotes={expandedEventNotes}
            toggleEventNotes={toggleEventNotes}
            highlightEventID={highlightEventID}
            eventType={eventType}
            setEventType={setEventType}
            eventDate={eventDate}
            setEventDate={setEventDate}
            eventTime={eventTime}
            setEventTime={setEventTime}
            eventDesc={eventDesc}
            setEventDesc={setEventDesc}
            rejectionShortcut={rejectionShortcut}
            setRejectionShortcut={setRejectionShortcut}
            addEvent={addEvent}
            collapsed={collapsed}
          />
        )
      case 'state-history':
        return (
          <OfferStateHistory
            stateChanges={detail!.state_changes}
            currentStageSeconds={currentStageSeconds}
            collapsed={collapsed}
          />
        )
      case 'notes':
        return (
          <OfferNotes
            notes={detail!.notes}
            events={detail!.events}
            editingNote={editingNote}
            setEditingNote={setEditingNote}
            saveNote={saveNote}
            deleteNote={deleteNote}
            focusEvent={focusEvent}
            noteBody={noteBody}
            setNoteBody={setNoteBody}
            notePin={notePin}
            setNotePin={setNotePin}
            addNote={addNote}
            collapsed={collapsed}
          />
        )
      case 'contacts':
        return (
          <OfferContacts
            contacts={detail!.contacts}
            contactOpen={contactOpen}
            setContactOpen={setContactOpen}
            contactName={contactName}
            setContactName={setContactName}
            contactRole={contactRole}
            setContactRole={setContactRole}
            contactLink={contactLink}
            setContactLink={setContactLink}
            addingContact={addingContact}
            addContact={addContact}
            editingContact={editingContact}
            setEditingContact={setEditingContact}
            savingContact={savingContact}
            saveContact={saveContact}
            startContactEdit={startContactEdit}
            deleteContact={deleteContact}
            collapsed={collapsed}
          />
        )
      case 'documents':
        return (
          <OfferDocuments
            attachments={detail!.attachments}
            docFilter={docFilter}
            setDocFilter={setDocFilter}
            uploadOpen={uploadOpen}
            setUploadOpen={setUploadOpen}
            uploadKind={uploadKind}
            setUploadKind={setUploadKind}
            uploading={uploading}
            uploadFile={uploadFile}
            uploadInput={uploadInput}
            uploadDocument={uploadDocument}
            chooseUploadFile={chooseUploadFile}
            clearUploadFile={clearUploadFile}
            detachDocument={detachDocument}
            collapsed={collapsed}
          />
        )
      default:
        return null
    }
  }

  return (
    <div className="page">
      <div className="breadcrumb">
        <Link to="/">Dashboard</Link> /{' '}
        {detail.company ? (
          <Link to={`/companies/${detail.company.id}`}>{detail.company.name}</Link>
        ) : (
          <span>Incomplete offer</span>
        )}
      </div>

      {error && <div className="error-box">{error}</div>}

      <section className="panel offer-header">
        <OfferHeader
          offer={detail.offer}
          snapshotCount={detail.snapshot_count}
          appState={appState}
          setAppState={setAppState}
          offerState={offerState}
          setOfferState={setOfferState}
          location={location}
          setLocation={setLocation}
          saving={saving}
          saveStates={saveStates}
          setHidden={(hidden) => void setHidden(hidden)}
          openMerge={(preferredID) => void openMerge(preferredID)}
          mergeLoading={mergeLoading}
          canSplit={detail.provenance.length > 1}
          splitMode={splitMode}
          startSplit={startSplit}
          cancelSplit={cancelSplit}
        />
      </section>

      <div className="section-grid">
        {template.sections
          .filter((section) => section.visible)
          .map((section) => (
            <div
              key={section.id}
              className={`section-slot span-${section.span}`}
              data-section={section.id}
            >
              {renderSection(section.id, section.collapsed)}
            </div>
          ))}
      </div>

      {confirm && <ConfirmDialog request={confirm} onClose={() => setConfirm(null)} />}

      {mergeOpen && (
        <div className="modal-backdrop" role="presentation">
          <div className="modal" role="dialog" aria-modal="true" aria-labelledby="merge-offer-title">
            <div className="modal-head">
              <h2 id="merge-offer-title">Merge this offer</h2>
              <button type="button" className="link-button" onClick={() => setMergeOpen(false)}>
                Close
              </button>
            </div>
            <p>
              The selected offer keeps its identity and application state. All links, timeline events, notes
              and description snapshots of <strong>{detail.offer.title}</strong> move to it, and the
              redundant offer row is removed.
            </p>
            {mergeError && <div className="error-box">{mergeError}</div>}
            {mergeLoading ? (
              <p className="muted">Loading offers…</p>
            ) : mergeCandidates.length === 0 ? (
              <p className="muted">This company has no other offer to merge into.</p>
            ) : (
              <>
                <label>
                  Merge into
                  <select value={mergeTargetID} onChange={(e) => setMergeTargetID(e.target.value)}>
                    {mergeCandidates.map((o) => {
                      const duplicate = duplicateByID.get(o.id)
                      return (
                        <option key={o.id} value={o.id}>
                          {o.title} — {o.location ?? 'no location'} (#{o.id})
                          {duplicate ? ` · possible duplicate: ${sourceSummary(duplicate.sources)}` : ''}
                        </option>
                      )
                    })}
                  </select>
                </label>
                <div className="modal-actions">
                  <button type="button" onClick={() => setMergeOpen(false)}>
                    Cancel
                  </button>
                  <button
                    type="button"
                    className="primary"
                    disabled={mergeBusy || !mergeTargetID}
                    onClick={() => void confirmMerge()}
                  >
                    {mergeBusy ? 'Merging…' : 'Merge offers'}
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
