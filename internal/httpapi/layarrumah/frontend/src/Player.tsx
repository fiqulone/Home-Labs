import { useCallback, useEffect, useRef, useState } from 'react'
import { api, clock, message, quality, type Video } from './api'
import { Icon, Modal } from './ui'

type Props = { video: Video; profile: number; next?: Video; onPlay: (v: Video) => void; onClose: () => void }

export function Player({ video, profile, next, onPlay, onClose }: Props) {
  const ref = useRef<HTMLVideoElement>(null)
  const box = useRef<HTMLDivElement>(null)
  const last = useRef(video.position)
  const [src, setSrc] = useState('')
  const [time, setTime] = useState(video.position)
  const [total, setTotal] = useState(video.duration)
  const [playing, setPlaying] = useState(false)
  const [muted, setMuted] = useState(false)
  const [error, setError] = useState('')

  const save = useCallback(() => {
    api(`/progress/${video.id}?profile=${profile}`, 'PUT', { position: last.current }).catch(() => {})
  }, [video.id, profile])

  useEffect(() => {
    let live = true
    api<{ url: string }>(`/watch/${video.id}?profile=${profile}`, 'POST')
      .then(r => live && setSrc(r.url))
      .catch(e => live && setError(message(e)))
    const timer = setInterval(() => ref.current && !ref.current.paused && save(), 10000)
    return () => {
      live = false
      clearInterval(timer)
    }
  }, [video.id, profile, save])

  const toggle = () => {
    const v = ref.current
    if (!v) return
    if (v.paused) v.play().catch(() => {})
    else v.pause()
  }
  const seek = (to: number) => {
    const v = ref.current
    if (!v) return
    v.currentTime = Math.max(0, Math.min(total, to))
  }
  const close = async () => {
    ref.current?.pause()
    await api(`/progress/${video.id}?profile=${profile}`, 'PUT', { position: last.current }).catch(() => {})
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
    onClose()
  }
  const full = () => {
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
    else box.current?.closest('dialog')?.requestFullscreen?.().catch(() => {})
  }

  return (
    <Modal id="player" label="Pemutar video" onClose={close}>
      <div className="pbar">
        <b>{video.type === 'serial' && video.series ? `${video.series}, episode ${video.episode}: ` : ''}{video.title}</b>
        <button className="x" onClick={close} aria-label="Tutup pemutar"><Icon name="close" /></button>
      </div>
      <div className="stage" ref={box} onContextMenu={e => e.preventDefault()}>
        {src && (
          <video
            ref={ref}
            src={src}
            autoPlay
            playsInline
            preload="metadata"
            controlsList="nodownload noremoteplayback"
            disablePictureInPicture
            onClick={toggle}
            onDragStart={e => e.preventDefault()}
            onPlay={() => setPlaying(true)}
            onPause={() => {
              setPlaying(false)
              save()
            }}
            onLoadedMetadata={e => {
              setTotal(e.currentTarget.duration)
              if (video.position) e.currentTarget.currentTime = video.position
            }}
            onTimeUpdate={e => {
              last.current = e.currentTarget.currentTime
              setTime(last.current)
            }}
            onEnded={() => {
              save()
              if (next) onPlay(next)
            }}
            onError={() => {
              setError('Video gagal diputar. Tutup lalu buka lagi.')
              api(`/videos?profile=${profile}`).catch(e => e.status === 423 || e.status === 401 ? onClose() : undefined)
            }}
          />
        )}
        <p className="notice" role="alert">{error}</p>
      </div>
      <div className="controls">
        <div className="seek">
          <span>{clock(time)}</span>
          <input type="range" min={0} max={Math.floor(total)} value={Math.floor(time)} onChange={e => seek(+e.target.value)} aria-label="Posisi video" />
          <span>{clock(total)}</span>
        </div>
        <div className="row">
          <button onClick={() => seek(time - 10)} aria-label="Mundur 10 detik"><Icon name="back" /></button>
          <button className="pp" onClick={toggle} aria-label={playing ? 'Jeda' : 'Putar'}><Icon name={playing ? 'pause' : 'play'} /></button>
          <button onClick={() => seek(time + 10)} aria-label="Maju 10 detik"><Icon name="fwd" /></button>
          {next && <button onClick={() => { save(); onPlay(next) }} aria-label="Episode berikutnya"><Icon name="next" /></button>}
          <button
            onClick={() => {
              if (!ref.current) return
              ref.current.muted = !muted
              setMuted(!muted)
            }}
            aria-label={muted ? 'Nyalakan suara' : 'Matikan suara'}
          >
            <Icon name={muted ? 'mute' : 'sound'} />
          </button>
          <span>{quality(video)}</span>
          {document.fullscreenEnabled && <button onClick={full} aria-label="Layar penuh"><Icon name="full" /></button>}
        </div>
      </div>
    </Modal>
  )
}
