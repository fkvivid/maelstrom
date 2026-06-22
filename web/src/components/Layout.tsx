import { NavLink, Outlet } from 'react-router-dom'

export default function Layout() {
  return (
    <div className="layout">
      <header className="header">
        <NavLink to="/" className="brand">
          Maelstrom
        </NavLink>
      </header>
      <main className="main">
        <Outlet />
      </main>
    </div>
  )
}
