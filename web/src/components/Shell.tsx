import type { ReactNode } from 'react'
import type { Route } from '../router'
import { BrandMark } from './BrandMark'
import { GithubIcon } from './icons'
import { ThemeControl } from './ThemeControl'

const SOURCE_REPOSITORY = 'https://github.com/stepbeta/jobwatch'

// Section identifies the sidebar entry a route belongs to. Detail pages
// (offer and company) belong to Offers.
export type Section =
  | 'dashboard'
  | 'offers'
  | 'incomplete'
  | 'sources'
  | 'documents'
  | 'interviewPrep'
  | 'journey'
  | 'settings'

export function activeSection(route: Route): Section | null {
  switch (route.name) {
    case 'dashboard':
      return 'dashboard'
    case 'offers':
    case 'offer':
    case 'company':
      return 'offers'
    case 'incomplete':
      return 'incomplete'
    case 'sources':
      return 'sources'
    case 'documents':
      return 'documents'
    case 'interviewPrep':
      return 'interviewPrep'
    case 'journey':
      return 'journey'
    case 'settings':
      return 'settings'
    default:
      return null
  }
}

interface NavItem {
  section: Section
  href: string
  label: string
}

const NAV_ITEMS: NavItem[] = [
  { section: 'dashboard', href: '#/', label: 'Dashboard' },
  { section: 'offers', href: '#/offers', label: 'Offers' },
  { section: 'incomplete', href: '#/incomplete', label: 'Incomplete' },
  { section: 'sources', href: '#/sources', label: 'Sources' },
  { section: 'documents', href: '#/documents', label: 'Documents' },
  { section: 'interviewPrep', href: '#/interview-prep', label: 'Interview prep' },
  { section: 'journey', href: '#/journey', label: 'Your journey' },
  { section: 'settings', href: '#/settings', label: 'Settings' },
]

export function Shell({
  route,
  incompleteCount,
  children,
}: {
  route: Route
  incompleteCount: number
  children: ReactNode
}) {
  const active = activeSection(route)
  return (
    <>
      <header className="app-header">
        <a className="brand" href="#/">
          <BrandMark />
          <span>JobWatch</span>
        </a>
        <span className="spacer" />
        <div className="header-controls">
          <a
            className="icon-button"
            href={SOURCE_REPOSITORY}
            target="_blank"
            rel="noreferrer"
            aria-label="View source on GitHub"
            title="View source on GitHub"
          >
            <GithubIcon />
          </a>
          <ThemeControl />
        </div>
      </header>
      <div className="app-body">
        <nav className="sidebar" aria-label="Sections">
          <div className="sidebar-inner">
            {NAV_ITEMS.map((item) => {
              const current = active === item.section
              return (
                <a
                  key={item.section}
                  href={item.href}
                  className={current ? 'active' : undefined}
                  aria-current={current ? 'page' : undefined}
                >
                  <span>{item.label}</span>
                  {item.section === 'incomplete' && incompleteCount > 0 && (
                    <span
                      className="nav-count"
                      aria-label={`${incompleteCount} incomplete offers`}
                    >
                      {incompleteCount}
                    </span>
                  )}
                </a>
              )
            })}
          </div>
        </nav>
        <main>{children}</main>
      </div>
    </>
  )
}
