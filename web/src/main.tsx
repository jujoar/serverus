import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App'
import { initTheme } from './hooks/useTheme'
import { applyUiScale } from './hooks/useUiScale'
import { initLocale } from './i18n'
import './index.css'

applyUiScale()
initTheme()
initLocale()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
