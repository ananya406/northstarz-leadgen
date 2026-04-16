# Clay Table Design — Northstarz.ai Lead Generation
## Cost-Optimized Enrichment + Scoring + Email Generation

---

## HOW THE FLOW WORKS

```
n8n (Phantombuster output)
  → POST to our backend /webhooks/phantombuster
    → Signal Hire email lookup (backend)
    → Save lead to Postgres
    → POST lead to Clay webhook (this table)
      → Clay: pre-filter check
        → IF passes: enrich → score → generate email
        → POST enriched lead back to /webhooks/clay
          → Backend updates lead with score + email draft
```

---

## CLAY TABLE SCHEMA

### SECTION A — Raw Input (arrives from our webhook)
These columns are populated automatically when our backend POSTs to Clay.

| Column Name        | Type    | Source              | Notes |
|--------------------|---------|---------------------|-------|
| `lead_id`          | Text    | Our backend         | **DEDUP KEY** — our Postgres ID |
| `linkedin_url`     | Text    | Phantombuster       | **DEDUP KEY** — never re-enrich same URL |
| `email`            | Text    | Signal Hire         | May already be filled |
| `full_name`        | Text    | Phantombuster       | |
| `first_name`       | Text    | Phantombuster       | Parsed by us before sending |
| `last_name`        | Text    | Phantombuster       | |
| `title`            | Text    | Phantombuster       | |
| `company`          | Text    | Phantombuster       | |
| `location`         | Text    | Phantombuster       | |
| `industry`         | Text    | Phantombuster       | |
| `company_size`     | Number  | Phantombuster       | |
| `sourced_from`     | Text    | Our backend         | "phantombuster" |
| `date_added`       | Date    | Our backend         | YYYY-MM-DD |

---

### SECTION B — Pre-Filter Flags (Formula columns — NO credits used)
Run these BEFORE any enrichment. Zero cost.

| Column Name           | Type    | Formula Logic |
|-----------------------|---------|---------------|
| `passes_title_filter` | Boolean | `title` contains any of: CHRO, Head of Talent, VP HR, Talent Acquisition Director, TA Director, Head of HR |
| `passes_size_filter`  | Boolean | `company_size` >= 200 AND <= 5000 |
| `passes_geo_filter`   | Boolean | `location` contains: India, Mumbai, Delhi, Bangalore, Bengaluru, Chennai, Hyderabad, Pune, Noida, Gurgaon |
| `passes_pre_filter`   | Boolean | `passes_title_filter` AND `passes_size_filter` AND `passes_geo_filter` |

**⚠️ COST RULE: If `passes_pre_filter = false` → STOP. No enrichment runs.**

---

### SECTION C — Enriched Data (runs ONLY if passes_pre_filter = true)
Ordered cheapest-first.

| Column Name       | Type   | Provider                      | Cost Tier | Condition to run |
|-------------------|--------|-------------------------------|-----------|-----------------|
| `open_roles`      | Number | Clay built-in (LinkedIn Jobs) | Low       | passes_pre_filter = true AND open_roles is empty |
| `tech_stack`      | Text   | BuiltWith (via Clay)          | Medium    | passes_pre_filter = true AND has_open_roles = true |
| `company_news`    | Text   | Clay web search               | Low       | passes_pre_filter = true |
| `verified_email`  | Text   | Hunter.io or Clay's email find| Medium    | email is empty AND passes_pre_filter = true |

**Priority for email:**
1. Email already sent by Signal Hire (our backend) → skip Clay email enrichment (save credits)
2. If empty → use Clay's built-in email finder (cheapest)
3. Never run email enrichment if email already exists

---

### SECTION D — Control Flags (Formula columns — NO credits)

