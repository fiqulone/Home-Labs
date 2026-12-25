import { useCallback, useEffect, useMemo, useState } from 'react'
import { ApiError, api, cover, length, message, quality, type Profile, type Video } from './api'
import { Mascot } from './Mascot'
import { Player } from './Player'
import { Profiles } from './Profiles'
import { Icon, Login, Modal } from './ui'
import './family.css'

const views = [
  ['beranda', 'Beranda', 'home'],
  ['film', 'Film', 'film'],
  ['serial', 'Serial', 'tv'],
  ['favorit', 'Favorit', 'heart']
] as const

const currentView = () => views.find(v => v[0] === location.hash.slice(1))?.[0] ?? 'beranda'

const read = () => {
  try {
    return Number(sessionStorage.getItem('profile')) || 0
  } catch {
    return 0
  }
}

const remember = (id: number) => {
  try {
    sessionStorage.setItem('profile', String(id))
  } catch {}
}

const key = (v: Video) => (v.type === 'serial' && v.series ? 'series:' + v.series.toLowerCase() : v.id)

const unique = (list: Video[]) => [...new Map([...list].reverse().map(v => [key(v), v])).values()].reverse()

function Card({ v, onOpen }: { v: Video; onOpen: (v: Video) => void }) {
  return (
    <button className="card" onClick={() => onOpen(v)}>
      <span className="poster">
        <img src={cover(v, 'poster')} alt="" loading="lazy" draggable={false} />
        {v.position > 0 && <span className="progress" style={{ '--p': `${(v.position / v.duration) * 100}%` } as React.CSSProperties}><i /></span>}
      </span>
      <b>{v.type === 'serial' && v.series ? v.series : v.title}</b>
      <small>{v.year}, {v.genre}</small>
    </button>
  )
}

