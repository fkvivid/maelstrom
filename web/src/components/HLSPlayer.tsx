import Hls from 'hls.js'
import { useCallback, useEffect, useRef, useState } from 'react'

const PLAYLIST_URL =
  import.meta.env.VITE_PLAYLIST_URL ?? 'http://localhost:8080/live/master.m3u8'

type PlayerStatus = 'loading' | 'live' | 'offline' | 'error'

export type QualityOption = {
  index: number
  label: string
  uri?: string
}

function playlistBase(url: string): string {
  return url.slice(0, url.lastIndexOf('/') + 1)
}

export async function parseMasterPlaylist(url: string): Promise<QualityOption[]> {
  const response = await fetch(url)
  if (!response.ok) {
    throw new Error(`Failed to load playlist: ${response.status}`)
  }

  const text = await response.text()
  const lines = text.split('\n').map((line) => line.trim())
  const base = playlistBase(url)
  const options: QualityOption[] = [{ index: -1, label: 'Auto', uri: url }]
  let variantIndex = 0

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    if (!line.startsWith('#EXT-X-STREAM-INF:')) {
      continue
    }

    const resolution = line.match(/RESOLUTION=\d+x(\d+)/)?.[1]
    const uri = lines[i + 1]
    if (!uri || uri.startsWith('#')) {
      continue
    }

    options.push({
      index: variantIndex,
      label: resolution ? `${resolution}p` : `Quality ${variantIndex + 1}`,
      uri: uri.startsWith('http') ? uri : `${base}${uri}`,
    })
    variantIndex++
  }

  return options
}

function formatLevel(level: { height?: number; bitrate?: number }, index: number): string {
  if (level.height) {
    return `${level.height}p`
  }
  if (level.bitrate) {
    return `${Math.round(level.bitrate / 1000)} kbps`
  }
  return `Level ${index + 1}`
}

