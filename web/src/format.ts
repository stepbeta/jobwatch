import type {
  ApplicationState,
  AttachmentKind,
  EventType,
  MatchReasons,
  OfferState,
  RemotePolicy,
  ScanStatus,
  SourceType,
  StateChangeSource,
  TermBucket,
} from './types'

export const APP_STATES: ApplicationState[] = [
  'none',
  'saved',
  'applied',
  'interview',
  'offer',
  'accepted',
  'turned_down',
  'negative',
]

export const OFFER_STATES: OfferState[] = ['active', 'disappeared']

export const REMOTE_POLICIES: RemotePolicy[] = ['remote', 'hybrid', 'onsite', 'unknown']

const REMOTE_LABELS: Record<RemotePolicy, string> = {
  remote: 'Full remote',
  hybrid: 'Hybrid',
  onsite: 'Onsite',
  unknown: 'Unknown',
}

export function remoteLabel(policy: RemotePolicy): string {
  return REMOTE_LABELS[policy] ?? policy
}

export const BUCKET_LABELS: Record<TermBucket, string> = {
  strong_positive: 'Strong positive',
  mild_positive: 'Mild positive',
  neutral: 'Neutral',
  mild_negative: 'Mild negative',
  strong_negative: 'Strong negative',
  positive: 'Positive',
  negative: 'Negative',
}

export function bucketLabel(bucket: TermBucket): string {
  return BUCKET_LABELS[bucket] ?? bucket
}

export const EVENT_TYPES: EventType[] = [
  'cv_sent',
  'message_received',
  'message_sent',
  'interview',
  'offer',
  'rejected',
  'ghosted',
  'other',
]

export const SOURCE_TYPES: SourceType[] = [
  'greenhouse',
  'lever',
  'ashby',
  'personio',
  'workable',
  'bamboohr',
  'wttj',
  'rss',
  'html',
  'manual',
]

const EVENT_LABELS: Record<EventType, string> = {
  cv_sent: 'CV sent',
  message_received: 'Message received',
  message_sent: 'Message sent',
  interview: 'Interview',
  offer: 'Offer',
  rejected: 'Rejected',
  ghosted: 'Ghosted',
  other: 'Other',
}

export function eventLabel(t: EventType): string {
  return EVENT_LABELS[t] ?? t
}

export const ATTACHMENT_KINDS: AttachmentKind[] = ['cv', 'cover_letter', 'other']

const ATTACHMENT_LABELS: Record<AttachmentKind, string> = {
  cv: 'CV',
  cover_letter: 'Cover letter',
  other: 'Other',
}

export function attachmentKindLabel(kind: AttachmentKind): string {
  return ATTACHMENT_LABELS[kind] ?? kind
}

// fmtBytes renders a stored file size with one unit and no false precision.
export function fmtBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) {
    const kb = bytes / 1024
    const text = kb >= 10 ? String(Math.round(kb)) : kb.toFixed(1).replace(/\.0$/, '')
    return `${text} KB`
  }
  return `${(bytes / (1024 * 1024)).toFixed(1).replace(/\.0$/, '')} MB`
}

const APP_LABELS: Record<ApplicationState, string> = {
  none: 'None',
  saved: 'Saved',
  applied: 'Applied',
  interview: 'Interview',
  offer: 'Offer',
  accepted: 'Accepted',
  turned_down: 'Turned down',
  negative: 'Negative',
}

export function appLabel(s: ApplicationState): string {
  return APP_LABELS[s] ?? s
}

const STATE_CHANGE_SOURCE_LABELS: Record<StateChangeSource, string> = {
  manual: 'Manual',
  event: 'Event',
  scan: 'Scan',
  merge: 'Merge',
  migration: 'Migration',
}

export function stateChangeSourceLabel(source: StateChangeSource): string {
  return STATE_CHANGE_SOURCE_LABELS[source] ?? source
}

// fmtDuration renders a whole-second duration in the largest useful unit,
// for stage ages and durations between history entries.
export function fmtDuration(seconds: number | null): string {
  if (seconds === null || !Number.isFinite(seconds) || seconds < 0) return '—'
  const total = Math.floor(seconds)
  const days = Math.floor(total / 86400)
  if (days >= 1) return `${days} day${days === 1 ? '' : 's'}`
  const hours = Math.floor(total / 3600)
  if (hours >= 1) return `${hours} hour${hours === 1 ? '' : 's'}`
  const minutes = Math.floor(total / 60)
  if (minutes >= 1) return `${minutes} minute${minutes === 1 ? '' : 's'}`
  return `${total} second${total === 1 ? '' : 's'}`
}

