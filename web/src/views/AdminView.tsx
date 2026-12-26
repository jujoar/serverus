import { useState } from 'react'
import type { User } from '../api'
import AccessRequests from './admin/AccessRequests'
import SongRequests from './admin/SongRequests'
import Users from './admin/Users'

const SECTIONS = ['Song Requests', 'Access Requests', 'Users'] as const

export default function AdminView({ user }: { user: User }) {
  const [section, setSection] = useState<(typeof SECTIONS)[number]>('Song Requests')
  return (
    <section className="flex flex-col gap-3">
      <div className="flex gap-1" role="group" aria-label="Admin section">
        {SECTIONS.map((name) => (
          <button key={name} className={`flex-1 text-sm ${section === name ? 'btn-primary' : 'btn-secondary'}`} aria-pressed={section === name} onClick={() => setSection(name)}>
            {name}
          </button>
        ))}
      </div>
      {section === 'Song Requests' && <SongRequests />}
      {section === 'Access Requests' && <AccessRequests />}
      {section === 'Users' && <Users selfId={user.id} />}
    </section>
  )
}
