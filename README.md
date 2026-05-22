# Библиотека — учёт книг и выдач

Веб-приложение для каталога книг, регистрации читателей и учёта выдач с ролями **читатель** и **библиотекарь**. Состоит из REST API на Go и SPA на React.

## Возможности

- **Каталог книг** — просмотр доступен всем, без авторизации
- **Регистрация и вход** — JWT-аутентификация
- **Выдача и возврат** — читатель может взять свободный экземпляр; срок выдачи и штрафы настраиваются на сервере
- **Роль библиотекаря** — добавление и удаление книг, просмотр всех выдач
- **Штрафы за просрочку** — начисляются автоматически при возврате книги

## Стек

| Часть | Технологии |
|-------|------------|
| Backend | Go 1.22, [chi](https://github.com/go-chi/chi), PostgreSQL, pgx, JWT, bcrypt |
| Frontend | React 18, TypeScript, Vite, React Router |
| База данных | PostgreSQL 16 |

## Структура проекта

```
app-library/
├── backend/                 # Go API
│   ├── cmd/server/          # Точка входа, миграции
│   └── internal/            # config, handlers, repository, auth, middleware
├── web/                     # React SPA
│   └── src/
│       ├── pages/           # BooksPage, LoansPage, LoginPage, RegisterPage
│       ├── api.ts           # Клиент REST API
│       └── auth.tsx         # Контекст авторизации
└── docker-compose.yml       # PostgreSQL для локальной разработки
```

## Быстрый старт

### Требования

- [Go](https://go.dev/) 1.22+
- [Node.js](https://nodejs.org/) 18+ и npm
- [Docker](https://www.docker.com/) (для PostgreSQL) — опционально, если БД уже есть

### 1. База данных

Запустите PostgreSQL через Docker:

```bash
docker compose up -d
```

По умолчанию создаётся база:

- хост: `localhost:5432`
- пользователь / пароль: `library` / `library`
- имя БД: `library`

### 2. Backend

```bash
cd backend
go run ./cmd/server
```

Сервер слушает порт **8080**. При старте автоматически:

- применяется SQL-миграция (`001_init.sql`);
- создаётся учётная запись библиотекаря (если её ещё нет).

### 3. Frontend

```bash
cd web
npm install
npm run dev
```

Интерфейс откроется на **http://localhost:5173**. Запросы к `/api` проксируются на backend (`vite.config.ts`).

## Учётные данные по умолчанию

При первом запуске backend создаёт библиотекаря:

| Email | Пароль |
|-------|--------|
| `librarian@library.local` | `librarian123` |

Обычных пользователей можно зарегистрировать через форму «Регистрация» в интерфейсе.

## Переменные окружения (backend)

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `PORT` | `8080` | Порт HTTP-сервера |
| `DATABASE_URL` | `postgres://library:library@localhost:5432/library?sslmode=disable` | Строка подключения к PostgreSQL |
| `JWT_SECRET` | `dev-secret-change-in-production` | Секрет для подписи JWT |
| `JWT_TTL_MINUTES` | `720` | Время жизни access-токена (минуты) |
| `LOAN_DAYS` | `14` | Срок выдачи книги (дней) |
| `FINE_PER_DAY_CENTS` | `5000` | Штраф за каждый день просрочки (копейки; 5000 = 50 ₽) |

Пример запуска с переопределением настроек:

```bash
JWT_SECRET=my-secret LOAN_DAYS=21 go run ./cmd/server
```

## API

Базовый путь: `/api/v1`

### Публичные

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/auth/register` | Регистрация (`email`, `password` ≥ 6 символов) |
| `POST` | `/auth/login` | Вход |
| `GET` | `/books` | Список книг |

### Для авторизованных (заголовок `Authorization: Bearer <token>`)

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/me` | Текущий пользователь |
| `GET` | `/loans` | Свои выдачи (или все — для библиотекаря) |
| `POST` | `/loans` | Взять книгу (`book_id`) |
| `POST` | `/loans/{id}/return` | Вернуть книгу |

### Только библиотекарь

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/books` | Добавить книгу (`title`, `author`, `isbn`, `copies`) |
| `DELETE` | `/books/{id}` | Удалить книгу (нельзя при активных выдачах) |

## Роли

| Роль | Возможности |
|------|-------------|
| **user** | Просмотр каталога, взятие и возврат своих книг |
| **librarian** | Всё выше + управление каталогом, просмотр всех выдач, возврат любой выдачи |

## Сборка для production

**Backend:**

```bash
cd backend
go build -o ../bin/server ./cmd/server
```

**Frontend:**

```bash
cd web
npm run build
```

Статика появится в `web/dist`. Для production настройте reverse proxy: отдавайте статику с frontend и проксируйте `/api/v1` на Go-сервер. Обязательно задайте надёжный `JWT_SECRET` и используйте PostgreSQL с SSL.

## Лицензия

Pet-проект для обучения и демонстрации.
