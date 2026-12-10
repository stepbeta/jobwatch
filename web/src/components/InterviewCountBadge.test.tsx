import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { InterviewCountBadge } from './InterviewCountBadge'

describe('InterviewCountBadge', () => {
  it('renders the count for an interviewing offer', () => {
    const { container } = render(<InterviewCountBadge count={2} state="interview" />)
    const badge = screen.getByLabelText('2 interviews recorded')
    expect(badge.textContent).toBe('2')
    expect(badge.getAttribute('title')).toBe('2 interviews recorded')
    expect(container.querySelector('svg')).not.toBeNull()
  })

  it('uses the singular label for one interview', () => {
    render(<InterviewCountBadge count={1} state="interview" />)
    expect(screen.getByLabelText('1 interview recorded').textContent).toBe('1')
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
