export function hostname(url: string): string {
  try {
    return new URL(url).hostname
  } catch {
    return url
  }
}

export function sourceSummary(sources: string[]): string {
  return sources.length > 0 ? sources.join(' · ') : 'No source'
}

// Per-offer dismissal of possible-duplicate suggestions, mirroring the
// company page: browser-local, advisory, and never a data change.
function dismissedKey(offerID: number): string {
  return `jobwatch.dismissed-offer-duplicates:${offerID}`
}

export function readDismissedDuplicates(offerID: number): number[] {
  try {
    const raw = window.localStorage.getItem(dismissedKey(offerID))
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter((v): v is number => typeof v === 'number')
  } catch {
    return []
  }
}

export function writeDismissedDuplicates(offerID: number, ids: number[]): void {
  try {
    window.localStorage.setItem(dismissedKey(offerID), JSON.stringify(ids))
  } catch {
    // localStorage may be unavailable; the suggestion is simply shown again.
  }
}
