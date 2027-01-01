const PATHS = {
  close: 'M6 6l12 12M18 6L6 18',
  upload: 'M12 16V5M7 10l5-5 5 5M5 20h14',
  play: 'M8 5l11 7-11 7z',
  pause: 'M8 5v14M16 5v14',
  stop: 'M6 6h12v12H6z',
  volume: 'M4 9v6h4l5 4V5L8 9zM16 9a4 4 0 0 1 0 6M19 6a8 8 0 0 1 0 12',
  expand: 'M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5',
  compress: 'M9 4v5H4M20 9h-5V4M15 20v-5h5M4 15h5v5',
  next: 'M9 5l7 7-7 7',
  guitar: 'M20 4l-8 8M18 3l3 3M12 12c-1-2-4-1-4 1-3 0-5 2-4 5s4 4 6 2c1-1 1-2 1-3 2 0 3-3 1-5M7.500 16.500l.01.01',
  bass: 'M21 3L11 13M16 4l1 1M19 7l1 1M11 13l-3-2c-1 2-2 2-4 3s-1 4 1 5 4 2 5-1 1-2 3-3zM7 17l.01.01',
  drums: 'M4 11c0-1.700 3.600-3 8-3s8 1.300 8 3-3.600 3-8 3-8-1.300-8-3v6c0 1.700 3.600 3 8 3s8-1.300 8-3v-6M7 3l4 5M17 3l-4 5',
  keys: 'M3 5h18v14H3zM9 13v6M15 13v6M7 5v8h4V5M13 5v8h4V5',
  vocals: 'M12 3a3 3 0 0 1 3 3v5a3 3 0 0 1-6 0V6a3 3 0 0 1 3-3M6 11a6 6 0 0 0 12 0M12 17v4M9 21h6',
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
  gamepad: 'M7 8h10a4 4 0 0 1 4 4l.5 4a2.500 2.500 0 0 1-4.500 1.800L15.500 16h-7L7 17.800A2.500 2.500 0 0 1 2.500 16L3 12a4 4 0 0 1 4-4M8 10.500v3M6.500 12h3M16 11h.01M17.500 13h.01',
  Library: 'M5 4v16M10 4v16M15 5l4 14',
  Setlists: 'M4 6h16M4 11h10M4 16h6M20 11v7M20 18a2 2 0 1 1-2-2h2',
  up: 'M6 15l6-6 6 6',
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
