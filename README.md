# FumiChat

Месенджер із сервером на Go (REST, WebSocket, PostgreSQL) та настільним клієнтом на Qt 6 / QML.

## Сервер

1. Створити базу даних PostgreSQL та окремого користувача для застосунку.
2. Скопіювати `FumiServer/.env.example` у `FumiServer/.env` і заповнити `JWT_SECRET` та `DB_URL`.
3. Запустити:

```
cd FumiServer
go run .
```

Таблиці створюються під час запуску сервера.

| Змінна | Призначення |
|---|---|
| `JWT_SECRET` | ключ підпису токенів, щонайменше 32 символи |
| `DB_URL` | рядок підключення до PostgreSQL |
| `PORT` | порт сервера, типово 8080 |

## Клієнт

Потрібні Qt 6.5 або новіший (модулі Quick, Network, WebSockets, Sql) та компілятор із підтримкою C++20. Проєкт `FumiClient/CMakeLists.txt` відкривається у CLion або Qt Creator.

Адреса сервера береться зі змінної `FUMI_SERVER_URL`, типово `http://localhost:8080/FumiServer/`.

Щоб запустити два клієнти на одному комп'ютері, другому передається довільний аргумент: `FumiClient.exe second`.
