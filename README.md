# NutriVa

NutriVa is a wellness authentication experience built with Vue 3, TypeScript, Tailwind CSS, and Vite, backed by a Go API using Gin and PostgreSQL.

The root `src/App.vue` assembles the brand panel and `src/components/signInPage.vue`. Tailwind is configured through the Vite plugin, with global font settings in `src/assets/main.css`.

## Run the frontend

```sh
npm install
npm run dev
```

By default, the frontend sends API requests to `http://localhost:8080`. Set `VITE_API_URL` if your API is hosted elsewhere.

## Run the backend

Create `backend/.env` with your PostgreSQL credentials and a secure JWT secret:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=nutriva
DB_SSLMODE=disable
JWT_SECRET=replace-with-a-random-secret-at-least-32-characters
FRONTEND_ORIGIN=http://localhost:5173
```

The database must contain a `users` table with these columns: `id` (automatically generated UUID), `full_name`, `email` (unique), `password_hash`, `role`, `phone` (nullable), `is_active`, `created_at`, and `updated_at`. Sign-up creates users with the `patient` role. Run your database schema migration before starting the backend if the table does not exist yet.

```sh
cd backend
go run ./cmd/server
```

## API endpoints

- `POST /api/auth/signup` — JSON `{ "full_name": "Your Name", "email": "name@example.com", "password": "at-least-8-characters" }`
- `POST /api/auth/login` — JSON `{ "email": "name@example.com", "password": "your-password" }`
- `GET /api/health`

Sign-up and sign-in return the user profile and a signed HMAC bearer token that expires after 24 hours. Passwords are hashed with bcrypt and are never returned to the frontend.

## Project commands

```sh
npm run build
npm run test:unit
npm run test:e2e
```
