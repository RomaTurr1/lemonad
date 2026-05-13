import { Link, NavLink } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function Layout({ children }: { children: React.ReactNode }) {
  const { user, logout } = useAuth()
  const links = ['feed', 'profile', 'users', 'clubs', 'news', 'navigation', 'search']
  return <>
    <header className="topbar">
      <Link to="/" className="logo">ITSTEP Connect</Link>
      <nav>{links.map(l => <NavLink key={l} to={`/${l}`}>{l}</NavLink>)}{user?.role === 'admin' && <NavLink to="/admin">admin</NavLink>}</nav>
      <div>{user ? <button onClick={logout}>Выйти</button> : <Link to="/login">Вход</Link>}</div>
    </header>
    <main className="container">{children}</main>
  </>
}
