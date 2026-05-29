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
| Backend | Go 1.26, [chi](https://github.com/go-chi/chi), PostgreSQL, pgx, JWT, bcrypt |
| Frontend | React 18, TypeScript, Vite, React Router, nginx |
| База данных | PostgreSQL 16 |

## Структура проекта

```
app-library/
├── backend/                 # Go API
│   ├── cmd/server/          # Точка входа, миграции
│   ├── Dockerfile
│   └── internal/            # config, handlers, repository, auth, middleware
├── web/                     # React SPA
│   ├── Dockerfile
│   ├── nginx.conf           # Прокси /api → backend в контейнере
│   └── src/
│       ├── pages/           # BooksPage, LoansPage, LoginPage, RegisterPage
│       ├── api.ts           # Клиент REST API
│       └── auth.tsx         # Контекст авторизации
└── docker-compose.yml       # PostgreSQL + backend + frontend
```

## Быстрый старт (Docker)

### Требования

- [Docker](https://www.docker.com/) и Docker Compose

### Запуск

Из корня репозитория:

```bash
docker compose up --build
```

После сборки приложение доступно:

| Сервис | URL |
|--------|-----|
| **Веб-интерфейс** | http://localhost:8088 |
| **API** | http://localhost:8080/api/v1 |
| **PostgreSQL** | `localhost:5432` (user/pass/db: `library`) |

Остановка:

```bash
docker compose down
```

Удалить данные БД:

```bash
docker compose down -v
```

При первом запуске backend автоматически применяет миграции и создаёт учётную запись библиотекаря.

## Локальная разработка (без Docker для приложения)

### Требования

- [Go](https://go.dev/) 1.26+
- [Node.js](https://nodejs.org/) 18+ и npm
- PostgreSQL (можно поднять только БД: `docker compose up -d db`)

### 1. База данных

```bash
docker compose up -d db
```

Строка подключения по умолчанию: `postgres://library:library@localhost:5432/library?sslmode=disable`

### 2. Backend

```bash
cd backend
cp .env.example .env   # опционально, для локальных переопределений
go run ./cmd/server
```

Сервер слушает порт **8080**. При локальном запуске опционально читается `backend/.env` (не перезаписывает уже заданные переменные окружения).

### 3. Frontend

```bash
cd web
npm install
npm run dev
```

Интерфейс откроется на **http://localhost:5173**. Запросы к `/api` проксируются на backend (`vite.config.ts`).

## Учётные данные по умолчанию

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
| `SEED_LIBRARIAN_EMAIL` | `librarian@library.local` | Email seed-аккаунта библиотекаря |
| `SEED_LIBRARIAN_PASSWORD` | `librarian123` | Пароль seed-аккаунта библиотекаря |
| `APP_ENV` | — | Если `production`, запрещает дефолтный `JWT_SECRET` |

Шаблон для локальной разработки: `backend/.env.example` → скопировать в `backend/.env`.

Невалидные значения (например, `LOAN_DAYS=abc`) останавливают запуск с ошибкой.

В Docker значения задаются в `docker-compose.yml` (секция `backend.environment`).

Пример локального запуска с переопределением:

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

## Сборка образов вручную

```bash
docker compose build
```

Отдельно:

```bash
docker build -t library-backend ./backend
docker build -t library-web ./web
```

## Лицензия

Pet-проект для обучения и демонстрации.
