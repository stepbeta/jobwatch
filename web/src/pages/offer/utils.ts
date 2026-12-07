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