| Column Name          | Formula |
|----------------------|---------|
| `has_email`          | `email` is not empty OR `verified_email` is not empty |
| `has_open_roles`     | `open_roles` > 0 |
| `best_email`         | IF `email` not empty → `email`, ELSE `verified_email` |
| `ready_for_scoring`  | `passes_pre_filter` = true AND `has_email` = true |
| `high_intent_lead`   | `open_roles` >= 15 AND `passes_pre_filter` = true |
| `ready_for_email_gen`| `score` >= 50 AND `best_email` not empty |

---

### SECTION E — AI Columns (Claygent — runs ONLY on ready leads)

#### E1 — Score (0–100)
**Condition:** `ready_for_scoring = true` AND `open_roles > 0`

**Prompt (keep short to save credits):**
```
Score this HR lead for AI interview software sales. Return ONLY a number 0-100.

Name: {{full_name}}
Title: {{title}}
Company: {{company}}
Size: {{company_size}}
Industry: {{industry}}
Open roles: {{open_roles}}
Tech stack: {{tech_stack}}

Scoring (20 pts each):
1. Headcount: 200-500=12, 500-2000=16, 2000-5000=20
2. ATS: Taleo/iCIMS/legacy=20, BambooHR/Darwinbox=16, Workday/SAP=10, internal/none=5
3. Open roles: >40=20, 20-40=15, 10-20=10, <10=5
4. Industry: Staffing=20, IT=17, BFSI=15, other=8
5. Growth: active hiring surge=20, stable=12, freeze=0

Return a single integer only.
```

#### E2 — Tier (HOT/WARM/COLD)
**Condition:** `score` is not empty

**Prompt:**
```
Given score {{score}}: return exactly one word.
80-100 = HOT
50-79 = WARM
0-49 = COLD
```

#### E3 — Top Pain
**Condition:** `score >= 50`

**Prompt:**
```
In one sentence (max 15 words), what is {{company}}'s biggest hiring pain right now?
Use: {{open_roles}} open roles, ATS: {{tech_stack}}, news: {{company_news}}
No fluff. Be specific.
```

#### E4 — Suggested Hook
**Condition:** `score >= 50`

**Prompt:**
```
Write ONE personalization sentence (max 20 words) for a cold email to {{first_name}} at {{company}}.
Data: {{open_roles}} open roles, ATS: {{tech_stack}}, news: {{company_news}}, pain: {{top_pain}}
Reference one specific fact. No generic phrases.
```

#### E5 — Email Subject
**Condition:** `ready_for_email_gen = true`

**Prompt:**
```
Write a cold email subject line for {{first_name}} at {{company}} ({{open_roles}} open roles).
Max 8 words. No clickbait. Reference one specific signal.
Return ONLY the subject line text.
```

#### E6 — Email Body
**Condition:** `ready_for_email_gen = true`

**Prompt:**
```
Write a cold email. Under 100 words. No subject line needed.

Recipient: {{first_name}}, {{title}} at {{company}} ({{company_size}} employees, {{industry}})
Signal: {{open_roles}} open roles, ATS: {{tech_stack}}
Hook: {{suggested_hook}}

Structure (4 lines only):
1. Personalization: reference {{suggested_hook}} or {{company_news}}
2. Pain: what manual interviewing costs them at this scale
3. Proof: "We helped Mahindra Logistics save 250+ recruiter hours/month using AI interviews"
4. CTA: "Worth 15 minutes this week?"

Sign off: "Avinash | Northstarz.ai"

Rules:
- No "I hope this email finds you well"
- No buzzwords (revolutionary, game-changing, etc.)
- First name only in greeting
- Specific numbers where possible
- Under 100 words total
```

---

### SECTION F — Output / Status Fields

| Column Name         | Type    | Set by |
|---------------------|---------|--------|
| `webhook_sent`      | Boolean | Clay automation |
| `webhook_sent_at`   | Date    | Clay automation |
| `disqualified`      | Boolean | Formula: score < 50 OR passes_pre_filter = false |

---

## CLAY AUTOMATIONS

