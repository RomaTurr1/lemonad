# ERD проекта

```txt
users
- id PK
- email UNIQUE
- password_hash
- role
- first_name
- last_name
- group_name
- course
- direction
- avatar_url
- bio
- interests

posts
- id PK
- user_id FK -> users.id
- content
- image_url
- created_at

comments
- id PK
- post_id FK -> posts.id
- user_id FK -> users.id
- text
- created_at

reactions
- id PK
- post_id FK -> posts.id
- user_id FK -> users.id
- type

friend_requests
- id PK
- from_user_id FK -> users.id
- to_user_id FK -> users.id
- status

friendships
- id PK
- user_id FK -> users.id
- friend_id FK -> users.id

messages
- id PK
- from_user_id FK -> users.id
- to_user_id FK -> users.id
- text
- created_at

clubs
- id PK
- name
- description
- schedule
- contact
- image_url

club_members
- id PK
- club_id FK -> clubs.id
- user_id FK -> users.id

news
- id PK
- title
- content
- type
- created_at
```

## Связи

```txt
users 1 -> many posts
users 1 -> many comments
posts 1 -> many comments
posts 1 -> many reactions
users many -> many users через friendships
users many -> many clubs через club_members
users 1 -> many messages as sender
users 1 -> many messages as receiver
```
