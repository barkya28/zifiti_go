import { Outlet, Link, useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import { useEffect, useState } from 'react'

export default function Layout() {
  const [user, setUser] = useState(null)
  const navigate = useNavigate()

  useEffect(() => {
    const accId = sessionStorage.getItem('ZFSHIP_ACC_ID')
    const fullName = sessionStorage.getItem('ZFSHIP_FULL_NAME')
    if (accId && fullName) setUser({ accId, fullName })
    else navigate('/login', { replace: true })
  }, [navigate])

  const handleLogout = async () => {
    try {
      await api.auth.logout()
    } finally {
      sessionStorage.removeItem('ZFSHIP_ACC_ID')
      sessionStorage.removeItem('ZFSHIP_FULL_NAME')
      sessionStorage.removeItem('ZFSHIP_EMAIL')
      navigate('/login', { replace: true })
    }
  }

  if (!user) return null

  return (
    <>
      <nav className="nav">
        <Link to="/greet" className="nav-brand">Zi<span>Fiti</span></Link>
        <div className="nav-spacer" />
        <span className="nav-user">{user.fullName}</span>
        <button type="button" className="btn btn-ghost" onClick={handleLogout}>
          Log out
        </button>
      </nav>
      <main className="container">
        <Outlet />
      </main>
    </>
  )
}
