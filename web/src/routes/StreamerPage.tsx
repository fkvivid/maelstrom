const RTMP_URL = 'rtmp://localhost:1935/live'
const STREAM_KEY = 'stream'

export default function StreamerPage() {
  return (
    <div className="page">
      <h1>Streamer</h1>
      <p className="subtitle">Configure OBS or FFmpeg to broadcast.</p>

      <dl className="config-list">
        <div className="config-item">
          <dt>RTMP URL</dt>
          <dd>
            <code>{RTMP_URL}</code>
          </dd>
        </div>
        <div className="config-item">
          <dt>Stream key</dt>
          <dd>
            <code>{STREAM_KEY}</code>
          </dd>
        </div>
      </dl>

      <p className="hint">
        Full URL: <code>{RTMP_URL}/{STREAM_KEY}</code>
      </p>
    </div>
  )
}
