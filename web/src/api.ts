import type {
  ApplicationAgeRule,
  ApplicationAgeRuleInput,
  ApplicationState,
  AttachmentKind,
  CompanyDetail,
  CompanyList,
  DocumentItem,
  Event,
  EventType,
  Health,
  InterviewEntry,
  JourneyResponse,
  Note,
  OfferDetail,
  OfferList,
  ScanResponse,
  SearchProfile,
  SearchProfileInput,
  PlaceInput,
  PlaceNode,
  PlaceUpdate,
  SnapshotDiff,
  Source,
  SourceType,
} from './types'

export interface ImportMetadata {
  company: string
  title: string
  location: string
  url: string
  description: string
}

export class ApiError extends Error {
  readonly code: string
  readonly status: number
  readonly metadata?: ImportMetadata

  constructor(code: string, message: string, status: number, metadata?: ImportMetadata) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.metadata = metadata
  }
}

type QueryValue = string | number | boolean | undefined | null

function queryString(params: Record<string, QueryValue>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') continue
    search.set(key, String(value))
  }
  const s = search.toString()
  return s ? `?${s}` : ''
}

async function parseResponse<T>(res: Response): Promise<T> {
  if (res.status === 204) {
    return undefined as T
  }
  const text = await res.text()
  let payload: unknown = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      throw new ApiError('invalid_response', 'The server returned invalid JSON', res.status)
    }
  }
  if (!res.ok) {
    const errBody = payload as {
      error?: { code?: string; message?: string }
      metadata?: ImportMetadata
    } | null
    const err = errBody?.error
    throw new ApiError(
      err?.code ?? 'http_error',
      err?.message ?? res.statusText,
      res.status,
      errBody?.metadata,
    )
  }
  return payload as T
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
  })
  return parseResponse<T>(res)
}

// Multipart uploads must not set Content-Type: the browser adds the
// boundary. The response is parsed with the same error mapping as JSON.
async function requestForm<T>(path: string, form: FormData): Promise<T> {
  const res = await fetch(`/api${path}`, { method: 'POST', body: form })
  return parseResponse<T>(res)
}

function body(method: string, data: unknown): RequestInit {
  return { method, body: JSON.stringify(data) }
}

export interface OfferQuery {
  q?: string
  search_in?: 'title' | 'all'
  application_state?: string
  offer_state?: string
  remote_policy?: string
  remote_accepted?: boolean
  profile_id?: number
  min_title_affinity?: number
  min_location_affinity?: number
  company_id?: number
  has_application?: boolean
  incomplete?: boolean
  include_hidden?: boolean
  hidden_only?: boolean
  sort?: string
  order?: string
  limit?: number
  offset?: number
}

export interface SourceInput {
  name: string
  url: string
  source_type: SourceType
  config: Record<string, unknown>
  enabled: boolean
}

