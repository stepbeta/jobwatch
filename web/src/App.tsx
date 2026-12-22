import { useCallback, useEffect, useState } from 'react'
import { api, errorMessage } from './api'
import { Shell } from './components/Shell'
import { connectionMessage, useConnectionIssue } from './health'
import { CompanyPage } from './pages/CompanyPage'
import { Dashboard } from './pages/Dashboard'
import { DocumentsPage } from './pages/DocumentsPage'
import { IncompletePage } from './pages/IncompletePage'
import { InterviewPrepPage } from './pages/InterviewPrepPage'
import { JourneyPage } from './pages/JourneyPage'
import { OfferPage } from './pages/OfferPage'
import { OffersPage } from './pages/OffersPage'
import { SettingsPage } from './pages/SettingsPage'
import { SourcesPage } from './pages/SourcesPage'
import { useRoute } from './router'
import { routeTitle, useDocumentTitle } from './title'
import type { ScanResponse, Source } from './types'

export type NoticeKind = 'info' | 'success' | 'error'

export interface BatchScanOutcome {
  source: Source
  response?: ScanResponse
  error?: string
}

export interface NoticeAction {
  label: string
  onClick: () => void
}

export interface Toast {
  id: number
  kind: NoticeKind
  text: string
  action?: NoticeAction
}

let toastSeq = 0
const toastTTL = 8000

export default function App() {
  const route = useRoute()
  useDocumentTitle(routeTitle(route))
  const connectionIssue = useConnectionIssue()
  const [sources, setSources] = useState<Source[]>([])
  const [loadError, setLoadError] = useState('')
  const [toasts, setToasts] = useState<Toast[]>([])
  const [scanning, setScanning] = useState({ active: false, done: 0, total: 0 })
  const [refreshToken, setRefreshToken] = useState(0)
  const [incompleteCount, setIncompleteCount] = useState(0)

  const loadSources = useCallback(async () => {
    try {
      const r = await api.listSources()
      setSources(r.sources)
      setLoadError('')
    } catch (e) {
      setLoadError(errorMessage(e))
    }
  }, [])

  useEffect(() => {
    void loadSources()
  }, [loadSources])

  useEffect(() => {
    let cancelled = false
    api
      .listOffers({ incomplete: true, include_hidden: true, limit: 1 })
      .then((r) => {
        if (!cancelled) setIncompleteCount(r.total)
      })
      .catch(() => {
        // The dedicated page reports the error; the nav count is optional.
      })
    return () => {
      cancelled = true
    }
  }, [refreshToken])

  const refreshData = useCallback(() => setRefreshToken((t) => t + 1), [])

  const notify = useCallback((kind: NoticeKind, text: string, action?: NoticeAction) => {
    const id = ++toastSeq
    setToasts((prev) => [...prev, { id, kind, text, action }])
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, toastTTL)
  }, [])

  const scanOne = useCallback(async (id: number): Promise<ScanResponse> => {
    const r = await api.scanSource(id)
    setSources((prev) => prev.map((s) => (s.id === id ? r.source : s)))
    setRefreshToken((t) => t + 1)
    notify(
      r.result.error ? 'error' : 'success',
      r.result.error
        ? `${r.source.name}: ${r.result.error}`
        : `${r.source.name}: ${r.result.new} new, ${r.result.incomplete} incomplete, ${r.result.disappeared} disappeared`,
    )
    return r
  }, [notify])

  // scanBatch runs one scan at a time (the per-host rate limiter is shared)
  // and never aborts the remaining sources on a failure. Callers own the
  // aggregate toast; this helper only records per-source outcomes.
  const scanBatch = useCallback(async (targets: Source[]): Promise<BatchScanOutcome[]> => {
    if (targets.length === 0) return []
    const out: BatchScanOutcome[] = []
    setScanning({ active: true, done: 0, total: targets.length })
    for (const [i, s] of targets.entries()) {
      setScanning({ active: true, done: i, total: targets.length })
      try {
        const r = await api.scanSource(s.id)
        setSources((prev) => prev.map((x) => (x.id === s.id ? r.source : x)))
        out.push({ source: r.source, response: r })
      } catch (e) {
        out.push({ source: s, error: errorMessage(e) })
      }
    }
    setScanning({ active: false, done: targets.length, total: targets.length })
    await loadSources()
    setRefreshToken((t) => t + 1)
    return out
  }, [loadSources])

  return (
    <>
      <Shell route={route} incompleteCount={incompleteCount}>
        {connectionIssue && (
          <div className="error-box top-error" role="alert">
            {connectionMessage(connectionIssue, window.location.hostname)}
          </div>
        )}
        {loadError && <div className="error-box top-error">{loadError}</div>}

        {route.name === 'dashboard' && (
          <Dashboard
            refreshToken={refreshToken}
            onNotice={notify}
            sources={sources}
            onScanBatch={scanBatch}
            scanning={scanning.active}
          />
        )}
        {route.name === 'offers' && (
          <OffersPage refreshToken={refreshToken} onDataChanged={refreshData} onNotice={notify} />
        )}
        {route.name === 'sources' && (
          <SourcesPage
            sources={sources}
            onReload={loadSources}
            onScan={scanOne}
            onScanBatch={scanBatch}
            onNotice={notify}
            scanning={scanning.active}
          />
        )}
        {route.name === 'incomplete' && (
          <IncompletePage
            refreshToken={refreshToken}
            onDataChanged={refreshData}
            onNotice={notify}
          />
        )}
        {route.name === 'documents' && <DocumentsPage />}
        {route.name === 'offer' && <OfferPage id={route.id} onNotice={notify} />}
        {route.name === 'interviewPrep' && <InterviewPrepPage onNotice={notify} />}
        {route.name === 'journey' && <JourneyPage />}
        {route.name === 'settings' && <SettingsPage onNotice={notify} />}
        {route.name === 'company' && <CompanyPage id={route.id} onNotice={notify} />}
        {route.name === 'notfound' && (
          <div className="page">
            <div className="panel empty">Page not found. <a href="#/">Back to dashboard</a></div>
          </div>
        )}
      </Shell>

      <ToastStack
        toasts={toasts}
        onDismiss={(id) => setToasts((prev) => prev.filter((x) => x.id !== id))}
      />
    </>
  )
}

export function ToastStack({
  toasts,
  onDismiss,
}: {
  toasts: Toast[]
  onDismiss: (id: number) => void
}) {
  if (toasts.length === 0) return null
  return (
    <div className="toast-stack" aria-live="polite">
      {toasts.map((t) => (
        <div
          key={t.id}
          className={`toast toast-${t.kind}`}
          role={t.kind === 'error' ? 'alert' : 'status'}
        >
          <span>{t.text}</span>
          <div className="toast-actions">
            {t.action && (
              <button
                type="button"
                className="link-button"
                onClick={() => {
                  onDismiss(t.id)
                  t.action?.onClick()
                }}
              >
                {t.action.label}
              </button>
            )}
            <button
              type="button"
              className="link-button"
              aria-label="Dismiss notification"
              onClick={() => onDismiss(t.id)}
            >
              Dismiss
            </button>
          </div>
        </div>
      ))}
    </div>
  )
}