### Automation 1 — Send enriched lead to n8n/backend (TRIGGER: score >= 70)
```
WHEN: score is updated AND score >= 70 AND webhook_sent = false
ACTION: HTTP POST to https://your-backend.com/webhooks/clay
BODY: {
  lead_id, email, score, tier, score_rationale,
  top_pain, suggested_hook, open_roles, tech_stack,
  company_news, email_subject, email_body
}
THEN: Set webhook_sent = true, webhook_sent_at = NOW()
```

### Automation 2 — Mark disqualified (no webhook)
```
WHEN: score is updated AND score < 50
ACTION: Set disqualified = true
(No webhook — saves API calls)
```

### Automation 3 — Skip if no email
```
WHEN: ready_for_email_gen = false
ACTION: Do NOT run E5 or E6 AI columns
```

---

## DEDUPLICATION SETUP

In Clay table settings:
- **Unique identifier 1:** `linkedin_url` (exact match)
- **Unique identifier 2:** `email` (exact match)

When a duplicate row arrives → Clay updates the existing row instead of creating a new one.

---

## COST OPTIMIZATION SUMMARY

| Step | Action | Cost |
|------|--------|------|
| Pre-filter | Formula check (no API) | Free |
| Open roles | Clay LinkedIn Jobs | ~1 credit/lead |
| Tech stack | BuiltWith | ~1 credit/lead |
| Company news | Clay web search | ~1 credit/lead |
| Email find | Only if Signal Hire failed | ~2 credits/lead |
| AI Scoring | Only if passes_pre_filter | ~1 credit/lead |
| AI Tier | Only if score exists | ~0.1 credit/lead |
| AI Pain + Hook | Only if score >= 50 | ~1 credit/lead |
| AI Email | Only if score >= 50 + has email | ~2 credits/lead |
| **Webhook** | Only if score >= 70 | Free |

**Estimated cost per qualified lead: ~8-9 credits**
**Leads that fail pre-filter: 0 credits spent**

If 100 leads come in daily and 40% pass filters → ~40 leads enriched → ~360 credits/day

---

## HOW TO SET THIS UP IN CLAY

1. Go to your Clay table: https://app.clay.com/workspaces/1093497
2. Create a new table called **"Northstarz ICP Leads"**
3. Add a **Webhook source** — use the URL already configured:
   `https://api.clay.com/v3/sources/webhook/pull-in-data-from-a-webhook-64f34f27-aef8-44c6-9f71-eafd3fac6ba1`
4. Add columns in order: Section A → B → C → D → E → F
5. For each AI column, set the **"Run when"** condition as specified above
6. Set up the two automations with the webhook back to our backend
7. Set deduplication on `linkedin_url`

---

## CLAY CALLBACK PAYLOAD (what Clay sends back to our /webhooks/clay)

Clay should be configured to POST this JSON when `webhook_sent` automation triggers:

```json
{
  "lead_id": 123,
  "email": "name@company.com",
  "score": 88,
  "tier": "HOT",
  "score_rationale": "High open roles + legacy ATS + active hiring surge",
  "score_breakdown": "{\"headcount\":16,\"ats\":20,\"open_roles\":20,\"growth\":17,\"industry\":15}",
  "top_pain": "47 open roles managed manually with iCIMS — bottleneck at interview stage",
  "suggested_hook": "47 open roles at TCS in 30 days — that's your team manually scheduling ~200 interviews",
  "open_roles": 47,
  "tech_stack": "[\"iCIMS\",\"SAP SuccessFactors\",\"LinkedIn Recruiter\"]",
  "company_news": "Expanded GCC operations Q1 2025 — added 3 delivery centers",
  "email_subject": "47 open roles at TCS — quick Q",
  "email_body": "Hi Priya,\n\nTCS just added 3 GCC centers — with 47 open roles, your team is handling ~200 interviews manually.\n\nAt Northstarz.ai, we helped Mahindra Logistics save 250+ recruiter hours/month using AI interviews.\n\nWorth 15 minutes this week?\n\nAvinash | Northstarz.ai"
}
```
