# Northstarz.ai — Lead Generation System

## Quick Start (5 minutes)

### Prerequisites
- Go 1.21+
- Node.js 18+
- Docker Desktop (for PostgreSQL)
- Git

---

## Step 1 — Start PostgreSQL

```bash
cd northstarz-leadgen
docker-compose up -d
```

PostgreSQL will start on port 5432. The `postgres_data` volume persists your data.

---

## Step 2 — Start the Backend

```bash
cd backend

# Copy env file
cp .env.example .env

# Download Go dependencies
go mod tidy

# Run the server (auto-migrates DB and seeds mock data)
go run cmd/api/main.go
```

Backend runs at **http://localhost:8080**

The seed data creates:
- **Admin**: admin@northstarz.ai / admin123
- **SDR 1**: sdr@northstarz.ai / sdr123
- **SDR 2**: sdr2@northstarz.ai / sdr123
- **10 mock leads** (TCS, Infosys, HDFC, HCL, Bajaj Finserv, Cognizant, Axis Bank, Wipro, ICICI, Tech Mahindra)
- **5 mock replies** (INTERESTED, OBJECTION, OOO, REQUEST_FOR_INFO, NOT_INTERESTED)
- **3 mock bookings** (2 upcoming, 1 completed)
- **3 campaigns** (2 active, 1 draft)

---

## Step 3 — Start the Frontend

```bash
cd frontend

# Install dependencies
npm install

# Start dev server
npm run dev
```

Frontend runs at **http://localhost:3000**

API calls are proxied to backend at port 8080 via Vite config.

---

## Demo Credentials

| Role  | Email                   | Password  |
|-------|-------------------------|-----------|
| Admin | admin@northstarz.ai     | admin123  |
| SDR   | sdr@northstarz.ai       | sdr123    |

---

## Connecting Real Integrations (Later)

Edit `backend/.env` and fill in:

```env
# Phantombuster — LinkedIn scraping
PHANTOMBUSTER_API_KEY=your_key_here

# Signal Hire — Email verification
SIGNAL_HIRE_API_KEY=your_key_here

# Clay — Enrichment + AI scoring + Email generation
CLAY_WEBHOOK_URL=https://api.clay.com/webhooks/your_table_id

# Instantly — Email sending + reply tracking
INSTANTLY_API_KEY=your_key_here

# HubSpot — CRM sync
HUBSPOT_API_KEY=your_key_here

# Calendly — Demo booking webhook
CALENDLY_WEBHOOK_SECRET=your_secret_here

# Slack — Sales rep alerts
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/your/webhook/url
```

All webhook stubs are in `backend/internal/handlers/webhooks.go`
All service stubs are in `backend/internal/services/mock_services.go`

---

## n8n Setup (Workflow Orchestration)

### Install n8n
```bash
npx n8n
# OR
docker run -it --rm --name n8n -p 5678:5678 n8nio/n8n
```

n8n runs at **http://localhost:5678**

### Workflows to Build (5 total)

1. **Lead Sourcing** — Cron (8 AM IST) → Phantombuster → Signal Hire → POST /webhooks/phantombuster
2. **Enrichment** — Webhook trigger → Clay enrichment → POST /webhooks/clay
3. **Outreach Sequence** — Campaign launch trigger → Instantly API (Day 1, 4, 9, 16)
4. **Reply Handler** — Instantly webhook → POST /webhooks/instantly
5. **Demo Booking** — Calendly webhook → POST /webhooks/calendly

Each webhook endpoint in the backend is a stub — fully functional when the matching service is configured.

---

## API Reference

### Auth
```
POST /api/auth/login          { email, password }
GET  /api/auth/me             (requires JWT)
```

### Leads
```
GET    /api/leads             ?tier=HOT&status=new&search=...&page=1&limit=20
GET    /api/leads/stats
GET    /api/leads/:id
PATCH  /api/leads/:id         { status?, tier?, ... }
POST   /api/leads/bulk        { ids: [], action: "disqualify|mark_interested|export|push_hubspot" }
GET    /api/leads/:id/emails
POST   /api/leads/:id/emails/generate
```

### Emails
```
PATCH  /api/emails/:id/approve
POST   /api/emails/:id/send
PATCH  /api/emails/:id        { subject?, body? }
```

### Replies (Inbox)
```
GET    /api/replies           ?classification=INTERESTED&handled=false
GET    /api/replies/:id
POST   /api/replies/:id/classify
POST   /api/replies/:id/handle
POST   /api/replies/:id/respond   { body }
```

### Analytics
```
GET    /api/analytics/funnel
GET    /api/analytics/metrics
GET    /api/analytics/timeline
```

### Bookings
```
GET    /api/bookings          ?status=scheduled
GET    /api/bookings/:id
PATCH  /api/bookings/:id/status  { status }
```

### Campaigns
```
GET    /api/campaigns
POST   /api/campaigns         { name, lead_ids: [] }
POST   /api/campaigns/:id/launch
POST   /api/campaigns/:id/pause
```

### Webhooks (no auth — add HMAC verification before going live)
```
POST   /webhooks/phantombuster
POST   /webhooks/clay
POST   /webhooks/instantly
POST   /webhooks/calendly
POST   /webhooks/hubspot
```
