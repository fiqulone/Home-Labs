export type Video = {
  id: string
  path?: string
  title: string
  description: string
  genre: string
  type: 'film' | 'serial'
  year: number
  series: string
  episode: number
  kid: boolean
  published: boolean
  private: boolean
  duration: number
  width: number
  height: number
  status: 'ready' | 'queued' | 'processing' | 'error'
  error?: string
  version: number
  position: number
  favorite: boolean
}

export type Profile = { id: number; name: string; mascot: number; kid: boolean; private: boolean; main: boolean; locked: boolean }

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

export async function api<T = void>(path: string, method = 'GET', data?: unknown): Promise<T> {
  const form = data instanceof FormData
  const res = await fetch('/api' + path, {
    method,
    headers: data && !form ? { 'Content-Type': 'application/json' } : undefined,
    body: data ? (form ? data : JSON.stringify(data)) : undefined
  })
  if (!res.ok) {
    const info = await res.json().catch(() => null)
    throw new ApiError(res.status, info?.error ?? 'Server tidak bisa dihubungi')
  }
  const type = res.headers.get('Content-Type') ?? ''
  return (type.includes('json') ? res.json() : undefined) as Promise<T>
}

export const cover = (v: Video, kind: 'poster' | 'backdrop') => `/api/covers/${v.id}/${kind}?v=${v.version}`

export const quality = (v: Video) => (v.width >= 3800 ? '4K' : v.width >= 1900 ? '1080p' : v.width >= 1200 ? '720p' : `${v.height}p`)

export const clock = (value: number) => {
  const s = Math.max(0, Math.floor(value || 0))
  const h = Math.floor(s / 3600)
  const m = Math.floor(s / 60) % 60
  const c = String(s % 60).padStart(2, '0')
  return h ? `${h}:${String(m).padStart(2, '0')}:${c}` : `${m}:${c}`
}

export const length = (seconds: number) => {
  const m = Math.max(1, Math.round(seconds / 60))
  return m >= 60 ? `${Math.floor(m / 60)} j ${m % 60} m` : `${m} menit`
}

export const message = (e: unknown) => (e instanceof Error ? e.message : 'Terjadi kesalahan')
