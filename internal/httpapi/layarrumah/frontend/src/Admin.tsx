import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { ApiError, api, cover, length, message, quality, type Profile, type Video } from './api'
import { mascots } from './Mascot'
import { Icon, Login, Modal } from './ui'
import './admin.css'

type Entry = { name: string; path: string; dir: boolean; size: number; added: boolean }
type Status = { diskTotal: number; diskFree: number; sessions: number; hwaccel: string }
type Draft = {
  id?: string
  path: string
  title: string
  description: string
  genre: string
  type: 'film' | 'serial'
  year: number
  series: string
  episode: number
  kid: boolean
  version: number
  frameAt?: number
}

const views = [
  ['ringkasan', 'Ringkasan', 'grid'],
  ['video', 'Video', 'film'],
  ['tambah', 'Tambah', 'plus'],
  ['pengguna', 'Pengguna', 'users'],
  ['pengaturan', 'Pengaturan', 'gear']
] as const

const genres = ['Keluarga', 'Petualangan', 'Misteri', 'Komedi', 'Drama', 'Fiksi ilmiah', 'Aksi', 'Animasi', 'Dokumenter']
const currentView = () => views.find(v => v[0] === location.hash.slice(1))?.[0] ?? 'ringkasan'
const size = (b: number) => (b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : `${Math.round(b / 1e6)} MB`)
const state = (v: Video) =>
  v.status === 'queued' ? 'Antre' : v.status === 'processing' ? 'Diproses' : v.status === 'error' ? 'Gagal' : v.published ? 'Terbit' : 'Draf'

const blank = (path: string): Draft => {
  const file = path.split('/').pop() ?? ''
  const name = file.replace(/\.[^.]+$/, '').replace(/[._-]+/g, ' ').replace(/\b(19|20)\d\d\b|s\d+e\d+/gi, '').trim()
  const episode = Number(file.match(/s\d+e(\d+)/i)?.[1] ?? 0)
  return {
    path,
    title: name ? name[0].toUpperCase() + name.slice(1) : file,
    description: '',
    genre: 'Keluarga',
    type: episode ? 'serial' : 'film',
    year: Number(file.match(/(19|20)\d\d/)?.[0] ?? new Date().getFullYear()),
    series: '',
    episode,
    kid: false,
    version: 0,
    frameAt: 10
  }
}

