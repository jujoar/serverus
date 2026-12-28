import type { SetupForm } from '../../hooks/useSetupForm'

export default function AdminFields({ form, required }: { form: SetupForm; required: boolean }) {
  return (
    <>
      <label className="field">
        Admin username
        <input className="input" required={required} maxLength={32} autoComplete="username" autoCapitalize="none" value={form.username} onChange={(e) => form.setUsername(e.target.value)} />
      </label>
      <label className="field">
        Admin password (at least 8 characters)
        <input className="input" type="password" required={required} minLength={8} autoComplete="new-password" value={form.password} onChange={(e) => form.setPassword(e.target.value)} />
      </label>
    </>
  )
}
