# Evntly Backend

Go API for Evntly, an AI event planning and vendor lead platform.

## Stack

- Go
- Gin
- MongoDB
- JWT auth
- Template-based event generation

## Local Setup

1. Install Go 1.22+.
2. Copy `.env.example` to `.env`.
3. Set `MONGODB_URI` and `JWT_SECRET`.
4. Run:

```bash
go mod tidy
go run ./cmd/api
```

The API starts on `http://localhost:8080`.

For full localhost and Postman testing, see:

- `docs/LOCAL_TESTING.md`
- `postman/Evntly.postman_collection.json`

For production planning, see:

- `docs/PRODUCTION_DEPLOYMENT.md`

## Key Routes

- `GET /health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`
- `POST /api/v1/events`
- `GET /api/v1/events`
- `POST /api/v1/events/:id/generate/all`
- `GET /api/v1/vendors`
- `POST /api/v1/vendors`
- `GET /api/v1/vendors/compare`
