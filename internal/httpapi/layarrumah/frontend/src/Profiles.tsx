import { useState, type FormEvent } from 'react'
import { api, message, type Profile } from './api'
import { Mascot, mascots } from './Mascot'
import { Icon, Modal } from './ui'

type Props = {
  profiles: Profile[]
  onPick: (p: Profile) => void
  onChange: () => Promise<void>
  onLogout: () => Promise<void>
  leaving: boolean
  onClose: () => void
}

export function Profiles({ profiles, onPick, onChange, onLogout, leaving, onClose }: Props) {
  const [managing, setManaging] = useState(false)
  const [editing, setEditing] = useState<Partial<Profile> | null>(null)
  const [error, setError] = useState('')

  const run = async (job: () => Promise<unknown>) => {
    try {
      await job()
      await onChange()
      setEditing(null)
      setError('')
    } catch (e) {
      setError(message(e))
    }
  }
  const save = (e: FormEvent) => {
    e.preventDefault()
    run(() => api(editing!.id ? `/profiles/${editing!.id}` : '/profiles', editing!.id ? 'PUT' : 'POST', editing))
  }

  return (
    <Modal id="people" label="Pilih profil" onClose={onClose}>
      <h2>{editing ? (editing.id ? 'Ubah profil' : 'Profil baru') : managing ? 'Kelola profil' : 'Siapa yang menonton?'}</h2>
      {editing ? (
        <form id="pform" onSubmit={save}>
          <label>
            Nama profil
            <input maxLength={16} autoComplete="off" required value={editing.name ?? ''} onChange={e => setEditing({ ...editing, name: e.target.value })} />
          </label>
          <div className="mpick" role="group" aria-label="Pilih maskot">
            {mascots.map((m, i) => (
              <button type="button" key={m.name} aria-pressed={editing.mascot === i} onClick={() => setEditing({ ...editing, mascot: i })}>
                <Mascot index={i} />
                <small>{m.name}</small>
              </button>
            ))}
          </div>
          <label className="kid">
            <input type="checkbox" checked={!!editing.kid} disabled={editing.main} onChange={e => setEditing({ ...editing, kid: e.target.checked })} />
            Profil anak
          </label>
          <p className="notice" role="alert">{error}</p>
          <div className="actions">
            <button className="btn main">Simpan</button>
            <button type="button" className="btn" onClick={() => setEditing(null)}>Batal</button>
            {editing.id && !editing.main && (
              <button type="button" className="btn" onClick={() => run(() => api(`/profiles/${editing.id}`, 'DELETE'))}>Hapus</button>
            )}
          </div>
        </form>
      ) : (
        <>
          <div className="faces">
            {profiles.map(p => (
              <button key={p.id} onClick={() => (managing ? setEditing(p) : onPick(p))}>
                <i><Mascot index={p.mascot} /></i>
                <span>{p.name}</span>
                <small>{managing ? 'Ubah' : p.kid ? 'Anak' : mascots[p.mascot]?.name}</small>
              </button>
            ))}
            {profiles.length < 5 && (
              <button onClick={() => setEditing({ name: '', mascot: profiles.length % 5, kid: false })}>
                <i className="add">+</i>
                <span>Tambah</span>
                <small>Maksimal 5</small>
              </button>
            )}
          </div>
          <div className="actions profile-actions">
            <button className="btn" onClick={() => setManaging(!managing)}>{managing ? 'Selesai' : 'Kelola profil'}</button>
            <button className="btn" onClick={onLogout} disabled={leaving} aria-label="Keluar dari akun keluarga"><Icon name="logout" />{leaving ? 'Keluar…' : 'Keluar'}</button>
          </div>
        </>
      )}
    </Modal>
  )
}
