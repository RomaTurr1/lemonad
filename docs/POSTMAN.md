# Документация для Postman

## Как оформить Postman

1. Открой Postman.
2. Создай Collection: `ITSTEP Connect API`.
3. Создай переменную коллекции:

```txt
baseUrl = http://localhost:8080/api
token = сюда_вставить_jwt_после_логина
```

4. Для защищённых запросов добавь Authorization:

```txt
Type: Bearer Token
Token: {{token}}
```

## Примеры запросов

### Register

POST `{{baseUrl}}/auth/register`

```json
{
  "email": "new@student.kz",
  "password": "123456",
  "firstName": "New",
  "lastName": "Student"
}
```

### Login

POST `{{baseUrl}}/auth/login`

```json
{
  "email": "student@itstep.kz",
  "password": "student123"
}
```

### Create post

POST `{{baseUrl}}/posts`

```json
{
  "content": "Мой первый пост в ITSTEP Connect"
}
```

### Comment post

POST `{{baseUrl}}/posts/1/comments`

```json
{
  "text": "Хороший пост!"
}
```

### React post

POST `{{baseUrl}}/posts/1/reactions`

```json
{
  "type": "like"
}
```

### Search

GET `{{baseUrl}}/search?q=web`

### Create club as admin

POST `{{baseUrl}}/admin/clubs`

```json
{
  "name": "Design Club",
  "description": "Клуб UI/UX дизайна",
  "schedule": "Вторник 15:00",
  "contact": "design@itstep.kz"
}
```
