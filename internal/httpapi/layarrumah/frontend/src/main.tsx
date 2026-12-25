import { StrictMode, Suspense, lazy } from 'react'
import { createRoot } from 'react-dom/client'

const Page = location.pathname.startsWith('/admin') ? lazy(() => import('./Admin')) : lazy(() => import('./Family'))

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Suspense>
      <Page />
    </Suspense>
  </StrictMode>
)
