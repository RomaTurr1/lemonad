# Архитектурная схема

## Общая архитектура

```txt
[React Frontend]
        |
        | HTTP REST JSON
        v
[Go Gin Backend]
        |
        | GORM
        v
[SQLite Database]
```

## Backend layers

```txt
routes -> handlers/controllers -> services/usecases -> repositories -> models -> database
```

- `routes` — регистрирует REST endpoints.
- `handlers` — принимает HTTP-запросы и возвращает JSON.
- `services` — бизнес-логика: регистрация, логин, токены.
- `repositories` — доступ к базе данных.
- `models` — таблицы и связи.
- `middleware` — проверка JWT и роли администратора.
- `utils` — bcrypt и JWT.

## Frontend layers

```txt
pages -> components -> api/client -> backend
context/AuthContext -> хранение пользователя и токена
```

- `pages` — страницы: Feed, Profile, Clubs, News, Admin.
- `components` — Layout, Card и переиспользуемые UI-блоки.
- `api` — единая функция для REST-запросов.
- `context` — состояние авторизации.
- `types` — TypeScript-интерфейсы.
