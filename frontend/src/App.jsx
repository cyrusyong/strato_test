import { useEffect, useState } from 'react'

const columns = {
  user: 'User',
  create_date: 'Create Date',
  password_change_date: 'Password Changed Date',
  days_since_password_change: 'Days Since Change',
  account_last_access_date: 'Last Access Date',
  days_since_last_access: 'Days Since Access',
  mfa: 'MFA',
}

function isStale(user) {
  return (
    user.days_since_password_change > 365 || user.days_since_last_access >= 90
  )
}

function today() {
  return new Date().toLocaleDateString('en-CA')
}

function getUsers(date) {
  return fetch(`/api/users?date=${date}`).then((response) => {
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    return response.json()
  })
}

function App() {
  const [users, setUsers] = useState([])
  const [status, setStatus] = useState('Loading...')
  const [date, setDate] = useState(today)
  const [refreshCount, setRefreshCount] = useState(0)
  const [mfaFilter, setMfaFilter] = useState('off')

  useEffect(() => {
    let outdated = false
    getUsers(date)
      .then((data) => {
        if (outdated) return
        setUsers(data)
        setStatus(`Last updated ${new Date().toLocaleTimeString()}`)
      })
      .catch((error) => {
        if (outdated) return
        setUsers([])
        setStatus(`Could not load users: ${error.message}`)
      })
    return () => {
      outdated = true
    }
  }, [date, refreshCount])

  const shownUsers = users.filter(
    (user) => mfaFilter === 'off' || user.mfa === (mfaFilter === 'yes'),
  )

  return (
    <main>
      <h1>Users</h1>
      <p>
        Current date: <strong>{date}</strong>
      </p>
      <label>
        Set date:{' '}
        <input
          type="date"
          value={date}
          onChange={(event) => setDate(event.target.value || today())}
        />
      </label>{' '}
      <button onClick={() => setRefreshCount((count) => count + 1)}>
        Refresh
      </button>{' '}
      <label>
        MFA filter:{' '}
        <select
          value={mfaFilter}
          onChange={(event) => setMfaFilter(event.target.value)}
        >
          <option value="off">Off</option>
          <option value="yes">Yes</option>
          <option value="no">No</option>
        </select>
      </label>
      <p>{status}</p>
      <p>
        <span className="stale">Highlighted</span>: password unchanged for over a year,
        or no access for 90+ days
      </p>
      <table>
        <thead>
          <tr>
            {Object.values(columns).map((label) => (
              <th key={label}>{label}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {shownUsers.map((user) => (
            <tr key={user.user} className={isStale(user) ? 'stale' : ''}>
              {Object.keys(columns).map((key) => (
                <td key={key}>
                  {key === 'mfa' ? (user.mfa ? 'Yes' : 'No') : user[key]}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </main>
  )
}

export default App
