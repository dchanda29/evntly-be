# Evntly Local Testing

This guide tests Evntly locally with:

- Backend: `http://localhost:8080`
- Frontend: `http://localhost:3000`
- Database: MongoDB Atlas free M0 cluster or local MongoDB
- API client: Postman

## 1. Prerequisites

Install:

- Go 1.22 or newer
- Node.js 18 or newer
- Postman
- A MongoDB connection string

MongoDB Atlas free clusters are suitable for development and do not expire. Create one M0 cluster, add a database user, and allow your current IP address.

## 2. Backend Setup

From `evntly-be`:

```bash
copy .env.example .env
```

Edit `.env`:

```text
PORT=8080
APP_ENV=development
MONGODB_URI=mongodb+srv://USER:PASSWORD@CLUSTER.mongodb.net/?retryWrites=true&w=majority
MONGODB_DATABASE=evntly
JWT_SECRET=replace-with-a-long-random-local-secret
FRONTEND_URL=http://localhost:3000
AI_PROVIDER=template
```

Then run:

```bash
go mod tidy
go run ./cmd/api
```

Expected output:

```text
Evntly backend listening on :8080
```

Health check:

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "data": {
    "service": "evntly-be",
    "status": "ok"
  }
}
```

## 3. Frontend Setup

From `evntly-fe`:

```bash
copy .env.example .env.local
npm install
npm run dev
```

Open:

```text
http://localhost:3000
```

The frontend currently renders the Evntly screens and is ready for API wiring.

## 4. Postman Setup

Import:

```text
postman/Evntly.postman_collection.json
```

Collection variable:

```text
base_url = http://localhost:8080
```

Run these requests in order:

1. `Health`
2. `Auth / Register User`
3. `Auth / Me`
4. `Events / Create Event`
5. `Events / List Events`
6. `Events / Generate Full Plan`
7. `Vendors / Create Vendor`
8. `Vendors / List Vendors`
9. `Vendors / Compare Vendors`

The register request automatically stores `token`.
The create event request automatically stores `event_id`.
The create vendor request automatically stores `vendor_id`.

## 5. Common Issues

If backend fails on startup:

- Check `MONGODB_URI`.
- Check Atlas IP allowlist.
- Check database username and password.
- Make sure special characters in the password are URL encoded.

If protected routes return `401`:

- Run `Auth / Register User` again.
- Confirm the collection variable `token` is populated.

If frontend cannot call backend:

- Confirm backend is running on `localhost:8080`.
- Confirm `NEXT_PUBLIC_API_URL=http://localhost:8080`.
- Confirm backend `FRONTEND_URL=http://localhost:3000`.