export function scanLabel(s: ScanStatus | null): string {
  if (s === 'ok') return 'OK'
  if (s === 'error') return 'Error'
  if (s === 'blocked') return 'Blocked'
  return 'Never'
}

export function scoreClass(value: number): string {
  if (value >= 80) return 'score score-good'
  if (value >= 50) return 'score score-mid'
  return 'score score-bad'
}

export function fmtDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}

export function fmtDate(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleDateString(undefined, { dateStyle: 'medium' })
}

// localDay returns a Date's calendar day in the browser's zone as
// YYYY-MM-DD, the value <input type="date"> expects.
export function localDay(d: Date = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

// fmtLocalDay renders a YYYY-MM-DD calendar day at local midnight, so the
// printed date never shifts through UTC the way new Date("2026-11-10")
// would in a negative-offset zone.
export function fmtLocalDay(day: string): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(day)) return day
  const d = new Date(`${day}T00:00:00`)
  if (Number.isNaN(d.getTime())) return day
  return d.toLocaleDateString(undefined, { dateStyle: 'medium' })
}

// fmtPDFDate renders a PDF's own metadata date, or "Unknown" when the file
// did not carry one, so it is never confused with a JobWatch time.
export function fmtPDFDate(iso: string | null): string {
  return iso ? fmtDateTime(iso) : 'Unknown'
}

export function relativeTime(iso: string | null | undefined): string {
  if (!iso) return 'never'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return 'never'
  const seconds = Math.round((d.getTime() - Date.now()) / 1000)
  const abs = Math.abs(seconds)
  const rtf = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })
  if (abs < 60) return rtf.format(seconds, 'second')
  if (abs < 3600) return rtf.format(Math.round(seconds / 60), 'minute')
  if (abs < 86400) return rtf.format(Math.round(seconds / 3600), 'hour')
  if (abs < 86400 * 30) return rtf.format(Math.round(seconds / 86400), 'day')
  if (abs < 86400 * 365) return rtf.format(Math.round(seconds / (86400 * 30)), 'month')
  return rtf.format(Math.round(seconds / (86400 * 365)), 'year')
}

// toLocalInput renders a Date for an <input type="datetime-local">.
export function toLocalInput(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// fromLocalInput converts a datetime-local value to RFC3339.
export function fromLocalInput(value: string): string {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}

// splitLocalInput splits a datetime-local value into the date and time
// parts used by the separate date + optional time event inputs.
export function splitLocalInput(value: string): { date: string; time: string } {
  if (!value) return { date: '', time: '' }
  const [date, time = ''] = value.split('T')
  return { date, time: time.slice(0, 5) }
}

// eventTimestamp builds the API value for an event's occurred_at from a
// required date and an optional time. A date without a time is sent as
// local midnight (RFC3339 with the current UTC offset), so the stored
// instant renders as the date the user typed. A bare YYYY-MM-DD would be
// read as UTC midnight and could land on the previous day.
export function eventTimestamp(date: string, time: string): string {
  if (!date) return ''
  const d = new Date(`${date}T${time || '00:00'}`)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}

// reasonsText renders the profile evidence that produced one affinity as a
// badge tooltip. Title terms show bucket and weight; location reasons group
// the resolved alternatives, mark the winner with its value and policy, and
// list the unmapped text and fallback source.
export function reasonsText(reasons: MatchReasons | null | undefined, kind: 'title' | 'location'): string {
  if (kind === 'title') {
    const list = reasons?.title ?? []
    return list
      .map((r) => `${bucketLabel(r.bucket)} "${r.term}" (${r.weight >= 0 ? '+' : ''}${r.weight})`)
      .join('\n')
  }
  const location = reasons?.location
  if (!location) return ''
  const lines: string[] = []
  if (location.source === 'description') {
    lines.push('From the description (the location resolved no place)')
  }
  for (const alt of location.alternatives) {
    const winner =
      location.winner?.alternative === alt.alternative &&
      location.winner.place === alt.place &&
      location.winner.value === alt.value
    const marker = winner ? '* ' : '  '
    const policy = ` [${remoteLabel(alt.policy)}]`
    lines.push(
      `${marker}${alt.alternative} — ${alt.place} (${alt.value >= 0 ? '+' : ''}${alt.value})${policy}`,
    )
  }
  if (location.unmapped.length > 0) {
    lines.push(`Unmapped: ${location.unmapped.join(', ')}`)
  }
  if (lines.length === 0) return 'No place matched'
  return lines.join('\n')
}
