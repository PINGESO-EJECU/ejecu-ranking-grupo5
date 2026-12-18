import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useState } from 'react'
import { PaginaRentabilidad } from './rentabilidad/PaginaRentabilidad'

export function App() {
  const [cliente] = useState(
    () =>
      new QueryClient({
        defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
      }),
  )
  const baseUrl = import.meta.env.VITE_API_URL?.trim() ?? ''
  const ubicacion = typeof window === 'undefined' ? undefined : window.location
  const esDemo = Boolean(
    import.meta.env.DEV &&
    (import.meta.env.VITE_USE_MOCKS === 'true' ||
      (ubicacion && new URLSearchParams(ubicacion.search).has('mocks'))),
  )
  return (
    <QueryClientProvider client={cliente}>
      <PaginaRentabilidad baseUrl={baseUrl} modoDemo={esDemo} />
    </QueryClientProvider>
  )
}
