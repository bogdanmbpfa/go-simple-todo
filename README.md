# go-simple-todo

In-memory todo API written in Go with Gin, and a Nuxt 3 page that lists every todo.

A todo has an id, title, description, completed flag, and created/updated timestamps. Nothing is stored on disk; restarting the API clears the list.

## API

From `server/`:

```bash
go run .
```

Listens on [http://localhost:8080](http://localhost:8080). Routes:

| Method | Path | |
| --- | --- | --- |
| `POST` | `/api/todos` | Create. Body: `{ "title", "description?", "completed?" }`. Title is required. `201` |
| `GET` | `/api/todos` | Every todo, newest first. `200` |
| `PUT` | `/api/todos/:id` | Replace title, description, and completed. `404` if missing |
| `DELETE` | `/api/todos/:id` | `204`, or `404` if missing |

Blank titles and invalid JSON return `400` with `{ "error": "..." }`. The browser origin `http://localhost:3000` is allowed.

## Web

From `web/`:

```bash
pnpm install
pnpm dev
```

Opens [http://localhost:3000](http://localhost:3000). The page loads the full list, adds a todo from the form at the top, edits one in a dialog, and deletes one after a confirm dialog.

The API base URL defaults to `http://localhost:8080/api`. Override it with `NUXT_PUBLIC_API_BASE`.
