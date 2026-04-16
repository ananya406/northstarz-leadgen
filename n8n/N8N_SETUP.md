# n8n Setup Guide — Northstarz.ai Workflows

## Step 1 — Start n8n locally

```bash
npx n8n
```
Opens at: http://localhost:5678

---

## Step 2 — Set Environment Variables in n8n

Go to: **Settings → Environment Variables** (or set in your shell before starting n8n)

```
PHANTOMBUSTER_AGENT_ID=     ← Get from Phantombuster dashboard → your agent → copy ID from URL
SLACK_WEBHOOK_URL=          ← Add when Slack is connected
INSTANTLY_API_KEY=          ← Add when Instantly is connected
INSTANTLY_CAMPAIGN_ID=      ← Create campaign in Instantly, copy ID
BACKEND_SERVICE_TOKEN=      ← JWT token for n8n to call our backend API (get from login endpoint)
```

To get BACKEND_SERVICE_TOKEN:
```bash
curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@northstarz.ai","password":"admin123"}' | grep -o '"token":"[^"]*"'
```
Copy the token value and set as BACKEND_SERVICE_TOKEN.

---

## Step 3 — Import Workflows

1. Open n8n → click **"Workflows"** in sidebar
2. Click **"Import from file"** for each:

| File | Import as |
|------|-----------|
| `workflow1_lead_sourcing.json` | Workflow 1 — Lead Sourcing |
| `workflow3_outreach_sequence.json` | Workflow 3 — Outreach Sequence |
| `workflow4_reply_handler.json` | Workflow 4 — Reply Handler |
| `workflow5_demo_booking.json` | Workflow 5 — Demo Booking |

3. After importing each, click **"Save"** then **"Activate"**

---

## Step 4 — Get Phantombuster Agent ID

1. Go to https://app.phantombuster.com
2. Create agent: **"LinkedIn Sales Navigator Search Export"**
3. Configure it:
   - **Session cookie**: your LinkedIn `li_at` cookie (Chrome DevTools → Application → Cookies → linkedin.com)
   - **Search URL**: paste your LinkedIn Sales Navigator search URL filtered for:
     - Titles: CHRO, Head of Talent, VP HR, Talent Acquisition Director
     - Company size: 201-500, 501-1000, 1001-5000
     - Geography: India
4. Copy the agent ID from the URL: `phantombuster.com/agent/XXXXXXXX` ← that number
5. Set `PHANTOMBUSTER_AGENT_ID=XXXXXXXX` in n8n

---

## Step 5 — Configure Webhook URLs for Workflow 4 & 5

**Workflow 4 (Reply Handler):**
- In Instantly: Settings → Integrations → Webhooks
- Event: **"Reply received"**
- URL: `http://localhost:5678/webhook/instantly-reply`
- ⚠️ When you go live on a server, change `localhost` to your server IP

**Workflow 5 (Demo Booking):**
- In Calendly: Integrations → Webhooks → New webhook
- Event: `invitee.created`
- URL: `http://localhost:5678/webhook/calendly-booking`

---

## Step 6 — Test Each Workflow

### Test Workflow 1 (Lead Sourcing)
Click the workflow → click **"Execute workflow"** manually (bypasses cron)
Check backend logs for: `[Clay] Lead X sent to Clay for enrichment`

### Test Workflow 4 (Reply Handler)
```bash
curl -X POST http://localhost:5678/webhook/instantly-reply \
  -H "Content-Type: application/json" \
  -d '{"from_email":"anita.desai@hdfcbank.com","body":"Hi, yes this is interesting — what is your pricing for 100 interviews a month?"}'
```
Expected: Reply classified as INTERESTED in dashboard + Slack alert

### Test Workflow 5 (Demo Booking)
```bash
curl -X POST http://localhost:5678/webhook/calendly-booking \
  -H "Content-Type: application/json" \
  -d '{"payload":{"invitee":{"name":"Anita Desai","email":"anita.desai@hdfcbank.com"},"scheduled_event":{"start_time":"2025-04-05T10:00:00Z","location":{"join_url":"https://zoom.us/j/test"}}}}'
```
Expected: Booking created in dashboard + Slack prep brief

---

## Workflow Status Summary

| # | Workflow | Trigger | Status |
|---|----------|---------|--------|
| 1 | Lead Sourcing | Cron 8AM IST Mon-Fri | Needs: PHANTOMBUSTER_AGENT_ID |
| 3 | Outreach Sequence | Campaign launch webhook | Needs: INSTANTLY_API_KEY + CAMPAIGN_ID |
| 4 | Reply Handler | Instantly webhook | Needs: Instantly webhook configured |
| 5 | Demo Booking | Calendly webhook | Needs: Calendly webhook configured |

Workflow 2 (Enrichment) is handled directly by the backend → Clay, no n8n needed.
