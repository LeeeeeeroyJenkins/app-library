export type Role = 'user' | 'librarian'

export type User = {
  id: number
  email: string
  role: Role
}

export type Book = {
  id: number
  title: string
  author: string
  isbn: string
  total_copies: number
  available_copies: number
  created_at: string
}

export type Loan = {
  id: number
  user_id: number
  book_id: number
  borrowed_at: string
  due_at: string
  returned_at?: string | null
  fine_cents: number
  book?: Book
}

export type NotificationType =
  | 'loan_borrowed'
  | 'loan_due_soon'
  | 'loan_overdue'
  | 'loan_returned'
  | 'loan_returned_fine'

export type Notification = {
  id: number
  user_id: number
  loan_id?: number | null
  type: NotificationType
  title: string
  body: string
  read_at?: string | null
  created_at: string
}

const TOKEN_KEY = 'library_token'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(t: string | null) {
  if (t) localStorage.setItem(TOKEN_KEY, t)
  else localStorage.removeItem(TOKEN_KEY)
}

async function req<T>(
  path: string,
  opts: RequestInit & { auth?: boolean } = {},
): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(opts.headers as Record<string, string>),
  }
  if (opts.auth !== false) {
    const t = getToken()
    if (t) headers.Authorization = `Bearer ${t}`
  }
  const res = await fetch(`/api/v1${path}`, { ...opts, headers })
  if (res.status === 204) return undefined as T
  const text = await res.text()
  let data: unknown = null
  try {
    data = text ? JSON.parse(text) : null
  } catch {
    data = { error: text }
  }
  if (!res.ok) {
    const err = (data as { error?: string })?.error ?? res.statusText
    throw new Error(err)
  }
  return data as T
}

export const api = {
  register: (email: string, password: string) =>
    req<{ user: User; access_token: string }>('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
      auth: false,
    }),
  login: (email: string, password: string) =>
    req<{ user: User; access_token: string }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
      auth: false,
    }),
  me: () => req<{ id: number; email: string; role: Role }>('/me'),
  books: () => req<{ books: Book[] }>('/books', { auth: false }),
  createBook: (b: { title: string; author: string; isbn: string; copies: number }) =>
    req<{ book: Book }>('/books', { method: 'POST', body: JSON.stringify(b) }),
  deleteBook: (id: number) =>
    req<void>(`/books/${id}`, { method: 'DELETE' }),
  borrow: (book_id: number) =>
    req<{ loan: Loan }>('/loans', { method: 'POST', body: JSON.stringify({ book_id }) }),
  returnLoan: (id: number) =>
    req<{ loan: Loan; fine_cents: number }>(`/loans/${id}/return`, { method: 'POST', body: '{}' }),
  loans: () => req<{ loans: Loan[] }>('/loans'),
  notifications: () =>
    req<{ notifications: Notification[]; unread_count: number }>('/notifications'),
  markNotificationRead: (id: number) =>
    req<void>(`/notifications/${id}/read`, { method: 'PATCH' }),
  markAllNotificationsRead: () =>
    req<void>('/notifications/read-all', { method: 'POST', body: '{}' }),
}
