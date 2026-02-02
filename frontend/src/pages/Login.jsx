import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api/client'

export default function Login() {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const res = await api.auth.login(username.trim(), password)
      if (res.ok) {
        sessionStorage.setItem('ZFSHIP_ACC_ID', res.acc_id || '')
        sessionStorage.setItem('ZFSHIP_FULL_NAME', res.full_name || '')
        sessionStorage.setItem('ZFSHIP_EMAIL', res.email || '')
        navigate('/greet', { replace: true })
      } else {
        setError(res.error || 'Login failed')
      }
    } catch (err) {
      setError(err.message || 'Username / Password not valid.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-wrap">
      <div className="login-card">
        <h1 className="login-title">ZiFiti Ship</h1>
        <p className="login-subtitle">Sign in to the ZF Ship module</p>
        {error && <div className="alert-error" role="alert">{error}</div>}
        <form onSubmit={handleSubmit} autoComplete="off">
          <div className="form-group">
            <label htmlFor="username">User name <span aria-hidden="true">*</span></label>
            <input
              id="username"
              type="text"
              placeholder="Enter user name"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="off"
              autoFocus
            />
          </div>
          <div className="form-group">
            <label htmlFor="password">Password <span aria-hidden="true">*</span></label>
            <input
              id="password"
              type="password"
              placeholder="Enter password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="off"
            />
          </div>
          <button type="submit" className="btn btn-primary" disabled={loading} style={{ width: '100%', maxWidth: 320, padding: '0.75rem' }}>
            {loading ? 'Signing in…' : 'Sign in'}
          </button>
        </form>
      </div>
    </div>
  )
}
