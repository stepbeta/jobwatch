import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { fmtDateTime } from '../format'
import { InterviewCountBadge } from './InterviewCountBadge'

describe('InterviewCountBadge', () => {
  it('renders one tally bar per interview and lists the dates', () => {
    const dates = ['2026-12-09T10:00:00Z', '2026-12-12T14:00:00Z']
    render(<InterviewCountBadge count={2} dates={dates} state="interview" />)
    const badge = screen.getByLabelText('2 interviews recorded')
    expect(badge.textContent).toBe('II')
    const title = badge.getAttribute('title') ?? ''
    const first = fmtDateTime(dates[0])
    const second = fmtDateTime(dates[1])
    expect(title).toContain('Interview dates:')
    expect(title).toContain(first)
    expect(title).toContain(second)
    expect(title.indexOf(first)).toBeLessThan(title.indexOf(second))
  })

  it('renders one bar for a single interview', () => {
    render(<InterviewCountBadge count={1} dates={['2026-12-12T14:00:00Z']} state="interview" />)
    expect(screen.getByLabelText('1 interview recorded').textContent).toBe('I')
  })

  it('falls back to the count when dates are missing', () => {
    render(<InterviewCountBadge count={2} state="interview" />)
    expect(screen.getByLabelText('2 interviews recorded').getAttribute('title')).toBe(
      '2 interviews recorded',
    )
  })

  it('renders nothing outside the interview state', () => {
    const { container } = render(<InterviewCountBadge count={2} state="applied" />)
    expect(container.innerHTML).toBe('')
  })

  it('renders nothing when the count is zero', () => {
    const { container } = render(<InterviewCountBadge count={0} state="interview" />)
    expect(container.innerHTML).toBe('')
  })
})
