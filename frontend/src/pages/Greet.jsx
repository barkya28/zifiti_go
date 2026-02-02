import { useEffect, useState } from 'react'
import { api } from '../api/client'

export default function Greet() {
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    api.greet()
      .then(setData)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  if (loading) {
    return (
      <div className="loading" style={{ padding: '2rem 0' }}>
        <span className="loading-dots">
          <span /><span /><span />
        </span>
        Loading…
      </div>
    )
  }
  if (error) {
    return <div className="alert-error" role="alert">{error}</div>
  }
  if (!data) return null

  const { title, drop_window, sys_time, site_ord_count, links } = data

  return (
    <>
      <h1 className="page-title">{title || 'ZF'} Dashboard</h1>

      {drop_window && sys_time && (
        <div className="dropoff-banner">
          <strong>ZF Dropoff Time: {sys_time}</strong>
        </div>
      )}

      <div className="card">
        <h2 className="card-title">Pick lists</h2>
        <ul className="link-list">
          <li><a href={links?.pick_list_small}>Pick list — Small</a></li>
          <li><a href={links?.pick_list_amazon}>Pick list — Amazon</a></li>
          <li>
            <a href={links?.pick_list_all}>Pick list — All</a>
            {site_ord_count > 0 && links?.pick_list_site && (
              <> &nbsp; <a href={links.pick_list_site} style={{ color: 'var(--zf-error)' }}>Found {site_ord_count} site order(s)</a></>
            )}
          </li>
          <li><a href={links?.pick_list_doordash}>Pick list — DoorDash</a></li>
        </ul>
      </div>
    </>
  )
}
