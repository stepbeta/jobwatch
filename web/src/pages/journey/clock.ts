import { localDay } from '../../format'

const DAY_MS = 24 * 60 * 60 * 1000

// Calendar days are handled as YYYY-MM-DD strings at local noon/midnight so
// a daylight-saving change can never skip or repeat a step.

export function addDays(day: string, delta: number): string {
  const [year, month, date] = day.split('-').map(Number)
  const moved = new Date(Date.UTC(year, month - 1, date + delta))
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${moved.getUTCFullYear()}-${pad(moved.getUTCMonth() + 1)}-${pad(moved.getUTCDate())}`
}

export function daysBetween(first: string, last: string): number {
  const utc = (day: string) => {
    const [year, month, date] = day.split('-').map(Number)
    return Math.floor(Date.UTC(year, month - 1, date) / DAY_MS)
  }
  return utc(last) - utc(first)
}

// endOfDay is the inclusive cursor instant for a calendar day, matching the
// server's local-day cutoff for `to`.
export function endOfDay(day: string): Date {
  return new Date(`${day}T23:59:59.999`)
}

// milestoneDay is the local calendar day of a stored UTC instant, the same
// bucket the page labels.
export function milestoneDay(iso: string): string {
  return localDay(new Date(iso))
}
