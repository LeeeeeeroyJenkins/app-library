import { useCallback, useEffect, useState } from 'react'
import { api, type Notification } from '../api'

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString('ru-RU', { dateStyle: 'short', timeStyle: 'short' })
}

function typeLabel(type: Notification['type']) {
  switch (type) {
    case 'loan_borrowed':
      return 'Выдача'
    case 'loan_due_soon':
      return 'Срок возврата'
    case 'loan_overdue':
      return 'Просрочка'
    case 'loan_returned':
      return 'Возврат'
    case 'loan_returned_fine':
      return 'Штраф'
    default:
      return type
  }
}

function typeClass(type: Notification['type']) {
  if (type === 'loan_overdue' || type === 'loan_returned_fine') return 'badge-overdue'
  if (type === 'loan_due_soon') return 'badge-due-soon'
  return 'badge-info'
}

export default function NotificationsPage() {
  const [items, setItems] = useState<Notification[]>([])
  const [unread, setUnread] = useState(0)
  const [msg, setMsg] = useState<{ type: 'ok' | 'err'; text: string } | null>(null)

  const load = useCallback(async () => {
    try {
      const r = await api.notifications()
      setItems(r.notifications)
      setUnread(r.unread_count)
    } catch (e) {
      setMsg({ type: 'err', text: e instanceof Error ? e.message : 'Ошибка загрузки' })
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  async function markRead(id: number) {
    setMsg(null)
    try {
      await api.markNotificationRead(id)
      await load()
    } catch (e) {
      setMsg({ type: 'err', text: e instanceof Error ? e.message : 'Ошибка' })
    }
  }

  async function markAllRead() {
    setMsg(null)
    try {
      await api.markAllNotificationsRead()
      await load()
    } catch (e) {
      setMsg({ type: 'err', text: e instanceof Error ? e.message : 'Ошибка' })
    }
  }

  return (
    <div>
      <div className="page-header">
        <h1>Уведомления</h1>
        {unread > 0 && (
          <button type="button" className="btn btn-ghost btn-sm" onClick={() => void markAllRead()}>
            Прочитать все ({unread})
          </button>
        )}
      </div>
      <p style={{ color: 'var(--muted)', marginBottom: '1rem' }}>
        Напоминания о сроках возврата, просрочках и результатах возврата книг.
      </p>
      {msg && <div className={`msg ${msg.type === 'ok' ? 'msg-ok' : 'msg-err'}`}>{msg.text}</div>}
      <div className="stack" style={{ gap: '1rem' }}>
        {items.length === 0 && <p style={{ color: 'var(--muted)' }}>Уведомлений пока нет.</p>}
        {items.map((n) => (
          <div
            key={n.id}
            className={`card notification-card${n.read_at ? '' : ' notification-unread'}`}
          >
            <div className="notification-row">
              <div>
                <div className="notification-head">
                  <span className={`badge ${typeClass(n.type)}`}>{typeLabel(n.type)}</span>
                  <span className="book-meta">{fmtDate(n.created_at)}</span>
                </div>
                <strong>{n.title}</strong>
                <p className="notification-body">{n.body}</p>
              </div>
              {!n.read_at && (
                <button type="button" className="btn btn-ghost btn-sm" onClick={() => void markRead(n.id)}>
                  Прочитано
                </button>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
