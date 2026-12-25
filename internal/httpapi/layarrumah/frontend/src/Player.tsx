import { useCallback, useEffect, useMemo, useRef, useState, type PointerEvent as RPointerEvent } from 'react'
import { api, clock, cover, message, quality, type Video } from './api'
import { Icon, Modal } from './ui'

type Props = { video: Video; videos: Video[]; profile: number; next?: Video; onPlay: (v: Video) => void; onClose: () => void }

export function Player({ video, videos, profile, next, onPlay, onClose }: Props) {
  const ref = useRef<HTMLVideoElement>(null)
  const pvRef = useRef<HTMLVideoElement>(null)
  const box = useRef<HTMLDivElement>(null)
  const last = useRef(video.position)
  const hideT = useRef(0)
  const tapT = useRef(0)
  const lastTap = useRef(0)
  const drag = useRef<{ x: number; y: number; last: number; moved: boolean } | null>(null)
  const [src, setSrc] = useState('')
  const [time, setTime] = useState(video.position)
  const [total, setTotal] = useState(video.duration)
  const [playing, setPlaying] = useState(false)
  const [muted, setMuted] = useState(false)
  const [volume, setVolume] = useState(1)
  const [error, setError] = useState('')
  const [shown, setShown] = useState(true)
  const [menu, setMenu] = useState(false)
  const [locked, setLocked] = useState(false)
  const [speed, setSpeed] = useState(1)
  const [mode, setMode] = useState('contain')
  const [auto, setAuto] = useState(true)
  const [loop, setLoop] = useState(() => localStorage.getItem('layar-loop') === '1')
  const [open, setOpen] = useState('')
  const [bright, setBright] = useState(1)
  const [toast, setToast] = useState('')
  const [preview, setPreview] = useState<{ x: number; t: number } | null>(null)
  const [full, setFull] = useState(false)
  const [pseudo, setPseudo] = useState(false)

  const series = video.type === 'serial' && !!video.series
  const panel = useMemo(() => {
    if (series) return videos.filter(v => v.series === video.series && v.episode > video.episode).sort((a, b) => a.episode - b.episode)
    const films = videos.filter(v => v.type === 'film' && v.id !== video.id)
    return [...films].sort(() => Math.random() - 0.5).slice(0, 4)
  }, [videos, video, series])

  const save = useCallback(() => {
    api(`/progress/${video.id}?profile=${profile}`, 'PUT', { position: last.current }).catch(() => {})
  }, [video.id, profile])

  const show = useCallback(() => {
    setShown(true)
    window.clearTimeout(hideT.current)
    hideT.current = window.setTimeout(() => { setMenu(false); setOpen(''); setPreview(null); setShown(false) }, 3000)
  }, [])
  const hide = () => { window.clearTimeout(hideT.current); setMenu(false); setOpen(''); setPreview(null); setShown(false) }
  const say = (t: string) => { setToast(t); window.setTimeout(() => setToast(''), 900) }

  useEffect(() => {
    let live = true
    api<{ url: string }>(`/watch/${video.id}?profile=${profile}`, 'POST')
      .then(r => live && setSrc(r.url))
      .catch(e => live && setError(message(e)))
    const timer = setInterval(() => ref.current && !ref.current.paused && save(), 10000)
    show()
    const onFull = () => { setFull(!!document.fullscreenElement); if (!document.fullscreenElement) (screen.orientation as ScreenOrientation & { unlock?: () => void })?.unlock?.(); show() }
    document.addEventListener('fullscreenchange', onFull)
    return () => { live = false; clearInterval(timer); window.clearTimeout(hideT.current); document.removeEventListener('fullscreenchange', onFull) }
  }, [video.id, profile, save, show])

  const toggle = () => { const v = ref.current; if (v) v.paused ? v.play().catch(() => {}) : v.pause() }
  const seek = (to: number) => { const v = ref.current; if (v) v.currentTime = Math.max(0, Math.min(total || v.duration || 0, to)) }
  const seekBy = (d: number) => { seek((ref.current?.currentTime ?? time) + d); say(`${d > 0 ? '+' : ''}${d} detik`) }
  const close = async () => {
    ref.current?.pause()
    await api(`/progress/${video.id}?profile=${profile}`, 'PUT', { position: last.current }).catch(() => {})
    setPseudo(false)
    if (document.fullscreenElement) await document.exitFullscreen().catch(() => {})
    onClose()
  }
  const goFull = async () => {
    if (pseudo) { setPseudo(false); show(); return }
    if (document.fullscreenElement) { await document.exitFullscreen().catch(() => {}); return }
    const targets = [box.current, box.current?.closest('dialog')] as (HTMLElement & { webkitRequestFullscreen?: () => Promise<void> } | null)[]
    for (const d of targets) {
      try {
        if (d?.requestFullscreen) await d.requestFullscreen()
        else if (d?.webkitRequestFullscreen) await d.webkitRequestFullscreen()
        else continue
        await (screen.orientation as ScreenOrientation & { lock?: (o: string) => Promise<void> })?.lock?.('landscape').catch(() => {})
        show()
        return
      } catch {}
    }
    setPseudo(true)
    show()
  }
  const pip = async () => {
    try {
      if (document.pictureInPictureElement) await document.exitPictureInPicture()
      else await ref.current?.requestPictureInPicture()
    } catch { say('PiP tidak didukung') }
  }
  const playItem = (v: Video) => { save(); onPlay(v) }

  const free = (e: RPointerEvent) => !(e.target as HTMLElement).closest('button,input,select,label,.pmenu,.pside')
  const onDown = (e: RPointerEvent) => { if (free(e)) drag.current = { x: e.clientX, y: e.clientY, last: pseudo && window.innerHeight > window.innerWidth ? e.clientX : e.clientY, moved: false } }
  const onMove = (e: RPointerEvent) => {
    if (!drag.current) { if (e.pointerType === 'mouse') show(); return }
    if (e.pointerType === 'mouse' || locked) return
    const d = drag.current
    const rot = pseudo && window.innerHeight > window.innerWidth
    if (!d.moved && Math.abs(rot ? e.clientX - d.x : e.clientY - d.y) < 12) return
    d.moved = true
    const r = box.current!.getBoundingClientRect()
    const delta = rot ? (e.clientX - d.last) / r.width : (d.last - e.clientY) / r.height
    d.last = rot ? e.clientX : e.clientY
    if (rot ? d.y > r.top + r.height / 2 : d.x < r.left + r.width / 2) { const b = Math.min(1.5, Math.max(0.3, bright + delta)); setBright(b); say(`Kecerahan ${Math.round(b * 100)}%`) }
    else { const v = ref.current; if (v) { v.volume = Math.min(1, Math.max(0, v.volume + delta)); v.muted = false; say(`Volume ${Math.round(v.volume * 100)}%`) } }
  }
  const onUp = (e: RPointerEvent) => {
    const d = drag.current; drag.current = null
    if (!d || d.moved || !free(e) || locked) return
    if (e.pointerType === 'mouse') { shown ? hide() : show(); return }
    const now = Date.now()
    if (now - lastTap.current < 280) {
      window.clearTimeout(tapT.current); lastTap.current = 0
      const r = box.current!.getBoundingClientRect()
      seekBy((pseudo && window.innerHeight > window.innerWidth ? e.clientY > r.top + r.height / 2 : e.clientX < r.left + r.width / 2) ? -10 : 10); show()
    } else { lastTap.current = now; tapT.current = window.setTimeout(() => shown ? hide() : show(), 280) }
  }
  const onKey = (e: React.KeyboardEvent) => {
    if (locked || (e.target as HTMLElement).tagName === 'SELECT') return
    const k = e.key
    const act: Record<string, () => void> = {
      ' ': toggle, ArrowLeft: () => seekBy(-10), ArrowRight: () => seekBy(10),
      ArrowUp: () => { if (ref.current) ref.current.volume = Math.min(1, ref.current.volume + 0.1) },
      ArrowDown: () => { if (ref.current) ref.current.volume = Math.max(0, ref.current.volume - 0.1) },
      f: goFull, m: () => { if (ref.current) ref.current.muted = !ref.current.muted }, Escape: () => pseudo ? setPseudo(false) : setMenu(false)
    }
    const fn = act[k.length > 1 ? k : k.toLowerCase()]
    if (fn) { e.preventDefault(); fn(); show() }
  }

  const fit = mode.includes('/') ? 'cover' : mode
  const ratio = mode === '16/9' ? '16 / 9' : mode === '4/3' ? '4 / 3' : undefined

  return (
    <Modal id="player" label="Pemutar video" onClose={close}>
      <div className={`pwrap${pseudo ? ' pseudo' : ''}`}>
        <div className={`stage${shown || !playing ? '' : ' off'}${locked ? ' lk' : ''}`} ref={box} tabIndex={0} onContextMenu={e => e.preventDefault()} onPointerDown={onDown} onPointerMove={onMove} onPointerUp={onUp} onPointerCancel={() => drag.current = null} onKeyDown={onKey}>
          {src && (
            <video ref={ref} src={src} autoPlay playsInline loop={loop} preload="metadata" controlsList="nodownload noremoteplayback"
              style={{ objectFit: fit as 'contain', aspectRatio: ratio, filter: `brightness(${bright})` }}
              onDragStart={e => e.preventDefault()}
              onPlay={() => { setPlaying(true); show() }}
              onPause={() => { setPlaying(false); save(); show() }}
              onLoadedMetadata={e => { setTotal(e.currentTarget.duration); e.currentTarget.playbackRate = speed; if (video.position) e.currentTarget.currentTime = video.position }}
              onTimeUpdate={e => { last.current = e.currentTarget.currentTime; setTime(last.current) }}
              onVolumeChange={e => { setMuted(e.currentTarget.muted); setVolume(e.currentTarget.muted ? 0 : e.currentTarget.volume) }}
              onEnded={() => { save(); const n = series ? next : auto ? panel[0] : undefined; if (auto && n) onPlay(n) }}
              onError={() => { setError('Video gagal diputar. Tutup lalu buka lagi.'); api(`/videos?profile=${profile}`).catch(e => e.status === 423 || e.status === 401 ? onClose() : undefined) }}
            />
          )}
          {!locked && <button className="pb pback" onClick={close} aria-label="Kembali"><Icon name="chev" /></button>}
          <div className="pui">
            <div className="pbar">
              <b>{series ? `${video.series}, episode ${video.episode}: ` : ''}{video.title}</b>
              <span className="pq">{quality(video)}</span>
              <button className="pb" onClick={() => { setMenu(!menu); show() }} aria-label="Pengaturan"><Icon name="gear" /></button>
            </div>
            <div className="pmid">
              <button className="pb xl" onClick={() => { seekBy(-10); show() }} aria-label="Mundur 10 detik"><Icon name="rw" /></button>
              <button className="pb xl" onClick={() => { toggle(); show() }} aria-label={playing ? 'Jeda' : 'Putar'}><Icon name={playing ? 'pause' : 'play'} /></button>
              <button className="pb xl" onClick={() => { seekBy(10); show() }} aria-label="Maju 10 detik"><Icon name="fw" /></button>
            </div>
            <div className="pbot">
              <input className="pseek" type="range" min={0} max={1000} value={total ? Math.round(time / total * 1000) : 0} aria-label="Posisi video"
                style={{ '--p': `${total ? time / total * 100 : 0}%` } as React.CSSProperties}
                onChange={e => { seek(+e.target.value / 1000 * total); show() }}
                onPointerMove={e => {
                  if (e.pointerType !== 'mouse' || !total || !src) return
                  const r = e.currentTarget.getBoundingClientRect()
                  const n = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width))
                  setPreview({ x: Math.min(box.current!.clientWidth - 168, Math.max(8, e.clientX - box.current!.getBoundingClientRect().left - 80)), t: n * total })
                  if (pvRef.current) pvRef.current.currentTime = n * total
                }}
                onPointerLeave={() => setPreview(null)} />
              <div className="prow">
                <button className="pb" onClick={() => { seek(0); ref.current?.play().catch(() => {}); show() }} aria-label="Putar dari awal"><Icon name="restart" /></button>
                {next && <button className="pb" onClick={() => playItem(next)} aria-label="Episode berikutnya"><Icon name="next" /></button>}
                <button className="pb" onClick={() => { if (ref.current) ref.current.muted = !muted; show() }} aria-label={muted ? 'Nyalakan suara' : 'Matikan suara'}><Icon name={muted || !volume ? 'mute' : 'sound'} /></button>
                <input className="pvol" type="range" min={0} max={1} step={0.05} value={volume} aria-label="Volume"
                  style={{ '--p': `${volume * 100}%` } as React.CSSProperties}
                  onChange={e => { if (ref.current) { ref.current.volume = +e.target.value; ref.current.muted = false } show() }} />
                <span className="ptime">{clock(time)} / {clock(total)}</span>
                <button className="pb" onClick={goFull} aria-label={full || pseudo ? 'Keluar layar penuh' : 'Layar penuh'}><Icon name={full || pseudo ? 'exitfull' : 'full'} /></button>
              </div>
            </div>
            {menu && (
              <div className="pmenu" role="menu" aria-label="Pengaturan pemutar">
                <button className="prow2" aria-expanded={open === 'speed'} onClick={() => { setOpen(open === 'speed' ? '' : 'speed'); show() }}><span>Kecepatan</span><span className="pval">{String(speed).replace('.', ',')}x<Icon name="down" /></span></button>
                {open === 'speed' && <div className="popts">{[0.5, 0.75, 1, 1.25, 1.5, 2].map(v => <button key={v} className={speed === v ? 'on' : ''} onClick={() => { setSpeed(v); if (ref.current) ref.current.playbackRate = v; setOpen(''); show() }}><span>{String(v).replace('.', ',')}x</span>{speed === v && <Icon name="check" />}</button>)}</div>}
                <button className="prow2" aria-expanded={open === 'mode'} onClick={() => { setOpen(open === 'mode' ? '' : 'mode'); show() }}><span>Mode layar</span><span className="pval">{{ contain: 'Fit', cover: 'Fill', fill: 'Stretch', '16/9': 'Crop 16:9', '4/3': '4:3' }[mode]}<Icon name="down" /></span></button>
                {open === 'mode' && <div className="popts">{[['contain', 'Fit'], ['cover', 'Fill'], ['fill', 'Stretch'], ['16/9', 'Crop 16:9'], ['4/3', '4:3']].map(([v, t]) => <button key={v} className={mode === v ? 'on' : ''} onClick={() => { setMode(v); setOpen(''); show() }}><span>{t}</span>{mode === v && <Icon name="check" />}</button>)}</div>}
                <button className="prow2" role="switch" aria-checked={loop} onClick={() => { setLoop(!loop); localStorage.setItem('layar-loop', loop ? '0' : '1'); say(loop ? 'Putar terus menerus mati' : 'Putar terus menerus aktif'); show() }}><span>Putar terus menerus</span><span className={`pswitch${loop ? ' on' : ''}`}><i /></span></button>
                <button className="prow2" role="switch" aria-checked={auto} onClick={() => { setAuto(!auto); show() }}><span>Putar otomatis</span><span className={`pswitch${auto ? ' on' : ''}`}><i /></span></button>
                <button className="prow2" onClick={pip}><span>Picture-in-picture</span></button>
                <button className="prow2" onClick={() => { setLocked(true); setMenu(false); setOpen('') }}><span>Kunci layar</span></button>
              </div>
            )}
            {preview && src && <div className="ppv" style={{ left: preview.x }}><video ref={pvRef} src={src} muted preload="metadata" /><span>{clock(preview.t)}</span></div>}
          </div>
          {locked && <button className="pb pun" onClick={() => { setLocked(false); show() }} aria-label="Buka kunci"><Icon name="lock" /></button>}
          {toast && <div className="ptoast">{toast}</div>}
          {error && <p className="notice" role="alert">{error}</p>}
        </div>
        <aside className="pside">
          <div className="pshead"><b>{series ? 'Episode berikutnya' : 'Film acak untukmu'}</b></div>
          <div className="plist">
            {panel.map(v => (
              <button key={v.id} className="pit" onClick={() => playItem(v)}>
                <span className="pth"><img src={cover(v, 'backdrop')} alt="" draggable={false} /></span>
                <span className="pmeta"><b>{series ? `${v.episode}. ${v.title}` : v.title}</b><small>{v.year} · {quality(v)}</small></span>
              </button>
            ))}
            {panel.length === 0 && <p className="pmute">{series ? 'Tidak ada episode berikutnya.' : 'Tidak ada film lain.'}</p>}
          </div>
        </aside>
      </div>
    </Modal>
  )
}
