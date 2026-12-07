import { useEffect, useLayoutEffect, useRef, useState } from 'react'

// Roughly four lines of average prose. Used when the environment cannot
// measure layout (jsdom, print-to-text) or before the first measurement.
const FALLBACK_OVERFLOW_CHARS = 280

// Renders text in a fixed-height preview. The toggle only appears when the
// content really overflows: measured with scrollHeight/clientHeight, or by the
// character-count fallback when no layout is available.
export function ClampedText({ text }: { text: string }) {
  const [expanded, setExpanded] = useState(false)
  const [overflows, setOverflows] = useState(() => text.length > FALLBACK_OVERFLOW_CHARS)
  const body = useRef<HTMLParagraphElement>(null)
  const previousText = useRef(text)

  // A changed text starts collapsed again; the first render keeps the
  // measured result.
  useEffect(() => {
    if (previousText.current === text) return
    previousText.current = text
    setExpanded(false)
    setOverflows(text.length > FALLBACK_OVERFLOW_CHARS)
  }, [text])

  useLayoutEffect(() => {
    const el = body.current
    if (!el || expanded) return
    const measure = () => {
      // clientHeight is 0 when the browser has not laid the element out
      // (jsdom); keep the character fallback in that case.
      if (el.clientHeight === 0) return
      setOverflows(el.scrollHeight > el.clientHeight + 1)
    }
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [text, expanded])

  return (
    <div className="clamped-text">
      <p ref={body} className={`clamped-text-body${expanded ? ' is-expanded' : ''}`}>
        {text}
      </p>
      {overflows && (
        <button type="button" className="link-button" onClick={() => setExpanded((open) => !open)}>
          {expanded ? 'Show less' : 'Show more'}
        </button>
      )}
    </div>
  )
}
