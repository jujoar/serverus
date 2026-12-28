import type { SetupForm } from '../../hooks/useSetupForm'
import AdminFields from './AdminFields'

export default function AdminStep({ form }: { form: SetupForm }) {
  return <AdminFields required form={form} />
}
