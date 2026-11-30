# Bun API

A small REST API built with [Bun](https://bun.sh) and its built-in [SQLite driver](https://bun.sh/docs/api/sqlite). No dependencies.

## Run

```sh
bun install
bun run dev
```

The server listens on `PORT` (default `3000`). Copy [.env.example](./.env.example) to `.env` to change it.

## Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Liveness check |
| `GET` | `/users` | List users |
| `GET` | `/users/:id` | Get one user |
| `POST` | `/users` | Create a user (`name`, `email`) |
| `DELETE` | `/users/:id` | Delete a user |

## Layout

- [src/index.ts](./src/index.ts) starts the server
- [src/app.ts](./src/app.ts) wires routes and middleware
- [src/router.ts](./src/router.ts) is a tiny URLPattern router
- [src/routes/users.ts](./src/routes/users.ts) holds the user endpoints

## Test

```sh
bun test
```
