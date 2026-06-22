import { NavLink, Outlet } from 'react-router-dom'

export default function Layout() {
  return (
    <div className="layout">
      <header className="header">
        <NavLink to="/" className="brand">
          Maelstrom
        </NavLink>
        <nav className="nav">
          <NavLink to="/viewer" className={({ isActive }) => (isActive ? 'active' : undefined)}>
            Viewer
          </NavLink>
          <NavLink to="/streamer" className={({ isActive }) => (isActive ? 'active' : undefined)}>
            Streamer
          </NavLink>
        </nav>
      </header>
      <main className="main">
        <Outlet />
      </main>
    </div>
  )
}
