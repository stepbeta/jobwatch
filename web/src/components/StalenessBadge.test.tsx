import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { StalenessBadge } from './StalenessBadge'

describe('StalenessBadge', () => {
  it('renders a warning with a state-clock tooltip', () => {
    render(
      <StalenessBadge
        staleness={{ level: 'warn', days: 14, clock: 'state' }}
        state="applied"
      />,
    )
    const badge = screen.getByLabelText('Warn: Applied for 14 days')
    expect(badge.textContent).toBe('Warn')
    expect(badge.className).toContain('staleness-warn')
  })

  it('renders a stale warning with an activity-clock tooltip', () => {
    render(
      <StalenessBadge
        staleness={{ level: 'stale', days: 9, clock: 'activity' }}
        state="interview"
      />,
    )
    const badge = screen.getByLabelText('Stale: No activity for 9 days')
    expect(badge.textContent).toBe('Stale')
    expect(badge.className).toContain('staleness-stale')
  })

  it('renders nothing at ok', () => {
    const { container } = render(
      <StalenessBadge staleness={{ level: 'ok', days: 0, clock: '' }} state="applied" />,
    )
    expect(container.innerHTML).toBe('')
  })
})
