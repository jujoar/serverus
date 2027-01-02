// The community catalog and the video tools (internal/server).
import type { CatalogPage, CatalogQuery, CatalogRefresh, CatalogSheet, CatalogTarget, ToolsStatus } from './catalogTypes'
import { call } from './http'
import type { Download } from './types'

const CATALOG = '/api/visuals/catalog'
const TOOLS = '/api/visuals/tools'
// The server downloads nothing without this.
const CONFIRMED = { confirm: true }

export const catalogApi = {
  catalog: ({ view, q, owned, target, page }: CatalogQuery) => {
    const params = new URLSearchParams({ view, page: String(page) })
    if (q) params.set('q', q)
    if (owned && view === 'videos') params.set('owned', '1')
    if (target && view === 'links') params.set('target', target)
    return call<CatalogPage>('GET', `${CATALOG}?${params}`)
  },
  addSheet: (url: string) => call<CatalogSheet>('POST', `${CATALOG}/sheets`, { url }),
  refreshCatalog: () => call<CatalogRefresh>('POST', `${CATALOG}/refresh`),
  removeSheet: (id: string) => call<{ id: string }>('DELETE', `${CATALOG}/sheets/${encodeURIComponent(id)}`),
  downloadCatalogItem: (id: string, target: CatalogTarget | '') =>
    call<Download>('POST', `${CATALOG}/items/${encodeURIComponent(id)}/download`, { target }),

  toolsStatus: () => call<ToolsStatus>('GET', `${TOOLS}/status`),
  installTools: () => call<ToolsStatus>('POST', `${TOOLS}/install`, CONFIRMED),
  updateTools: () => call<ToolsStatus>('POST', `${TOOLS}/update`, CONFIRMED),
  removeTools: () => call<ToolsStatus>('DELETE', TOOLS),
}
