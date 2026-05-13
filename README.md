# ITSTEP Connect — децентрализованная система для колледжа ITSTEP

Web-приложение объединяет функции студенческой соцсети, навигации внутри колледжа, клубов, новостей и внутреннего цифрового помощника.

## Технологии

**Frontend:** React + TypeScript + Vite + React Router  
**Backend:** Go + Gin + GORM + SQLite  
**Auth:** JWT + bcrypt  
**API:** REST + JSON  
**SQL:** SQLite база `itstep.db`  
**NoSQL часть:** описана в `docs/NOSQL.md` как возможное расширение для чатов/уведомлений через MongoDB.

## Что реализовано

- Регистрация, вход, выход.
- JWT-токен в `localStorage`.
- Роли `student` и `admin`.
- Профиль пользователя.
- Лента постов.
- Комментарии и реакции.
- Заявки в друзья.
- Список друзей.
- Личные сообщения.
- Клубы и вступление в клуб.
- Новости колледжа.
- Навигационный раздел для студентов.
- Поиск по пользователям, постам, клубам и новостям.
- Админ-панель: управление пользователями, клубами и новостями.

## Тестовые аккаунты

После первого запуска backend сам создаёт тестовые данные.

**Студент:**

```txt
email: student@itstep.kz
password: student123
```

**Админ:**

```txt
email: admin@itstep.kz
password: admin123
```

## Запуск проекта

Открой папку проекта в VS Code.

### 1. Запуск backend

```bash
cd backend
go mod tidy
go run .
```

Backend будет работать тут:

```txt
http://localhost:8080
```

### 2. Запуск frontend

Открой второй терминал:

```bash
cd frontend
npm install
npm run dev
```

Frontend будет работать тут:

```txt
http://localhost:5173
```

## Структура проекта

```txt
itstep-decentralized-system/
  backend/
    config/          подключение БД и конфиг
    models/          сущности базы данных
    middleware/      JWT и проверка роли admin
    utils/           JWT и bcrypt
    repositories/    слой доступа к базе
    services/        бизнес-логика
    handlers/        HTTP handlers/controllers
    routes/          REST routes
    main.go          запуск приложения
  frontend/
    src/
      api/           API-клиент
      components/    переиспользуемые компоненты
      context/       AuthContext
      pages/         страницы приложения
      styles/        CSS
      types/         TypeScript-типы
  docs/
    ARCHITECTURE.md
    ERD.md
    NOSQL.md
    POSTMAN.md
```

## Основные REST endpoints

### Auth

```txt
POST /api/auth/register
POST /api/auth/login
GET  /api/me
PUT  /api/me
```

### Posts

```txt
GET    /api/posts
POST   /api/posts
PUT    /api/posts/:id
DELETE /api/posts/:id
POST   /api/posts/:id/comments
POST   /api/posts/:id/reactions
```

### Friends

```txt
POST   /api/friends/request/:id
GET    /api/friends/requests
POST   /api/friends/requests/:id
GET    /api/friends
DELETE /api/friends/:id
```

### Messages

```txt
POST /api/messages/:id
GET  /api/messages/:id
```

### Clubs

```txt
GET  /api/clubs
POST /api/clubs/:id/join
```

### News

```txt
GET /api/news
```

### Admin

```txt
GET    /api/admin/users
DELETE /api/admin/users/:id
POST   /api/admin/clubs
PUT    /api/admin/clubs/:id
DELETE /api/admin/clubs/:id
POST   /api/admin/news
PUT    /api/admin/news/:id
DELETE /api/admin/news/:id
```

## Как отправлять запросы с токеном

После логина скопируй `token` и добавляй в headers:

```txt
Authorization: Bearer ТВОЙ_ТОКЕН
Content-Type: application/json
```

## Что можно улучшить для защиты проекта

- Добавить WebSocket для настоящего live-чата.
- Добавить загрузку аватаров на сервер.
- Добавить пагинацию постов.
- Добавить MongoDB для сообщений и уведомлений.
- Добавить Postman Collection через экспорт из Postman.
- Добавить unit-тесты.
