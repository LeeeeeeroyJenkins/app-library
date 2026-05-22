import type { ReactNode } from 'react'
import { Navigate, Route, Routes, Link } from 'react-router-dom'
import { AuthProvider, useAuth } from './auth'
import BooksPage from './pages/BooksPage'
import LoansPage from './pages/LoansPage'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'

function Nav() {
  const { user, logout } = useAuth()
  return (
    <nav className="nav">
      <Link to="/" className="nav-brand">
        📚 Каталог
      </Link>
      <div className="nav-links">
        <Link to="/">Книги</Link>
        {user && <Link to="/loans">Мои выдачи</Link>}
        {user ? (
          <>
            <span className="badge" style={{ maxWidth: '200px', overflow: 'hidden', textOverflow: 'ellipsis' }}>
              {user.email}
            </span>
            {user.role === 'librarian' && <span className="badge badge-lib">библиотекарь</span>}
            <button type="button" className="btn btn-ghost btn-sm" onClick={logout}>
              Выйти
            </button>
          </>
        ) : (
          <>
            <Link to="/login">Вход</Link>
            <Link to="/register">Регистрация</Link>
          </>
        )}
      </div>
    </nav>
  )
}

function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="layout">
      <Nav />
      {children}
    </div>
  )
}

function RequireAuth({ children }: { children: ReactNode }) {
  const { user, loading } = useAuth()
  if (loading) return <div className="layout">Загрузка…</div>
  if (!user) return <Navigate to="/login" replace />
  return <>{children}</>
}

function AppRoutes() {
  return (
    <Routes>
      <Route
        path="/"
        element={
          <Layout>
            <BooksPage />
          </Layout>
        }
      />
      <Route
        path="/login"
        element={
          <Layout>
            <LoginPage />
          </Layout>
        }
      />
      <Route
        path="/register"
        element={
          <Layout>
            <RegisterPage />
          </Layout>
        }
      />
      <Route
        path="/loans"
        element={
          <RequireAuth>
            <Layout>
              <LoansPage />
            </Layout>
          </RequireAuth>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <AppRoutes />
    </AuthProvider>
  )
}
