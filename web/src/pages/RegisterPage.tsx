import { FormEvent, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth'

export default function RegisterPage() {
  const { register, user } = useAuth()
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
      await register(email, password)
      nav('/')
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Ошибка')
    }
  }

  if (user) return null

  return (
    <div className="card" style={{ maxWidth: 400, margin: '0 auto' }}>
      <h1>Регистрация</h1>
      <p style={{ color: 'var(--muted)', marginBottom: '1.25rem' }}>Новые пользователи получают роль «читатель» и могут брать книги.</p>
      {err && <div className="msg msg-err">{err}</div>}
      <form className="stack" onSubmit={onSubmit}>
        <div>
          <div className="label">Email</div>
          <input value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" required />
        </div>
        <div>
          <div className="label">Пароль (мин. 6 символов)</div>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="new-password"
            minLength={6}
            required
          />
        </div>
        <button type="submit" className="btn btn-primary">
          Создать аккаунт
        </button>
      </form>
      <p style={{ marginTop: '1rem', fontSize: '0.9rem' }}>
        Уже есть аккаунт? <Link to="/login">Вход</Link>
      </p>
    </div>
  )
}
