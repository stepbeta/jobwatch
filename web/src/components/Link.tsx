import type { ReactNode } from 'react'

export function Link({
  to,
  children,
  className,
  ariaLabel,
  title,
}: {
  to: string
  children: ReactNode
  className?: string
  ariaLabel?: string
  title?: string
}) {
  return (
    <a href={`#${to}`} className={className} aria-label={ariaLabel} title={title}>
      {children}
    </a>
  )
}
