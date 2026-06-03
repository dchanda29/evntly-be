# Evntly Production Deployment Plan

Goal: launch Evntly with zero upfront platform spend, then upgrade only after revenue validates demand.

## 1. Production Architecture

```text
User Browser
  |
  v
Static Frontend Hosting
  |
  v
Go Backend API
  |
  v
MongoDB Atlas M0
```

Initial production services:

- Frontend: static exported Next.js site.
- Backend: Go web service.
- Database: MongoDB Atlas M0 free cluster.
- Payments: manual UPI/Razorpay Payment Links first.
- AI: template engine first.

## 2. Backend Deployment

Recommended first backend host:

- Render Go Web Service.

Render supports deploying Go web servers from a GitHub repository. Use the backend repo:

```text
https://github.com/dchanda29/evntly-be
```

Render settings:

```text
Runtime: Go
Build Command: go build -tags netgo -ldflags "-s -w" -o app ./cmd/api
Start Command: ./app
Health Check Path: /health
```

Environment variables:

```text
PORT=10000
APP_ENV=production
MONGODB_URI=<mongodb-atlas-uri>
MONGODB_DATABASE=evntly
JWT_SECRET=<long-random-secret>
FRONTEND_URL=<frontend-production-url>
AI_PROVIDER=template
```

Notes:

- Render injects its own `PORT` for web services, so keep the app reading `PORT`.
- Add `/health` as the health check path.
- Use a long random `JWT_SECRET`.

## 3. Database Deployment

Use MongoDB Atlas M0.

Setup:

1. Create a free M0 cluster.
2. Create a database user.
3. Add Render outbound access. For the first launch, you can allow `0.0.0.0/0` temporarily, then tighten access later if the hosting provider supports stable outbound IPs.
4. Copy the connection string into backend `MONGODB_URI`.

Database name:

```text
evntly
```

Collections are created automatically when data is inserted.

## 4. Frontend Deployment

Frontend repo:

```text
https://github.com/dchanda29/evntly-fe
```

Recommended options:

1. Render Static Site if a free static option is available.
2. Cloudflare Pages for static export hosting.
3. Render Web Service only if future Next.js server features are needed.

Current frontend is configured for static export, so the cheapest direction is static hosting.

Render static settings:

```text
Build Command: npm install && npm run build
Publish Directory: out
```

Environment variable:

```text
NEXT_PUBLIC_API_URL=<backend-production-url>
```

## 5. Revenue-First Payment Setup

Do not integrate a payment gateway as a blocker for launch.

Start with:

- UPI QR.
- Razorpay Payment Links.
- Manual admin confirmation.

Backend should track:

- Vendor plan: `FREE_VENDOR` or `FEATURED_VENDOR`.
- Lead payment status: `UNPAID`, `PAID`, or `WAIVED`.
- Manual payment records.

First paid offers:

```text
Featured Vendor: INR 499/month
Verified Lead: INR 49 to INR 199
Premium Event Plan: INR 99 to INR 299 one-time
```

## 6. Launch Sequence

1. Deploy MongoDB Atlas M0.
2. Deploy backend.
3. Test `/health`.
4. Import Postman collection.
5. Register a test user.
6. Create a test event.
7. Generate a test plan.
8. Create 20 to 30 seeded vendors.
9. Deploy frontend.
10. Set backend `FRONTEND_URL` to the production frontend URL.
11. Set frontend `NEXT_PUBLIC_API_URL` to backend production URL.
12. Run smoke tests.
13. Start vendor onboarding manually.

## 7. Production Smoke Tests

Run in Postman with:

```text
base_url=<backend-production-url>
```

Test:

- `GET /health`
- `POST /api/v1/auth/register`
- `GET /api/v1/auth/me`
- `POST /api/v1/events`
- `POST /api/v1/events/:id/generate/all`
- `POST /api/v1/vendors`
- `GET /api/v1/vendors/compare`

## 8. Upgrade Triggers

Stay free until one of these happens:

- Free backend instance limits hurt demos or onboarding.
- MongoDB M0 storage becomes too small.
- You have at least 10 paying vendors.
- You need automated payments.
- You need real LLM generation instead of templates.

Upgrade order:

1. Backend hosting.
2. Database.
3. Payment automation.
4. AI provider.
5. Email/SMS.
6. Queue/workflow system.

## 9. First 30-Day Production Goal

Targets:

- 50 users registered.
- 100 event plans generated.
- 30 vendors listed.
- 5 paid featured vendors.
- 20 vendor leads.
- INR 2,000 to INR 5,000 first revenue.
