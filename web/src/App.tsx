import { Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import StreamerPage from './routes/StreamerPage'
import ViewerPage from './routes/ViewerPage'

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Navigate to="/viewer" replace />} />
        <Route path="viewer" element={<ViewerPage />} />
        <Route path="streamer" element={<StreamerPage />} />
      </Route>
    </Routes>
  )
}
