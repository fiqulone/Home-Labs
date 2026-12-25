import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { api, message } from './api'

const paths: Record<string, ReactNode> = {
  home: <path d="M3 11l9-7 9 7v9h-6v-6H9v6H3z" />,
  film: <><rect x="3" y="4" width="18" height="16" rx="3" /><path d="M8 4v16M16 4v16M3 12h18" /></>,
  tv: <><rect x="3" y="7" width="18" height="13" rx="3" /><path d="M8 3l4 4 4-4" /></>,
  heart: <path d="M12 20s-8-4.8-8-10.5A4.5 4.5 0 0112 7a4.5 4.5 0 018 2.5C20 15.2 12 20 12 20z" />,
  play: <path d="M7 4.5l13 7.5-13 7.5z" fill="currentColor" />,
  pause: <path d="M8 5v14M16 5v14" strokeWidth="3.4" />,
  close: <path d="M6 6l12 12M18 6L6 18" />,
  back: <path d="M11 7L6 12l5 5M6 12h9a4 4 0 010 8" />,
  fwd: <path d="M13 7l5 5-5 5M18 12H9a4 4 0 000 8" />,
  next: <path d="M5 5l10 7-10 7zM18 5v14" fill="currentColor" />,
  full: <path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5" />,
  sound: <path d="M4 9v6h4l5 4V5L8 9zM17 8a6 6 0 010 8" />,
  mute: <path d="M4 9v6h4l5 4V5L8 9zM17 9l5 6M22 9l-5 6" />,
  search: <><circle cx="11" cy="11" r="7" /><path d="M20 20l-4-4" /></>,
  grid: <path d="M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z" />,
  plus: <path d="M12 5v14M5 12h14" />,
  users: <><circle cx="9" cy="8" r="4" /><path d="M2 21c0-8 14-8 14 0M17 4a4 4 0 010 8M22 20c0-3-2-5-4-6" /></>,
  gear: <><path d="M4 7h10M18 7h2M4 17h2M10 17h10" /><circle cx="16" cy="7" r="2.5" /><circle cx="8" cy="17" r="2.5" /></>,
  folder: <path d="M3 6h6l2 3h10v10H3z" />,
  chev: <path d="M15 5l-7 7 7 7" />,
  down: <path d="M6 9l6 6 6-6" />,
  check: <path d="M5 12.5l4.5 4.5L19 7.5" />,
  rw: <path d="M11 6l-8 6 8 6zM21 6l-8 6 8 6z" fill="currentColor" />,
  fw: <path d="M3 6l8 6-8 6zM13 6l8 6-8 6z" fill="currentColor" />,
  restart: <path d="M5 5v14M20 5L9 12l11 7z" fill="currentColor" />,
  exitfull: <path d="M4 9h5V4M20 9h-5V4M4 15h5v5M20 15h-5v5" />,
  lock: <><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></>,
  logout: <><path d="M10 5H6a2 2 0 00-2 2v10a2 2 0 002 2h4" /><path d="M14 8l4 4-4 4M18 12H9" /></>
}

export function Icon({ name }: { name: string }) {
  return (
    <svg className="i" viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
      {paths[name]}
    </svg>
  )
}

export function Modal({ id, label, onClose, children }: { id?: string; label: string; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current!
    if (!d.open) d.showModal()
  }, [])
  return (
    <dialog
      ref={ref}
      id={id}
      aria-label={label}
      onCancel={e => {
        e.preventDefault()
        onClose()
      }}
    >
      {children}
    </dialog>
  )
}

export function Login({ title, admin, onDone }: { title: string; admin?: boolean; onDone: () => void }) {
  const [error, setError] = useState('')
  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const data = Object.fromEntries(new FormData(e.currentTarget))
    try {
      await api(admin ? '/auth/admin' : '/auth/login', 'POST', data)
      onDone()
    } catch (err) {
      setError(message(err))
    }
  }
  return (
    <div className="center">
      <form className="login" onSubmit={submit}>
        <h1>{title}</h1>
        {!admin && (
          <label>
            Nama pengguna
            <input name="username" autoComplete="username" autoCapitalize="none" spellCheck={false} required />
          </label>
        )}
        <label>
          {admin ? 'Kata sandi admin' : 'Kata sandi'}
          <input name="password" type="password" autoComplete="current-password" required />
        </label>
        <button className="btn main">Masuk</button>
        <p className="notice" role="alert">{error}</p>
      </form>
    </div>
  )
}
