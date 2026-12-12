import type { ReactNode } from 'react'
import type { Route } from '../router'
import { BrandMark } from './BrandMark'
import { GithubIcon, NavIcon } from './icons'
import type { NavIconName } from './icons'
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
  icon: NavIconName
}

const NAV_ITEMS: NavItem[] = [
  { section: 'dashboard', href: '#/', label: 'Dashboard', icon: 'dashboard' },
  { section: 'offers', href: '#/offers', label: 'Offers', icon: 'offers' },
  { section: 'incomplete', href: '#/incomplete', label: 'Incomplete', icon: 'incomplete' },
  { section: 'sources', href: '#/sources', label: 'Sources', icon: 'sources' },
  { section: 'documents', href: '#/documents', label: 'Documents', icon: 'documents' },
  { section: 'interviewPrep', href: '#/interview-prep', label: 'Interview prep', icon: 'interview' },
  { section: 'journey', href: '#/journey', label: 'Your journey', icon: 'journey' },
  { section: 'settings', href: '#/settings', label: 'Settings', icon: 'settings' },
]

const INCOMPLETE_COUNT_ID = 'sidebar-incomplete-count'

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
                  aria-label={item.label}
                  aria-describedby={
                    item.section === 'incomplete' && incompleteCount > 0
                      ? INCOMPLETE_COUNT_ID
                      : undefined
                  }
                >
                  <span className="nav-label">
                    <NavIcon name={item.icon} />
                    <span>{item.label}</span>
                  </span>
                  {item.section === 'incomplete' && incompleteCount > 0 && (
                    <span
                      id={INCOMPLETE_COUNT_ID}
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
