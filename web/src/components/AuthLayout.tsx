import Brand from './Brand'

/** The centered column of the signed-out screens. */
export default function AuthLayout({ title, children }: { title?: string; children: React.ReactNode }) {
  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-sm flex-col justify-center gap-4 p-4">
      <div className="mb-2 flex flex-col items-center gap-3 text-center">
        <h1><Brand large /></h1>
        {title && <h2 className="eyebrow">{title}</h2>}
      </div>
      {children}
    </main>
  )
}