export default function Family() {
  const [auth, setAuth] = useState<boolean | null>(null)
  const [profiles, setProfiles] = useState<Profile[]>([])
  const [current, setCurrent] = useState(read)
  const [picking, setPicking] = useState(false)
  const [videos, setVideos] = useState<Video[]>([])
  const [view, setView] = useState(currentView)
  const [query, setQuery] = useState('')
  const [genre, setGenre] = useState('Semua')
  const [detail, setDetail] = useState<string | null>(null)
  const [playing, setPlaying] = useState<Video | null>(null)
  const [error, setError] = useState('')

  const forget = useCallback(() => {
    remember(0)
    setCurrent(0)
    setVideos([])
    setDetail(null)
    setPlaying(null)
  }, [])

  const fail = useCallback((e: unknown) => {
    if (e instanceof ApiError && e.status === 401) {
      forget()
      setAuth(false)
    } else if (e instanceof ApiError && e.status === 423) {
      forget()
      setPicking(true)
    } else setError(message(e))
  }, [forget])

  const loadProfiles = useCallback(async () => {
    try {
      if (!read()) await api('/profiles/lock', 'POST')
      setProfiles(await api<Profile[]>('/profiles'))
      setAuth(true)
      if (!read()) setPicking(true)
    } catch (e) {
      fail(e)
    }
  }, [fail])

  const profile = profiles.find(p => p.id === current)

  const loadVideos = useCallback(async () => {
    if (!current) return
    try {
      const list = await api<Video[]>(`/videos?profile=${current}`)
      if (read() === current) setVideos(list)
      setError('')
    } catch (e) {
      fail(e)
    }
  }, [current, fail])

  useEffect(() => { loadProfiles() }, [loadProfiles])
  useEffect(() => { loadVideos() }, [loadVideos])
  useEffect(() => {
    const check = () => document.visibilityState === 'visible' && loadVideos()
    document.addEventListener('visibilitychange', check)
    return () => document.removeEventListener('visibilitychange', check)
  }, [loadVideos])
  useEffect(() => {
    const change = () => {
      setView(currentView())
      setGenre('Semua')
      setQuery('')
      scrollTo(0, 0)
    }
    addEventListener('hashchange', change)
    return () => removeEventListener('hashchange', change)
  }, [])

  const media = view === 'film' || view === 'serial'
  const list = useMemo(() => {
    const q = query.trim().toLowerCase()
    return videos.filter(v =>
      (!media || v.type === view) &&
      (!media || genre === 'Semua' || v.genre === genre) &&
      (view !== 'favorit' || v.favorite) &&
      (!q || `${v.title} ${v.series} ${v.genre}`.toLowerCase().includes(q))
    )
  }, [videos, view, query, genre, media])

  if (auth === false) return <Login title="Layar Rumah" onDone={() => { forget(); setAuth(null); loadProfiles() }} />
  const pick = (id: number) => {
    setVideos([])
    remember(id)
    setCurrent(id)
    setPicking(false)
    loadProfiles()
    if (id === current) loadVideos()
  }
  const logout = async () => {
    try {
      await api('/auth/logout', 'POST')
    } catch (e) {
      return fail(e)
    }
    forget()
    setProfiles([])
    setPicking(false)
    setAuth(false)
  }
  const picker = (
    <Profiles profiles={profiles} active={profile} onPick={pick} onChange={loadProfiles} onClose={() => profile && setPicking(false)} onLogout={logout} />
  )
  if (!profile) return <div className="center"><p>{error || 'Memuat…'}</p>{auth && picker}</div>

  const title = views.find(v => v[0] === view)![1]
  const selected = videos.find(v => v.id === detail)
  const episodes = selected?.type === 'serial' && selected.series
    ? videos.filter(v => key(v) === key(selected)).sort((a, b) => a.episode - b.episode)
    : []
  const nextOf = (v: Video) => videos.filter(o => v.series && key(o) === key(v) && o.episode > v.episode).sort((a, b) => a.episode - b.episode)[0]
  const resume = videos.filter(v => v.position > 0)
  const hero = resume[0] ?? videos[0]

  const play = (v: Video) => {
    setDetail(null)
    setPlaying(v)
  }
  const favorite = async (v: Video) => {
    try {
      await api(`/favorites/${v.id}?profile=${profile.id}`, v.favorite ? 'DELETE' : 'PUT')
      await loadVideos()
    } catch (e) {
      fail(e)
    }
  }
  const section = (heading: string, items: Video[]) =>
    items.length > 0 && (
      <section className="sec">
        <h2>{heading}</h2>
        <div className="grid">{items.map(v => <Card key={v.id} v={v} onOpen={o => setDetail(o.id)} />)}</div>
      </section>
    )

  return (
    <>
      <div className="shell">
        <nav className="nav" aria-label="Menu utama">
          <a className="brand" href="#beranda" aria-label="Layar Rumah">
            <img src="/icon.svg" alt="" width={38} height={38} />
            <span>Layar Rumah</span>
          </a>
          <div className="links">
            {views.map(([id, name, icon]) => (
              <a key={id} href={'#' + id} aria-current={view === id ? 'page' : undefined}><Icon name={icon} /><span>{name}</span></a>
            ))}
            <button type="button" className="logout" onClick={logout} aria-label="Keluar dari akun keluarga"><Icon name="logout" /><span>Keluar</span></button>
          </div>
        </nav>
        <main>
          <div className="top">
            <h1>{title}</h1>
            <label className="search">
              <Icon name="search" />
              <input type="search" value={query} onChange={e => setQuery(e.target.value)} placeholder="Cari judul atau genre…" aria-label="Cari judul atau genre" />
            </label>
            <button className="who" onClick={() => setPicking(true)} aria-label={`Ganti profil, sekarang ${profile.name}`}><Mascot index={profile.mascot} /></button>
          </div>
          {error && <p className="notice" role="alert">{error}</p>}
          {view === 'beranda' && !query && hero && (
            <section className="hero" aria-label="Sorotan">
              <div className="art"><img src={cover(hero, 'backdrop')} alt="" draggable={false} /></div>
              <div className="shade" />
              <div className="copy">
                <h2>{hero.title}</h2>
                <div className="meta"><span>{hero.year}</span><span>{hero.genre}</span><span>{length(hero.duration)}</span><span>{quality(hero)}</span></div>
                <p>{hero.description}</p>
                <div className="actions">
                  <button className="btn main" onClick={() => play(hero)}><Icon name="play" />{hero.position ? 'Lanjutkan' : 'Putar'}</button>
                  <button className="btn" onClick={() => setDetail(hero.id)}>Detail</button>
                </div>
              </div>
            </section>
          )}
          {media && (
            <div className="chips" role="group" aria-label="Filter genre">
              {['Semua', ...new Set(videos.filter(v => v.type === view).map(v => v.genre))].map(g => (
                <button key={g} className="chip" aria-pressed={g === genre} onClick={() => setGenre(g)}>{g}</button>
              ))}
            </div>
          )}
          {list.length === 0 ? (
            <div className="empty">
              <p>{videos.length === 0 ? 'Belum ada video yang diterbitkan.' : view === 'favorit' && !query ? 'Belum ada favorit. Buka detail judul lalu tekan Favorit.' : 'Tidak ada judul yang cocok.'}</p>
            </div>
          ) : query ? section('Hasil pencarian', unique(list)) : view === 'beranda' ? (
            <>
              {section('Lanjutkan menonton', list.filter(v => v.position > 0))}
              {section('Baru ditambahkan', unique(list))}
            </>
          ) : section(view === 'favorit' ? `Disimpan oleh ${profile.name}` : title, view === 'favorit' ? list : unique(list))}
        </main>
      </div>
      {selected && (
        <Modal id="detail" label="Detail judul" onClose={() => setDetail(null)}>
          <button className="x" onClick={() => setDetail(null)} aria-label="Tutup detail"><Icon name="close" /></button>
          <div className="dgrid">
            <span className="poster"><img src={cover(selected, 'poster')} alt="" draggable={false} /></span>
            <div className="dinfo">
              <h2>{selected.title}</h2>
              <div className="meta"><span>{selected.year}</span><span>{selected.genre}</span><span>{length(selected.duration)}</span><span>{quality(selected)}</span></div>
              <p>{selected.description}</p>
              <div className="actions">
                <button className="btn main" onClick={() => play(selected)}><Icon name="play" />{selected.position ? 'Lanjutkan' : 'Putar'}</button>
                <button className="btn like" aria-pressed={selected.favorite} onClick={() => favorite(selected)}><Icon name="heart" />Favorit</button>
              </div>
              {episodes.length > 1 && (
                <div className="eps">
                  {episodes.map(e => (
                    <button key={e.id} onClick={() => play(e)}><b>{e.episode}. {e.title}</b><span>{length(e.duration)}</span></button>
                  ))}
                </div>
              )}
            </div>
          </div>
        </Modal>
      )}
      {playing && (
        <Player
          key={playing.id}
          video={playing}
          videos={videos}
          profile={profile.id}
          next={nextOf(playing)}
          onPlay={setPlaying}
          onClose={() => { setPlaying(null); loadVideos() }}
        />
      )}
      {picking && picker}
    </>
  )
}
