import { FormEvent, useCallback, useEffect, useState } from 'react'
import { api, type Book } from '../api'
import { useAuth } from '../auth'

export default function BooksPage() {
  const { user } = useAuth()
  const [books, setBooks] = useState<Book[]>([])
  const [msg, setMsg] = useState<{ type: 'ok' | 'err'; text: string } | null>(null)
  const [title, setTitle] = useState('')
  const [author, setAuthor] = useState('')
  const [isbn, setIsbn] = useState('')
  const [copies, setCopies] = useState(1)

  const load = useCallback(async () => {
    try {
      const r = await api.books()
      setBooks(r.books)
    } catch (e) {
      setMsg({ type: 'err', text: e instanceof Error ? e.message : 'Не удалось загрузить книги' })
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  async function addBook(e: FormEvent) {
    e.preventDefault()
    setMsg(null)
    try {
      await api.createBook({ title, author, isbn, copies })
      setTitle('')
      setAuthor('')
      setIsbn('')
      setCopies(1)
      setMsg({ type: 'ok', text: 'Книга добавлена' })
      await load()
    } catch (ex) {
      setMsg({ type: 'err', text: ex instanceof Error ? ex.message : 'Ошибка' })
    }
  }

  async function remove(id: number) {
    if (!confirm('Удалить книгу и историю выдач по ней? Активные выдачи запретят удаление.')) return
    setMsg(null)
    try {
      await api.deleteBook(id)
      setMsg({ type: 'ok', text: 'Книга удалена' })
      await load()
    } catch (ex) {
      setMsg({ type: 'err', text: ex instanceof Error ? ex.message : 'Ошибка' })
    }
  }

  async function borrow(id: number) {
    setMsg(null)
    try {
      await api.borrow(id)
      setMsg({ type: 'ok', text: 'Книга выдана на срок из настроек сервера (по умолчанию 14 дней)' })
      await load()
    } catch (ex) {
      setMsg({ type: 'err', text: ex instanceof Error ? ex.message : 'Ошибка' })
    }
  }

  const isLib = user?.role === 'librarian'

  return (
    <div>
      <h1>Книги</h1>
      <p style={{ color: 'var(--muted)', marginBottom: '1.5rem' }}>
        Каталог доступен всем. Взять книгу может любой авторизованный читатель. Штраф за просрочку начисляется при возврате: сумма за день задаётся на сервере переменной <code>FINE_PER_DAY_CENTS</code> (копейки).
      </p>
      {msg && <div className={`msg ${msg.type === 'ok' ? 'msg-ok' : 'msg-err'}`}>{msg.text}</div>}

      {isLib && (
        <div className="card" style={{ marginBottom: '1.5rem' }}>
          <h2>Добавить книгу (только библиотекарь)</h2>
          <form onSubmit={addBook} className="stack" style={{ maxWidth: 520 }}>
            <div style={{ display: 'grid', gap: '0.75rem', gridTemplateColumns: '1fr 1fr' }}>
              <div>
                <div className="label">Название</div>
                <input value={title} onChange={(e) => setTitle(e.target.value)} required />
              </div>
              <div>
                <div className="label">Автор</div>
                <input value={author} onChange={(e) => setAuthor(e.target.value)} required />
              </div>
            </div>
            <div style={{ display: 'grid', gap: '0.75rem', gridTemplateColumns: '1fr 120px' }}>
              <div>
                <div className="label">ISBN (необязательно)</div>
                <input value={isbn} onChange={(e) => setIsbn(e.target.value)} />
              </div>
              <div>
                <div className="label">Экз.</div>
                <input
                  type="number"
                  min={1}
                  value={copies}
                  onChange={(e) => setCopies(Number(e.target.value))}
                />
              </div>
            </div>
            <button type="submit" className="btn btn-primary" style={{ width: 'fit-content' }}>
              Добавить
            </button>
          </form>
        </div>
      )}

      <div className="grid-books">
        {books.length === 0 && <p style={{ color: 'var(--muted)' }}>Пока нет книг — зайдите библиотекарём и добавьте.</p>}
        {books.map((b) => (
          <div key={b.id} className="card">
            <div className="book-row">
              <div>
                <strong>{b.title}</strong>
                <div className="book-meta">{b.author}</div>
                {b.isbn && <div className="book-meta">ISBN {b.isbn}</div>}
                <div className="book-meta" style={{ marginTop: '0.35rem' }}>
                  Свободно: {b.available_copies} / {b.total_copies}
                </div>
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '0.4rem', alignItems: 'flex-end' }}>
                {user && b.available_copies > 0 && (
                  <button type="button" className="btn btn-primary btn-sm" onClick={() => void borrow(b.id)}>
                    Взять
                  </button>
                )}
                {user && b.available_copies === 0 && (
                  <span className="badge" title="Нет свободных экземпляров">
                    нет в наличии
                  </span>
                )}
                {isLib && (
                  <button type="button" className="btn btn-danger btn-sm" onClick={() => void remove(b.id)}>
                    Удалить
                  </button>
                )}
              </div>
            </div>
          </div>
        ))}
      </div>

      {!user && (
        <p style={{ marginTop: '1.5rem', color: 'var(--muted)' }}>
          <a href="/login">Войдите</a>, чтобы брать книги.
        </p>
      )}
    </div>
  )
}