export default function HLSPlayer() {
  const containerRef = useRef<HTMLDivElement>(null)
  const videoRef = useRef<HTMLVideoElement>(null)
  const hlsRef = useRef<Hls | null>(null)
  const qualitiesRef = useRef<QualityOption[]>([])
  const useHlsJsRef = useRef(false)

  const [status, setStatus] = useState<PlayerStatus>('loading')
  const [isPlaying, setIsPlaying] = useState(false)
  const [isMuted, setIsMuted] = useState(true)
  const [volume, setVolume] = useState(0.8)
  const [qualities, setQualities] = useState<QualityOption[]>([])
  const [selectedQuality, setSelectedQuality] = useState(-1)
  const [activeQuality, setActiveQuality] = useState('—')
  const [latency, setLatency] = useState<number | null>(null)

  const applyQualities = useCallback((options: QualityOption[]) => {
    if (options.length === 0) {
      return
    }
    qualitiesRef.current = options
    setQualities(options)
  }, [])

  const updateLatency = useCallback(() => {
    const hls = hlsRef.current
    const video = videoRef.current
    if (!hls || !video) {
      return
    }

    const liveEdge = hls.liveSyncPosition
    if (liveEdge != null && Number.isFinite(liveEdge)) {
      setLatency(Math.max(0, liveEdge - video.currentTime))
    }
  }, [])

  const syncQualitiesFromHls = useCallback(
    (hls: Hls) => {
      if (hls.levels.length === 0) {
        return
      }

      const options: QualityOption[] = [{ index: -1, label: 'Auto', uri: PLAYLIST_URL }]
      hls.levels.forEach((level, index) => {
        options.push({
          index,
          label: formatLevel(level, index),
          uri: level.url?.[0],
        })
      })
      applyQualities(options)
    },
    [applyQualities],
  )

  const updateActiveQuality = useCallback((hls: Hls) => {
    const level = hls.levels[hls.currentLevel]
    if (level) {
      setActiveQuality(formatLevel(level, hls.currentLevel))
      return
    }
    setActiveQuality('Auto')
  }, [])

  useEffect(() => {
    let cancelled = false

    parseMasterPlaylist(PLAYLIST_URL)
      .then((options) => {
        if (!cancelled) {
          applyQualities(options)
        }
      })
      .catch(() => {
        // Stream may be offline on first load; hls.js will retry later.
      })

    return () => {
      cancelled = true
    }
  }, [applyQualities])

  useEffect(() => {
    const video = videoRef.current
    if (!video) {
      return
    }

    let hls: Hls | null = null
    let latencyTimer: number | undefined

    const onPlaying = () => {
      setStatus('live')
      setIsPlaying(true)
    }
    const onPause = () => setIsPlaying(false)
    const onWaiting = () => setStatus('loading')

    video.addEventListener('playing', onPlaying)
    video.addEventListener('pause', onPause)
    video.addEventListener('waiting', onWaiting)

    // Prefer hls.js so quality levels are available in every modern browser.
    if (Hls.isSupported()) {
      useHlsJsRef.current = true
      hls = new Hls({
        lowLatencyMode: true,
        liveSyncDurationCount: 3,
        maxLiveSyncPlaybackRate: 1.5,
        capLevelToPlayerSize: false,
        startLevel: -1,
      })
      hlsRef.current = hls

      hls.loadSource(PLAYLIST_URL)
      hls.attachMedia(video)

      hls.on(Hls.Events.MANIFEST_PARSED, (_event, data) => {
        syncQualitiesFromHls(hls!)
        updateActiveQuality(hls!)
        if (data.levels.length === 0) {
          void parseMasterPlaylist(PLAYLIST_URL).then(applyQualities)
        }
        void video.play().catch(() => setStatus('offline'))
      })

      hls.on(Hls.Events.LEVELS_UPDATED, () => {
        syncQualitiesFromHls(hls!)
      })

      hls.on(Hls.Events.LEVEL_SWITCHED, () => {
        updateActiveQuality(hls!)
      })

      hls.on(Hls.Events.ERROR, (_event, data) => {
        if (!data.fatal) {
          return
        }

        switch (data.type) {
          case Hls.ErrorTypes.NETWORK_ERROR:
            setStatus('loading')
            hls?.startLoad()
            break
          case Hls.ErrorTypes.MEDIA_ERROR:
            setStatus('loading')
            hls?.recoverMediaError()
            break
          default:
            setStatus('offline')
            hls?.destroy()
            hlsRef.current = null
            hls = null
            break
        }
      })

      latencyTimer = window.setInterval(updateLatency, 1000)
    } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
      useHlsJsRef.current = false
      video.src = PLAYLIST_URL
      video.addEventListener('loadedmetadata', () => {
        void video.play().catch(() => setStatus('offline'))
      })
      video.addEventListener('error', () => setStatus('offline'))
    } else {
      setStatus('error')
    }

    return () => {
      window.clearInterval(latencyTimer)
      video.removeEventListener('playing', onPlaying)
      video.removeEventListener('pause', onPause)
      video.removeEventListener('waiting', onWaiting)
      hls?.destroy()
      hlsRef.current = null
    }
  }, [applyQualities, syncQualitiesFromHls, updateActiveQuality, updateLatency])

  useEffect(() => {
    const video = videoRef.current
    if (!video) {
      return
    }
    video.volume = volume
    video.muted = isMuted
  }, [volume, isMuted])

  const togglePlay = () => {
    const video = videoRef.current
    if (!video) {
      return
    }
    if (video.paused) {
      void video.play()
    } else {
      video.pause()
    }
  }

  const toggleMute = () => {
    setIsMuted((muted) => !muted)
  }

  const onVolumeChange = (value: number) => {
    setVolume(value)
    if (value > 0) {
      setIsMuted(false)
    }
  }

  const onQualityChange = (value: string) => {
    const index = Number(value)
    const hls = hlsRef.current
    const video = videoRef.current
    const option = qualitiesRef.current.find((q) => q.index === index)

    setSelectedQuality(index)

    if (useHlsJsRef.current && hls) {
      hls.currentLevel = index
      if (index < 0) {
        setActiveQuality('Auto')
        return
      }
      const level = hls.levels[index]
      if (level) {
        setActiveQuality(formatLevel(level, index))
      }
      return
    }

    if (!video || !option?.uri) {
      return
    }

    const resumeLive = index < 0
    setActiveQuality(resumeLive ? 'Auto' : option.label)
    setStatus('loading')
    video.src = option.uri
    void video.play().catch(() => setStatus('offline'))
  }

  const toggleFullscreen = () => {
    const container = containerRef.current
    if (!container) {
      return
    }

    if (document.fullscreenElement) {
      void document.exitFullscreen()
      return
    }

    void container.requestFullscreen()
  }

  const statusLabel = {
    loading: 'Connecting…',
    live: 'Live',
    offline: 'Waiting for stream',
    error: 'Playback unavailable',
  }[status]

  const showQuality = qualities.length > 1

  return (
    <div ref={containerRef} className="player" onDoubleClick={toggleFullscreen}>
      <div className="player-stage" onClick={togglePlay}>
        <video ref={videoRef} className="player-video" playsInline muted />

        {!isPlaying && status !== 'loading' && (
          <button type="button" className="player-big-play" onClick={togglePlay} aria-label="Play">
            ▶
          </button>
        )}

        <div className="player-top-bar">
          <span className={`player-badge player-badge--${status}`}>
            {status === 'live' && <span className="player-live-dot" />}
            {statusLabel}
          </span>
          {latency != null && status === 'live' && (
            <span className="player-stat">{latency.toFixed(1)}s behind live</span>
          )}
        </div>
      </div>

      <div className="player-controls" onClick={(e) => e.stopPropagation()}>
        <div className="player-controls-left">
          <button type="button" className="player-btn" onClick={togglePlay} aria-label={isPlaying ? 'Pause' : 'Play'}>
            {isPlaying ? '❚❚' : '▶'}
          </button>

          <button type="button" className="player-btn" onClick={toggleMute} aria-label={isMuted ? 'Unmute' : 'Mute'}>
            {isMuted || volume === 0 ? '🔇' : '🔊'}
          </button>

          <input
            className="player-volume"
            type="range"
            min={0}
            max={1}
            step={0.05}
            value={isMuted ? 0 : volume}
            onChange={(e) => onVolumeChange(Number(e.target.value))}
            aria-label="Volume"
          />
        </div>

        <div className="player-controls-right">
          {showQuality ? (
            <label className="player-quality">
              <span className="player-quality-label">Quality</span>
              <select
                value={selectedQuality}
                onChange={(e) => onQualityChange(e.target.value)}
                aria-label="Video quality"
              >
                {qualities.map((q) => (
                  <option key={q.index} value={q.index}>
                    {q.label}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <span className="player-stat">Quality loads when stream is live</span>
          )}

          <span className="player-stat player-stat--active">{activeQuality}</span>

          <button type="button" className="player-btn" onClick={toggleFullscreen} aria-label="Fullscreen">
            ⛶
          </button>
        </div>
      </div>
    </div>
  )
}

export { PLAYLIST_URL }
