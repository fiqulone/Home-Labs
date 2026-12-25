import { useState, type FormEvent } from 'react'
import { api, message, type Profile } from './api'
import { Mascot, mascots } from './Mascot'
import { Icon, Modal } from './ui'

type Props = {
  profiles: Profile[]
  active?: Profile
  onPick: (id: number) => void
  onChange: () => Promise<void>
  onClose: () => void
  onLogout: () => void
}

type Draft = { name: string; mascot: number; current: string; password: string; unlock: boolean }

export function Profiles({ profiles, active, onPick, onChange, onClose, onLogout }: Props) {
  const [locked, setLocked] = useState<Profile | null>(null)
  const [draft, setDraft] = useState<Draft | null>(null)
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  const reset = () => {
    setLocked(null)
    setDraft(null)
    setPassword('')
    setError('')
  }
  const select = async (p: Profile, value: string) => {
    try {
      await api(`/profiles/${p.id}/select`, 'POST', { password: value })
      onPick(p.id)
    } catch (e) {
      setPassword('')
      setError(message(e))
    }
  }
  const save = async (e: FormEvent) => {
    e.preventDefault()
    try {
      await api(`/profiles/${active!.id}`, 'PUT', draft)
      await onChange()
      reset()
    } catch (err) {
      setError(message(err))
    }
  }
  const change = <K extends keyof Draft>(k: K, v: Draft[K]) => setDraft(d => d && { ...d, [k]: v })
  const title = locked ? `Password ${locked.name}` : draft ? 'Ubah profil saya' : 'Siapa yang menonton?'

  return (
    <Modal id="people" label="Pilih profil" onClose={locked || draft ? reset : onClose}>
      <h2>{title}</h2>
      {locked && (
        <form id="pform" onSubmit={e => { e.preventDefault(); select(locked, password) }}>
          <label>
            Password profil
            <input type="password" autoComplete="off" autoFocus required value={password} onChange={e => setPassword(e.target.value)} />
          </label>
          <p className="notice" role="alert">{error}</p>
          <div className="actions">
            <button className="btn main">Buka</button>
            <button type="button" className="btn" onClick={reset}>Batal</button>
          </div>
        </form>
      )}
      {draft && active && (
        <form id="pform" onSubmit={save}>
          <label>
            Nama profil
            <input maxLength={16} autoComplete="off" required value={draft.name} onChange={e => change('name', e.target.value)} />
          </label>
          <div className="mpick" role="group" aria-label="Pilih maskot">
            {mascots.map((m, i) => (
              <button type="button" key={m.name} aria-pressed={draft.mascot === i} onClick={() => change('mascot', i)}>
                <Mascot index={i} />
                <small>{m.name}</small>
              </button>
            ))}
          </div>
          {!active.kid && (
            <>
              {active.locked && (
                <label>
                  Password lama
                  <input type="password" autoComplete="off" value={draft.current} onChange={e => change('current', e.target.value)} />
                </label>
              )}
              <label>
                Password baru
                <input type="password" autoComplete="new-password" minLength={4} maxLength={32} placeholder="Kosongkan kalau tidak diubah" value={draft.password} onChange={e => change('password', e.target.value)} />
              </label>
              {active.locked && (
                <label className="kid">
                  <input type="checkbox" checked={draft.unlock} onChange={e => change('unlock', e.target.checked)} />
                  Hapus password
                </label>
              )}
            </>
          )}
          <p className="notice" role="alert">{error}</p>
          <div className="actions">
            <button className="btn main">Simpan</button>
            <button type="button" className="btn" onClick={reset}>Batal</button>
          </div>
        </form>
      )}
      {!locked && !draft && (
        <>
          <div className="faces">
            {profiles.map(p => (
              <button key={p.id} onClick={() => (p.locked ? setLocked(p) : select(p, ''))}>
                <i><Mascot index={p.mascot} /></i>
                <span>{p.name}</span>
                <small>{p.locked ? 'Terkunci' : p.kid ? 'Anak' : mascots[p.mascot]?.name}</small>
              </button>
            ))}
          </div>
          <p className="notice" role="alert">{error}</p>
          <div className="actions">
            {active && (
              <>
                <button className="btn" onClick={() => setDraft({ name: active.name, mascot: active.mascot, current: '', password: '', unlock: false })}>Ubah profil saya</button>
                <button className="btn" onClick={onClose}>Tutup</button>
              </>
            )}
            <button className="btn" onClick={onLogout} aria-label="Keluar dari akun keluarga"><Icon name="logout" />Keluar akun</button>
          </div>
        </>
      )}
    </Modal>
  )
}
