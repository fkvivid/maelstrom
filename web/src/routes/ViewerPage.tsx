import HLSPlayer from '../components/HLSPlayer'

export default function ViewerPage() {
  return (
    <div className="page">
      <h1>Viewer</h1>
      <p className="subtitle">Watch the live stream. Choose a quality or leave on Auto.</p>
      <HLSPlayer />
    </div>
  )
}
