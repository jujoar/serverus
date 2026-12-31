const PATHS = {
  close: 'M6 6l12 12M18 6L6 18',
  bell: 'M6 9a6 6 0 0 1 12 0c0 6 2 7 2 7H4s2-1 2-7M10 20a2 2 0 0 0 4 0',
  phone: 'M8 3h8a1 1 0 0 1 1 1v16a1 1 0 0 1-1 1H8a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1M11 18h2',
  logout: 'M9 4H5v16h4M15 8l4 4-4 4M19 12H9',
  menu: 'M4 7h16M4 12h16M4 17h16',
  back: 'M15 5l-7 7 7 7',
  settings: 'M10.3 3h3.4l.5 2.6 1.6.7L18 4.8 19.2 6l-1.5 2.2.7 1.6 2.6.5v3.4l-2.6.5-.7 1.6 1.5 2.2-1.2 1.2-2.2-1.5-1.6.7-.5 2.6h-3.4l-.5-2.6-1.6-.7L6 19.2 4.8 18l1.5-2.2-.7-1.6-2.6-.5v-3.4l2.6-.5.7-1.6L4.8 6 6 4.8l2.2 1.5 1.6-.7zM12 9a3 3 0 1 1 0 6 3 3 0 0 1 0-6',
  check: 'M5 12l5 5L19 7',
  chevron: 'M6 9l6 6 6-6',
  intensity: 'M5 20v-5M12 20v-10M19 20V4',
  filter: 'M4 5h16l-6 8v5l-4 2v-7z',
  note: 'M9 18V5l11-2v13M9 18a3 3 0 1 1-6 0 3 3 0 0 1 6 0M20 16a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
  globe: 'M12 3a9 9 0 1 1 0 18 9 9 0 0 1 0-18M3 12h18M12 3c-6 5-6 13 0 18M12 3c6 5 6 13 0 18',
  key: 'M8 11a4 4 0 1 1 0 8 4 4 0 0 1 0-8M11 12l8-8M16 7l3 3',
  refresh: 'M19 12a7 7 0 1 1-2-5M19 3v5h-5',
  warning: 'M12 4l9 16H3zM12 10v4M12 17v.5',
  Library: 'M5 4v16M10 4v16M15 5l4 14',
  Search: 'M11 5a6 6 0 1 1 0 12 6 6 0 0 1 0-12M16 16l4 4',
  Downloads: 'M12 4v11M7 11l5 5 5-5M5 20h14',
  Recent: 'M12 4a8 8 0 1 1 0 16 8 8 0 0 1 0-16M12 8v4l3 2',
  Network: 'M12 4v6M12 10l-6 7M12 10l6 7M12 4h.01M6 18h.01M18 18h.01',
  Admin: 'M12 3l8 3v5c0 5-4 8-8 10-4-2-8-5-8-10V6z',
}

export type IconName = keyof typeof PATHS

export default function Icon({ name, className = 'size-5' }: { name: IconName; className?: string }) {
  return (
    <svg aria-hidden viewBox="0 0 24 24" className={`shrink-0 ${className}`} fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d={PATHS[name]} />
    </svg>
  )
}
