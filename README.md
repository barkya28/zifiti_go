# ZiFiti

Go backend + React frontend converted from existing **zfship** C++ and HTML (DMM_DEV `src/zfship`, `dmmsite/src/zfship`). Reference: **DMM_PROD** dmmsite front.

## Structure

- **Backend (Go)** – `main.go`, `internal/config`, `internal/handlers`  
  - Routes mirror zfship `act=` actions: `validateLogin`, `greet`, `priceLab`, etc.
- **Frontend (React)** – `frontend/` (Vite + React)  
  - Pages: Login (from `enterLogin.html`), Greet (from `zfGreet.html`).  
  - API client in `src/api/client.js` (replaces ZFSHIP_CGI + act query).

## Run

### Backend

```bash
cd zifiti
go mod tidy
go run .
```

Runs on `:8080` by default. Set `ZIFITI_PORT`, `ZFSHIP_LOGINS`, `ZIFITI_DSN` (optional) via env.

### Frontend

```bash
cd zifiti/frontend
npm install
npm run dev
```

Open http://localhost:5173. Vite proxies `/api` to the Go server (port 8080).

## Conversion status

| C++ / HTML              | Go handler / React              |
|-------------------------|----------------------------------|
| `enterLogin` / validateLogin | `POST /api/auth/login` + Login.jsx |
| `shipLogout`            | `POST /api/auth/logout`         |
| `greet` / zfGreet.html  | `GET /api/greet` + Greet.jsx    |
| `priceLab` (zf.cxx)     | `GET/POST /api/act/priceLab` (stub) |

Further zfship actions (e.g. `vrtSelPickList`, `listVendor`, `enterInvoice`) can be added as new handlers and React pages using the same pattern.
