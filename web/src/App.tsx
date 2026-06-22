import { Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import ViewerPage from './routes/ViewerPage'

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<ViewerPage />} />
        <Route path="viewer" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
