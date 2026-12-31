import type { SetupForm } from '../../hooks/useSetupForm'
import { t } from '../../i18n'

export default function AdminFields({ form, required }: { form: SetupForm; required: boolean }) {
  return (
    <>
      <label className="field">
        {t('admin.username')}
        <input className="input" required={required} maxLength={32} autoComplete="username" autoCapitalize="none" value={form.username} onChange={(e) => form.setUsername(e.target.value)} />
      </label>
      <label className="field">
        {t('admin.password')}
        <input className="input" type="password" required={required} minLength={8} autoComplete="new-password" value={form.password} onChange={(e) => form.setPassword(e.target.value)} />
      </label>
    </>
  )
}
