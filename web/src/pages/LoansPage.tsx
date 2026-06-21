import { useCallback, useEffect, useState } from 'react'
import { api, type Loan } from '../api'
import { useAuth } from '../auth'

function formatMoney(cents: number) {
  return (cents / 100).toFixed(2)
}

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString('ru-RU', { dateStyle: 'short', timeStyle: 'short' })
}

function isOverdue(l: Loan) {
  return !l.returned_at && new Date(l.due_at) < new Date()
}

function isDueSoon(l: Loan) {
  if (l.returned_at) return false
  const due = new Date(l.due_at).getTime()
  const now = Date.now()
  const day = 24 * 60 * 60 * 1000
  return due > now && due - now <= day
}

export default function LoansPage() {
  const { user } = useAuth()
  const [loans, setLoans] = useState<Loan[]>([])
  const [msg, setMsg] = useState<{ type: 'ok' | 'err'; text: string } | null>(null)

  const load = useCallback(async () => {
    try {
      const r = await api.loans()
      setLoans(r.loans)
    } catch (e) {
      setMsg({ type: 'err', text: e instanceof Error ? e.message : 'Ошибка загрузки' })
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  async function ret(id: number) {
    setMsg(null)
    try {
      const r = await api.returnLoan(id)
      const fine = r.fine_cents
      setMsg({
        type: 'ok',
        text:
          fine > 0
            ? `Возврат оформлен. Штраф за просрочку: ${formatMoney(fine)} (руб.)`
            : 'Книга возвращена в срок, штрафа нет.',
      })
      await load()
    } catch (ex) {
      setMsg({ type: 'err', text: ex instanceof Error ? ex.message : 'Ошибка' })
    }
  }

  const isLib = user?.role === 'librarian'

  return (
    <div>
      <h1>{isLib ? 'Все выдачи' : 'Мои выдачи'}</h1>
      <p style={{ color: 'var(--muted)', marginBottom: '1rem' }}>
        Верните книгу до срока — иначе при возврате начислится штраф по дням просрочки.
      </p>
      {msg && <div className={`msg ${msg.type === 'ok' ? 'msg-ok' : 'msg-err'}`}>{msg.text}</div>}
      <div className="stack" style={{ gap: '1rem' }}>
        {loans.length === 0 && <p style={{ color: 'var(--muted)' }}>Выдач пока нет.</p>}
        {loans.map((l) => (
          <div
            key={l.id}
            className={`card${isOverdue(l) ? ' card-overdue' : isDueSoon(l) ? ' card-due-soon' : ''}`}
          >
            <div className="book-row">
              <div>
                <strong>{l.book?.title ?? `Книга #${l.book_id}`}</strong>
                {!l.returned_at && isOverdue(l) && (
                  <span className="badge badge-overdue" style={{ marginLeft: '0.5rem' }}>
                    просрочено
                  </span>
                )}
                {!l.returned_at && isDueSoon(l) && (
                  <span className="badge badge-due-soon" style={{ marginLeft: '0.5rem' }}>
                    скоро срок
                  </span>
                )}
                <div className="book-meta">{l.book?.author}</div>
                <div className="book-meta" style={{ marginTop: '0.5rem' }}>
                  Выдано: {fmtDate(l.borrowed_at)} · вернуть до: <strong>{fmtDate(l.due_at)}</strong>
                </div>
                {l.returned_at && (
                  <div className="book-meta" style={{ marginTop: '0.25rem', color: 'var(--ok)' }}>
                    Возвращено: {fmtDate(l.returned_at)}
                  </div>
                )}
                {l.fine_cents > 0 && (
                  <div className="book-meta" style={{ marginTop: '0.25rem', color: 'var(--danger)' }}>
                    Штраф по этой выдаче: {formatMoney(l.fine_cents)} руб.
                  </div>
                )}
                {isLib && <div className="book-meta">user_id: {l.user_id}</div>}
              </div>
              {!l.returned_at && (
                <button type="button" className="btn btn-ghost btn-sm" onClick={() => void ret(l.id)}>
                  Вернуть
                </button>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
