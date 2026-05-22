import { FormEvent, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth'

export default function LoginPage() {
  const { login, user } = useAuth()
  const nav = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [err, setErr] = useState('')

  useEffect(() => {
    if (user) nav('/', { replace: true })
  }, [user, nav])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setErr('')
    try {
      await login(email, password)
      nav('/')
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Ошибка')
    }
  }

  if (user) return null

  return (
    <div className="card" style={{ maxWidth: 400, margin: '0 auto' }}>
      <h1>Вход</h1>
      <p className="book-meta" style={{ marginBottom: '1.25rem' }}>
        Тестовый библиотекарь: <code>librarian@library.local</code> / <code>librarian123</code>
      </p>
      {err && <div className="msg msg-err">{err}</div>}
      <form className="stack" onSubmit={onSubmit}>
        <div>
          <div className="label">Email</div>
          <input value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" required />
        </div>
        <div>
          <div className="label">Пароль</div>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="current-password"
            required
          />
        </div>
        <button type="submit" className="btn btn-primary">
          Войти
        </button>
      </form>
      <p style={{ marginTop: '1rem', fontSize: '0.9rem' }}>
        Нет аккаунта? <Link to="/register">Регистрация</Link>
      </p>
    </div>
  )
}