export const api = {
  health: () => request<Health>('/health'),

  // sources
  listSources: () => request<{ sources: Source[] }>('/sources'),
  createSource: (input: SourceInput) => request<{ source: Source }>('/sources', body('POST', input)),
  updateSource: (id: number, input: Partial<SourceInput>) =>
    request<{ source: Source }>(`/sources/${id}`, body('PATCH', input)),
  deleteSource: (id: number) => request<void>(`/sources/${id}`, { method: 'DELETE' }),
  scanSource: (id: number) => request<ScanResponse>(`/sources/${id}/scan`, { method: 'POST' }),

  // application age rules
  getApplicationAgeRules: () =>
    request<{ rules: ApplicationAgeRule[] }>('/settings/application-age'),
  updateApplicationAgeRules: (rules: ApplicationAgeRuleInput[]) =>
    request<{ rules: ApplicationAgeRule[] }>(
      '/settings/application-age',
      body('PUT', { rules }),
    ),

  // search profiles
  listSearchProfiles: () => request<{ profiles: SearchProfile[] }>('/search-profiles'),
  getSearchProfile: (id: number) => request<{ profile: SearchProfile }>(`/search-profiles/${id}`),
  replaceSearchProfile: (id: number, input: SearchProfileInput) =>
    request<{ profile: SearchProfile }>(`/search-profiles/${id}`, body('PUT', input)),
  listPlaces: () => request<{ places: PlaceNode[] }>('/places'),
  createPlace: (input: PlaceInput) => request<{ place: PlaceNode }>('/places', body('POST', input)),
  updatePlace: (id: number, input: PlaceUpdate) =>
    request<{ place: PlaceNode }>(`/places/${id}`, body('PATCH', input)),
  deletePlace: (id: number) => request<void>(`/places/${id}`, { method: 'DELETE' }),
  addPlaceAlias: (id: number, alias: string) =>
    request<{ place: PlaceNode }>(`/places/${id}/aliases`, body('POST', { alias })),
  deletePlaceAlias: (id: number, alias: string) =>
    request<{ place: PlaceNode }>(`/places/${id}/aliases/${encodeURIComponent(alias)}`, {
      method: 'DELETE',
    }),

  // offers
  listOffers: (query: OfferQuery = {}) => request<OfferList>(`/offers${queryString({ ...query })}`),
  getOffer: (id: number, snapshotId?: number) =>
    request<OfferDetail>(`/offers/${id}${queryString({ snapshot_id: snapshotId })}`),
  getSnapshotDiff: (id: number, from: number, to: number) =>
    request<{ snapshot_diff: SnapshotDiff }>(
      `/offers/${id}/snapshot-diff${queryString({ from, to })}`,
    ),
  getSnapshotText: async (id: number, snapshotId: number) => {
    const detail = await request<OfferDetail>(
      `/offers/${id}${queryString({ snapshot_id: snapshotId })}`,
    )
    const snapshot = detail.snapshots.find((s) => s.id === snapshotId)
    if (!snapshot || snapshot.raw_text === undefined) {
      throw new ApiError('missing_snapshot', `Snapshot ${snapshotId} has no text`, 404)
    }
    return snapshot.raw_text
  },
  patchOffer: (
    id: number,
    patch: {
      application_state?: string
      offer_state?: string
      location?: string | null
      description?: string
      hidden?: boolean
    },
  ) => request<{ offer: OfferDetail['offer'] }>(`/offers/${id}`, body('PATCH', patch)),
  mergeOffer: (id: number, intoId: number) =>
    request<{
      offer: OfferDetail['offer']
      merged_offer_id: number
      moved_provenance: number
      moved_events: number
      moved_notes: number
      moved_snapshots: number
      moved_state_changes: number
    }>(`/offers/${id}/merge`, body('POST', { into_id: intoId })),
  splitOffer: (
    id: number,
    input: { provenance_ids: number[]; title?: string; location?: string | null },
  ) =>
    request<{ offer: OfferDetail['offer']; moved_provenance: number }>(
      `/offers/${id}/split`,
      body('POST', input),
    ),
  importOffer: (input: {
    company?: string
    title?: string
    location?: string
    url?: string
    description?: string
  }) => request<{ offer_id: number; created: boolean }>('/offers/import', body('POST', input)),
  repairOffer: (
    id: number,
    input: { company_id: number; title: string; location?: string | null },
  ) => request<{ offer: OfferDetail['offer'] }>(`/offers/${id}/repair`, body('POST', input)),

  // offer documents
  uploadAttachment: (offerId: number, file: File, kind: AttachmentKind) => {
    const form = new FormData()
    form.append('kind', kind)
    form.append('file', file)
    return requestForm<{ attachment: OfferDetail['attachments'][number] }>(
      `/offers/${offerId}/attachments`,
      form,
    )
  },
  deleteAttachment: (offerId: number, attachmentId: number) =>
    request<void>(`/offers/${offerId}/attachments/${attachmentId}`, { method: 'DELETE' }),
  listDocuments: () => request<{ documents: DocumentItem[] }>('/documents'),

  // statistics
  getJourney: (query: { from?: string; to?: string } = {}) =>
    request<JourneyResponse>(`/stats/journey${queryString({ ...query })}`),

  // offer contacts
  listContacts: (offerId: number) =>
    request<{ contacts: OfferDetail['contacts'] }>(`/offers/${offerId}/contacts`),
  createContact: (
    offerId: number,
    input: { name: string; role?: string | null; link?: string | null },
  ) => request<{ contact: OfferDetail['contacts'][number] }>(
    `/offers/${offerId}/contacts`,
    body('POST', input),
  ),
  updateContact: (
    offerId: number,
    contactId: number,
    patch: { name?: string; role?: string | null; link?: string | null },
  ) => request<{ contact: OfferDetail['contacts'][number] }>(
    `/offers/${offerId}/contacts/${contactId}`,
    body('PATCH', patch),
  ),
  deleteContact: (offerId: number, contactId: number) =>
    request<void>(`/offers/${offerId}/contacts/${contactId}`, { method: 'DELETE' }),

  // events
  listEvents: (offerId: number) => request<{ events: Event[] }>(`/offers/${offerId}/events`),
  createEvent: (
    offerId: number,
    input: { type: EventType; description?: string; occurred_at?: string },
  ) =>
    request<{ event: Event; application_state: ApplicationState; state_changed: boolean }>(
      `/offers/${offerId}/events`,
      body('POST', input),
    ),
  updateEvent: (
    offerId: number,
    eventId: number,
    patch: { type?: EventType; description?: string | null; occurred_at?: string },
  ) => request<{ event: Event }>(`/offers/${offerId}/events/${eventId}`, body('PATCH', patch)),
  deleteEvent: (offerId: number, eventId: number) =>
    request<void>(`/offers/${offerId}/events/${eventId}`, { method: 'DELETE' }),

  // notes
  listNotes: (entityType: 'offer' | 'company', entityId: number) =>
    request<{ notes: Note[] }>(`/notes${queryString({ entity_type: entityType, entity_id: entityId })}`),
  createNote: (input: {
    entity_type: 'offer' | 'company'
    entity_id: number
    body: string
    pinned_event_id?: number | null
  }) => request<{ note: Note }>('/notes', body('POST', input)),
  updateNote: (id: number, patch: { body?: string; pinned_event_id?: number | null }) =>
    request<{ note: Note }>(`/notes/${id}`, body('PATCH', patch)),
  deleteNote: (id: number) => request<void>(`/notes/${id}`, { method: 'DELETE' }),

  // interview prep
  listInterviewEntries: () =>
    request<{ interview_entries: InterviewEntry[] }>('/interview-entries'),
  createInterviewEntry: (input: {
    question: string
    answer?: string
    category?: string | null
  }) => request<{ interview_entry: InterviewEntry }>('/interview-entries', body('POST', input)),
  updateInterviewEntry: (
    id: number,
    patch: {
      question?: string
      answer?: string
      category?: string | null
      display_order?: number | null
    },
  ) => request<{ interview_entry: InterviewEntry }>(`/interview-entries/${id}`, body('PATCH', patch)),
  deleteInterviewEntry: (id: number) =>
    request<void>(`/interview-entries/${id}`, { method: 'DELETE' }),

  // companies
  listCompanies: (query: { q?: string; limit?: number; offset?: number } = {}) =>
    request<CompanyList>(`/companies${queryString({ ...query })}`),
  getCompany: (id: number) => request<CompanyDetail>(`/companies/${id}`),
  createCompany: (input: { name: string; website?: string | null }) =>
    request<{ company: CompanyDetail['company'] }>('/companies', body('POST', input)),
  updateCompany: (id: number, patch: { name?: string; website?: string | null }) =>
    request<{ company: CompanyDetail['company'] }>(`/companies/${id}`, body('PATCH', patch)),
  deleteCompany: (id: number) => request<void>(`/companies/${id}`, { method: 'DELETE' }),
  mergeCompany: (id: number, intoId: number) =>
    request<{
      company: CompanyDetail['company']
      merged_company_id: number
      moved_offers: number
      moved_notes: number
    }>(`/companies/${id}/merge`, body('POST', { into_id: intoId })),
}

export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return `${err.message} (${err.code})`
  if (err instanceof Error) return err.message
  return String(err)
}
