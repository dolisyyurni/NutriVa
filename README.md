# NutriVa

NutriVa is a nutrition management system developed to support dietitians at a private hospital in Indonesia built with Vue 3 and Vite, backed by a Go API using Gin and PostgreSQL.

## Run the frontend

```sh
npm install
npm run dev
```

By default, the frontend sends API requests to `http://localhost:8080`. Set `VITE_API_URL` if your API is hosted elsewhere.

The shared Tailwind color palette and fonts are defined in `src/assets/global.css`. Components use named utilities such as `text-brand-600`, `bg-surface`, and `border-line`.

## Project commands

```sh
npm run build
npm run test:unit
npm run test:e2e
```
