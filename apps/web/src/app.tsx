import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useState } from 'react'
import { Ejemplos } from './componentes/ejemplos'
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
  if (ubicacion?.pathname.replace(/\/$/, '') === '/rentabilidad') {
    return (
      <QueryClientProvider client={cliente}>
        <PaginaRentabilidad baseUrl={baseUrl} modoDemo={esDemo} />
      </QueryClientProvider>
    )
  }
  return (
    <QueryClientProvider client={cliente}>
      <main className="mx-auto min-h-screen max-w-5xl space-y-8 px-4 py-10">
        <header>
          <h1>Entorno técnico PINGESO</h1>
          <p>Contrato funcional pendiente de definición por el equipo.</p>
          <p>Los ejemplos siguientes pertenecen únicamente a la plantilla técnica.</p>
        </header>
        <a
          className="inline-block underline"
          href={esDemo ? '/rentabilidad?mocks=1' : '/rentabilidad'}
        >
          Ver ranking y rentabilidad
        </a>
        <Ejemplos baseUrl={baseUrl} />
      </main>
    </QueryClientProvider>
  )
}
