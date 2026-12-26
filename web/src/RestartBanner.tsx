export default function RestartBanner() {
  return (
    <div role="status" className="rounded-lg border border-warning bg-surface p-3 text-warning">
      <strong>Restart required.</strong> Stop and start Serverus to apply the new settings, then reload this page.
    </div>
  )
}