export default function Admin() {
  const [access, setAccess] = useState<'loading' | 'login' | 'admin' | 'ok'>('loading')
  const [view, setView] = useState(currentView)
  const [videos, setVideos] = useState<Video[]>([])
  const [profiles, setProfiles] = useState<Profile[]>([])
  const [status, setStatus] = useState<Status | null>(null)
  const [fileQuery,setFileQuery]=useState('')
  const [loading,setLoading]=useState(false)
  const [dir, setDir] = useState('/')
  const [entries, setEntries] = useState<Entry[]>([])
  const [draft, setDraft] = useState<Draft | null>(null)
  const [image, setImage] = useState<File | null>(null)
  const [preview, setPreview] = useState('')
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('')
  const [removing, setRemoving] = useState<Video | null>(null)
  const [busy, setBusy] = useState(false)
  const [note, setNote] = useState('')

  const fail = useCallback((e: unknown) => {
    if (e instanceof ApiError && e.status === 401) setAccess('login')
    else if (e instanceof ApiError && e.status === 403) setAccess('admin')
    else setNote(message(e))
  }, [])

  const check = useCallback(async () => {
    try {
      const me = await api<{ admin: boolean }>('/auth/me')
      setAccess(me.admin ? 'ok' : 'admin')
    } catch (e) {
      fail(e)
    }
  }, [fail])

  const refresh = useCallback(async () => {
    try {
      const [v, p, s] = await Promise.all([api<Video[]>('/admin/videos'), api<Profile[]>('/profiles'), api<Status>('/admin/status')])
      setVideos(v)
      setProfiles(p)
      setStatus(s)
    } catch (e) {
      fail(e)
    }
  }, [fail])

  useEffect(() => { check() }, [check])
  useEffect(() => { if (access === 'ok') refresh() }, [access, view, refresh])
  useEffect(() => {
    if (access !== 'ok' || view !== 'tambah') return
    let current=true
    setEntries([]); setFileQuery(''); setLoading(true)
    api<Entry[]>(`/admin/files?dir=${encodeURIComponent(dir)}`).then(rows=>{if(current)setEntries(rows)}).catch(e=>{if(current)fail(e)}).finally(()=>{if(current)setLoading(false)})
    return ()=>{current=false}
  }, [access, view, dir, videos.length, fail])
  const visibleEntries = entries.filter(f=>f.name.toLowerCase().includes(fileQuery.trim().toLowerCase()))
  useEffect(() => {
    if (!videos.some(v => v.status === 'queued' || v.status === 'processing')) return
    const timer = setInterval(refresh, 5000)
    return () => clearInterval(timer)
  }, [videos, refresh])
  useEffect(() => {
    const change = () => {
      setView(currentView())
      setNote('')
      scrollTo(0, 0)
    }
    addEventListener('hashchange', change)
    return () => removeEventListener('hashchange', change)
  }, [])
  useEffect(() => {
    if (!image) {
      setPreview('')
      return
    }
    const url = URL.createObjectURL(image)
    setPreview(url)
    return () => URL.revokeObjectURL(url)
  }, [image])

  if (access === 'loading') return <div className="center"><p>{note || 'Memuat…'}</p></div>
  if (access === 'login') return <Login title="Layar Rumah Admin" onDone={check} />
  if (access === 'admin') return <Login title="Layar Rumah Admin" admin onDone={check} />

  const choose = (path: string) => {
    const old = videos.find(v => v.path === path)
    setImage(null)
    setNote('')
    setDraft(old ? { ...old, path, frameAt: undefined } : blank(path))
  }
  const set = <K extends keyof Draft>(k: K, value: Draft[K]) => setDraft(d => d && { ...d, [k]: value })
  const frame = (at: number) => `/api/admin/frame?path=${encodeURIComponent(draft!.path)}&at=${at}`
  const poster = preview || (draft && (draft.frameAt !== undefined ? frame(draft.frameAt) : `/api/covers/${draft.id}/poster?v=${draft.version}`))

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const published = ((e.nativeEvent as SubmitEvent).submitter as HTMLButtonElement | null)?.value !== '0'
    if (!draft) return setNote('Pilih dulu videonya.')
    setBusy(true)
    setNote('Menyimpan…')
    try {
      const { id } = await api<{ id: string }>(draft.id ? `/admin/videos/${draft.id}` : '/admin/videos', draft.id ? 'PUT' : 'POST', { ...draft, published })
      setDraft(d => d && { ...d, id, frameAt: undefined, version: d.version + 1 })
      if (image) {
        const data = new FormData()
        data.append('image', image)
        await api(`/admin/videos/${id}/cover`, 'POST', data)
        setImage(null)
        setDraft(d => d && { ...d, version: d.version + 1 })
      }
      await refresh()
      setNote(published ? 'Video diterbitkan. Kalau formatnya perlu dikonversi, tampil setelah selesai diproses.' : 'Draf disimpan.')
    } catch (err) {
      fail(err)
    } finally {
      setBusy(false)
    }
  }

  const act = async (job: () => Promise<unknown>) => {
    try {
      await job()
      setNote('')
      await refresh()
    } catch (e) {
      fail(e)
    }
  }

  const addProfile = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const form = e.currentTarget
    const data = new FormData(form)
    act(async () => {
      await api('/profiles', 'POST', { name: data.get('name'), kid: data.has('kid'), mascot: profiles.length % mascots.length })
      form.reset()
    })
  }

  const shown = videos.filter(v =>
    `${v.title} ${v.path}`.toLowerCase().includes(query.toLowerCase()) && (!filter || String(v.published) === filter)
  )
  const used = status ? status.diskTotal - status.diskFree : 0

  return (
    <div className="shell">
      <nav className="nav" aria-label="Menu admin">
        <div className="brand"><img src="/icon.svg" alt="" width={40} height={40} />Layar Rumah<small>Admin</small></div>
        <div className="links">
          {views.map(([id, name, icon]) => (
            <a key={id} href={'#' + id} aria-current={view === id ? 'page' : undefined} onClick={() => id === 'tambah' && setDraft(null)}>
              <Icon name={icon} /><span>{name}</span>
            </a>
          ))}
        </div>
      </nav>
      <main>
        <div className="top">
          <h1>{views.find(v => v[0] === view)![1]}</h1>
          <a className="btn" href="/">Buka aplikasi keluarga</a>
        </div>
        {note && <div role="status">{note}</div>}

        {view === 'ringkasan' && (
          <section className="page">
            <div className="strip">
              <div><b>{videos.filter(v => v.published).length}</b><span>Video terbit</span></div>
              <div><b>{videos.filter(v => !v.published).length}</b><span>Draf</span></div>
              <div><b>{profiles.length}</b><span>Profil penonton</span></div>
              <div><b>{status?.sessions ?? 0}</b><span>Sesi tonton aktif</span></div>
            </div>
            {status && (
              <div className="card">
                <h2>Disk media</h2>
                <div className="line"><span>{size(used)} terpakai dari {size(status.diskTotal)}</span><b>Sisa {size(status.diskFree)}</b></div>
                <div className="meter" style={{ '--p': `${(used / status.diskTotal) * 100}%` } as React.CSSProperties}><i /></div>
              </div>
            )}
          </section>
        )}

        {view === 'video' && (
          <section className="page">
            <div className="tools">
              <input className="field" type="search" value={query} onChange={e => setQuery(e.target.value)} placeholder="Cari judul atau nama file…" aria-label="Cari video" />
              <select className="field" value={filter} onChange={e => setFilter(e.target.value)} aria-label="Status">
                <option value="">Semua status</option>
                <option value="true">Terbit</option>
                <option value="false">Draf</option>
              </select>
            </div>
            <div className="table">
              {shown.length === 0 && <div className="empty">Tidak ada video.<a className="btn main" href="#tambah">Tambah video</a></div>}
              {shown.map(v => (
                <div className="row" key={v.id}>
                  <span className="thumb"><img src={cover(v, 'poster')} alt="" /></span>
                  <div><b>{v.title}</b><small>{v.path}</small>{v.error && <small className="notice">{v.error}</small>}</div>
                  <div className="genre">{v.genre}<small>{length(v.duration)}, {quality(v)}</small></div>
                  <div><span className={'pill' + (state(v) === 'Terbit' ? '' : ' wait')}>{state(v)}</span></div>
                  <div className="acts">
                    <button className="btn" onClick={() => { choose(v.path!); location.hash = 'tambah' }}>Ubah</button>
                    <button className="btn bad" onClick={() => setRemoving(v)}>Keluarkan</button>
                  </div>
                </div>
              ))}
            </div>
          </section>
        )}

        {view === 'tambah' && (
          <section className="page">
            <div className="addgrid">
              <div className="card">
                <h2>1. Pilih video</h2>
                <button className="btn" onClick={()=>setDir('/')}>File Manager</button>
                <div className="muted">{dir==='/'?'Pilih penyimpanan atau folder media':dir.replace('/@files/', '').split('/').join(' › ')}</div>
                <input className="field" type="search" placeholder="Cari folder atau video di sini" aria-label="Cari folder atau video" value={fileQuery} onChange={e=>setFileQuery(e.target.value)} />
                <div className="files">
                  {dir !== '/' && <button onClick={() => setDir(dir.split('/').length===3 && dir.startsWith('/@files/') ? '/' : dir.slice(0, dir.lastIndexOf('/')) || '/')}><Icon name="folder" /><span>Kembali</span></button>}
                  {loading ? <p role="status">Memuat…</p> : !visibleEntries.length && <p role="status">{fileQuery?'Tidak ada hasil.':'Tidak ada folder atau video yang didukung di sini.'}</p>}
                  {visibleEntries.map(f => (
                    <button key={f.path} aria-pressed={draft?.path === f.path} onClick={() => (f.dir ? setDir(f.path) : choose(f.path))}>
                      <Icon name={f.dir ? 'folder' : 'play'} />
                      <span>{f.name}</span>
                      {!f.dir && <small>{f.added ? 'Sudah ada' : size(f.size)}</small>}
                    </button>
                  ))}
                </div>
              </div>
              {draft ? (
                <>
                  <form className="card" onSubmit={submit}>
                    <h2>2. Isi detail</h2>
                    <div className="muted">{draft.path}</div>
                    <label>Nama video<input className="field" maxLength={80} required value={draft.title} onChange={e => set('title', e.target.value)} /></label>
                    <label>Deskripsi<textarea className="field" rows={4} maxLength={400} value={draft.description} onChange={e => set('description', e.target.value)} /></label>
                    <div className="three">
                      <label>Genre<select className="field" value={draft.genre} onChange={e => set('genre', e.target.value)}>{genres.map(g => <option key={g}>{g}</option>)}</select></label>
                      <label>Jenis<select className="field" value={draft.type} onChange={e => set('type', e.target.value as Draft['type'])}><option value="film">Film</option><option value="serial">Serial</option></select></label>
                      <label>Tahun<input className="field" type="number" min={1900} max={2100} value={draft.year} onChange={e => set('year', +e.target.value)} /></label>
                    </div>
                    {draft.type === 'serial' && (
                      <div className="three">
                        <label>Nama serial<input className="field" maxLength={80} value={draft.series} onChange={e => set('series', e.target.value)} /></label>
                        <label>Episode<input className="field" type="number" min={0} value={draft.episode} onChange={e => set('episode', +e.target.value)} /></label>
                      </div>
                    )}
                    <label>Cover dari file sendiri<input className="field" type="file" accept="image/jpeg,image/png,image/webp" onChange={e => setImage(e.target.files?.[0] ?? null)} /></label>
                    <div>Atau pilih cuplikan video</div>
                    <div className="covers">
                      {[10, 35, 60, 85].map(at => (
                        <button type="button" key={draft.path + at} aria-label={`Cuplikan ${at} persen`} aria-pressed={!image && draft.frameAt === at} onClick={() => { setImage(null); set('frameAt', at) }}>
                          <span className="shot"><img src={frame(at)} alt="" loading="lazy" /></span>
                        </button>
                      ))}
                    </div>
                    <label className="check">Tampilkan untuk profil Anak<input type="checkbox" checked={draft.kid} onChange={e => set('kid', e.target.checked)} /></label>
                    <div className="acts" style={{ justifyContent: 'flex-start' }}>
                      <button className="btn main" value="1" disabled={busy}>Terbitkan</button>
                      <button className="btn" value="0" disabled={busy}>Simpan draf</button>
                    </div>
                  </form>
                  <div className="card preview">
                    <h2>Tampilan keluarga</h2>
                    <span className="shot">{poster && <img src={poster} alt="" />}</span>
                    <div><b>{draft.title}</b><div className="muted">{draft.year}, {draft.genre}</div></div>
                    <div>{draft.description}</div>
                  </div>
                </>
              ) : (
                <div className="card"><h2>2. Isi detail</h2><div className="muted">Pilih satu video dari daftar file.</div></div>
              )}
            </div>
          </section>
        )}

        {view === 'pengguna' && (
          <section className="page">
            <div className="cols">
              <div className="card">
                <h2>Profil penonton</h2>
                <div>
                  {profiles.map(p => (
                    <div className="line" key={p.id}>
                      <div><b>{p.name}</b><div className="muted">{p.kid ? 'Hanya video anak' : 'Semua video terbit'}</div></div>
                      {p.main ? <span className="pill">Utama</span> : <button className="btn bad" onClick={() => act(() => api(`/profiles/${p.id}`, 'DELETE'))}>Hapus</button>}
                    </div>
                  ))}
                </div>
              </div>
              <form className="card" onSubmit={addProfile}>
                <h2>Tambah profil</h2>
                <div className="muted">Satu akun, maksimal 5 profil.</div>
                <label>Nama<input className="field" name="name" maxLength={16} required /></label>
                <label className="check">Profil anak<input type="checkbox" name="kid" /></label>
                <button className="btn main" disabled={profiles.length >= 5}>Tambah profil</button>
              </form>
            </div>
          </section>
        )}

        {view === 'pengaturan' && (
          <section className="page">
            <div className="card">
              <h2>Server</h2>
              <div className="line"><span>Akselerasi konversi</span><b>{status?.hwaccel || 'CPU'}</b></div>
              <div className="muted">Folder media, kata sandi, dan akselerasi diatur di file .env pada server.</div>
              <div><button className="btn bad" onClick={() => api('/auth/logout', 'POST').then(() => setAccess('login')).catch(fail)}>Keluar</button></div>
            </div>
          </section>
        )}
      </main>
      {removing && (
        <Modal label="Keluarkan video" onClose={() => setRemoving(null)}>
          <h2>Keluarkan “{removing.title}” dari koleksi?</h2>
          <p className="muted">File video di disk tetap ada.</p>
          <div className="acts">
            <button className="btn" onClick={() => setRemoving(null)}>Batal</button>
            <button className="btn bad" onClick={() => { act(() => api(`/admin/videos/${removing.id}`, 'DELETE')); setRemoving(null); setDraft(null) }}>Keluarkan</button>
          </div>
        </Modal>
      )}
    </div>
  )
}
