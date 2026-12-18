import { handlersRentabilidad } from './rentabilidad'

const origen = typeof window === 'undefined' ? 'http://localhost' : window.location.origin

export const handlers = [
  ...handlersRentabilidad(
    import.meta.env.VITE_API_URL?.trim().replace(/\/$/, '') || origen,
  ),
]
