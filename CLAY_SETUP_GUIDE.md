# Clay Table Setup — Column by Column
## Northstarz ICP Leads Table

Open: https://app.clay.com/workspaces/1093497
Create a new table → name it **"Northstarz ICP Leads"**

---

## STEP 1 — Add the Webhook Source

1. Click **"+ Add source"** → choose **"Webhook"**
2. Your webhook URL is already set. Copy it exactly:
   ```
   https://api.clay.com/v3/sources/webhook/pull-in-data-from-a-webhook-64f34f27-aef8-44c6-9f71-eafd3fac6ba1
   ```
3. This is what our backend will POST to. Each time a new lead arrives, a row is created.
4. Click **"Send test data"** and paste this to verify it works:
```json
{
  "lead_id": 999,
  "linkedin_url": "https://linkedin.com/in/test-priya-sharma",
  "email": "",
  "full_name": "Priya Sharma",
  "first_name": "Priya",
  "last_name": "Sharma",
  "title": "CHRO",
  "company": "Test Corp",
  "location": "Mumbai, India",
  "industry": "Information Technology",
  "company_size": 5000,
  "sourced_from": "phantombuster",
  "date_added": "2025-04-02"
}
```

---

## STEP 2 — Set Deduplication

1. Click **table settings** (gear icon, top right)
2. Under **"Unique identifier"** → set to `linkedin_url`
3. Add second unique identifier: `email`
4. Behavior on duplicate: **"Update existing row"** (not skip)

---

## STEP 3 — Add Columns One by One

### ━━ SECTION A: Raw Input Columns (auto-filled by webhook) ━━

These arrive from our backend. Just make sure the names match exactly.

---

**Column 1: `lead_id`**
- Type: **Text**
- Source: Webhook field `lead_id`
- Purpose: Our Postgres ID — Clay sends this back in the callback so we know which lead to update
- Do nothing else with this column

---

**Column 2: `linkedin_url`**
- Type: **Text**
- Source: Webhook field `linkedin_url`
- This is your primary dedup key
- Do nothing else

---

**Column 3: `email`**
- Type: **Text**
- Source: Webhook field `email`
- May arrive empty (Signal Hire failed) — Clay will try to find it in Section C

---

**Column 4: `full_name`**
- Type: **Text**
- Source: Webhook field `full_name`

---

**Column 5: `first_name`**
- Type: **Text**
- Source: Webhook field `first_name`
- Used in email personalization — must be correct

---

**Column 6: `last_name`**
- Type: **Text**
- Source: Webhook field `last_name`

---

**Column 7: `title`**
- Type: **Text**
- Source: Webhook field `title`

---

**Column 8: `company`**
- Type: **Text**
- Source: Webhook field `company`

---

**Column 9: `location`**
- Type: **Text**
- Source: Webhook field `location`

---

**Column 10: `industry`**
- Type: **Text**
- Source: Webhook field `industry`

---

**Column 11: `company_size`**
- Type: **Number**
- Source: Webhook field `company_size`

---

**Column 12: `sourced_from`**
- Type: **Text**
- Source: Webhook field `sourced_from`

---

**Column 13: `date_added`**
- Type: **Text**
- Source: Webhook field `date_added`

---

### ━━ SECTION B: Pre-Filter Flags (Formula columns — ZERO cost) ━━

Click **"+ Column"** → **"Formula"** for each.

---

**Column 14: `passes_title_filter`**
- Type: **Formula → Boolean**
- Formula:
```
OR(
  CONTAINS(LOWER({title}), "chro"),
  CONTAINS(LOWER({title}), "head of talent"),
  CONTAINS(LOWER({title}), "vp hr"),
  CONTAINS(LOWER({title}), "vp - hr"),
  CONTAINS(LOWER({title}), "talent acquisition director"),
  CONTAINS(LOWER({title}), "ta director"),
  CONTAINS(LOWER({title}), "head of hr"),
  CONTAINS(LOWER({title}), "director hr"),
  CONTAINS(LOWER({title}), "director - hr"),
  CONTAINS(LOWER({title}), "chief human"),
  CONTAINS(LOWER({title}), "chief people")
)
```
- ⚡ Cost: FREE

---

**Column 15: `passes_size_filter`**
- Type: **Formula → Boolean**
- Formula:
```
AND({company_size} >= 200, {company_size} <= 5000)
```
- ⚡ Cost: FREE

---

**Column 16: `passes_geo_filter`**
- Type: **Formula → Boolean**
- Formula:
```
OR(
  CONTAINS(LOWER({location}), "india"),
  CONTAINS(LOWER({location}), "mumbai"),
  CONTAINS(LOWER({location}), "delhi"),
  CONTAINS(LOWER({location}), "bangalore"),
  CONTAINS(LOWER({location}), "bengaluru"),
  CONTAINS(LOWER({location}), "chennai"),
  CONTAINS(LOWER({location}), "hyderabad"),
  CONTAINS(LOWER({location}), "pune"),
  CONTAINS(LOWER({location}), "noida"),
  CONTAINS(LOWER({location}), "gurgaon"),
  CONTAINS(LOWER({location}), "gurugram"),
  CONTAINS(LOWER({location}), "kolkata"),
  CONTAINS(LOWER({location}), "ahmedabad")
)
```
- ⚡ Cost: FREE

---

**Column 17: `passes_pre_filter`**
- Type: **Formula → Boolean**
- Formula:
```
AND({passes_title_filter}, {passes_size_filter}, {passes_geo_filter})
```
- ⚡ Cost: FREE
- 🚨 **This is the gate. NOTHING runs if this is false.**

---

### ━━ SECTION C: Enrichment (runs ONLY if passes_pre_filter = true) ━━

---

**Column 18: `open_roles`**
- Type: **Enrichment → LinkedIn Job Postings** (Clay built-in)
- Run when: `passes_pre_filter` is `true` AND `open_roles` is empty
- Input: `company` field
- Output: count of active job postings
- 💰 Cost: ~1 credit/lead
- **Why first:** Cheapest signal, immediately tells us if there's urgency

---

**Column 19: `tech_stack`**
- Type: **Enrichment → BuiltWith** (in Clay integrations)
- Run when: `passes_pre_filter` is `true` AND `open_roles` > 5
- Input: company website (you may need a `company_website` column first — add it as a formula: `CONCAT("https://", LOWER(SUBSTITUTE({company}, " ", "")), ".com")` or use Clay's company enrichment)
- Output: list of HR tech tools detected
- 💰 Cost: ~1 credit/lead
- **Why:** Identifies legacy ATS (iCIMS, Taleo) = high score

---

**Column 20: `company_news`**
- Type: **Claygent (AI web search)**
- Run when: `passes_pre_filter` is `true`
- Prompt:
```
Search for recent news about {{company}} in the last 6 months.
Return ONE sentence max about: hiring plans, GCC expansion, funding, new offices, or layoffs.
If nothing relevant found, return "No recent signals".
```
- 💰 Cost: ~1 credit/lead

---

**Column 21: `verified_email`**
- Type: **Enrichment → Email finder** (use Clay's built-in "Find Work Email")
- Run when: `passes_pre_filter` is `true` AND `email` is empty
- Input: `full_name` + `company`
- Output: verified work email
- 💰 Cost: ~2 credits/lead
- **Only runs if Signal Hire already failed to find the email**

---

### ━━ SECTION D: Control Flags (Formula — ZERO cost) ━━

---

**Column 22: `has_email`**
- Type: **Formula → Boolean**
```
OR(NOT(ISBLANK({email})), NOT(ISBLANK({verified_email})))
```

---

**Column 23: `best_email`**
- Type: **Formula → Text**
```
IF(NOT(ISBLANK({email})), {email}, {verified_email})
```
- This is the actual email used for outreach

---

**Column 24: `has_open_roles`**
- Type: **Formula → Boolean**
```
AND(NOT(ISBLANK({open_roles})), {open_roles} > 0)
```

---

**Column 25: `ready_for_scoring`**
- Type: **Formula → Boolean**
```
AND({passes_pre_filter}, {has_email}, {has_open_roles})
```
- 🚨 AI columns ONLY run if this is true

---

**Column 26: `ready_for_email_gen`**
- Type: **Formula → Boolean**
```
AND({has_email}, NOT(ISBLANK({score})), {score} >= 50)
```

---

### ━━ SECTION E: AI Columns (Claygent — only on qualified leads) ━━

For each AI column: click **"+ Column"** → **"Claygent"** → set the "Run when" condition.

---

**Column 27: `score`**
- Type: **Claygent (AI)**
- **Run when:** `ready_for_scoring` is `true`
- Model: **Claude Haiku** (cheapest, sufficient for scoring)
- Prompt:
```
Score this HR lead 0-100 for AI interview software sales. Return ONLY an integer.

Title: {{title}}
Company: {{company}}, {{company_size}} employees
Industry: {{industry}}
Open roles: {{open_roles}}
Tech stack: {{tech_stack}}

Scoring criteria (20 pts each):
1. Company size: 200-500=12, 501-2000=16, 2001-5000=20
2. Current ATS: Taleo/iCIMS/legacy=20, BambooHR/Keka=16, Workday/SAP=10, none detected=14
3. Open roles: >40=20, 21-40=16, 11-20=12, 1-10=6, 0=0
4. Industry: Staffing=20, IT services=17, BFSI=15, other=8
5. Hiring signal: active surge/expansion news=20, stable=12, restructuring/freeze=2

Return a single integer only. No explanation.
```
- 💰 Cost: ~0.5 credits/lead (Haiku)

---

**Column 28: `tier`**
- Type: **Claygent (AI)**
- **Run when:** `score` is not empty
- Model: **Claude Haiku**
- Prompt:
```
Score is {{score}}. Return exactly one word: HOT if >=80, WARM if 50-79, COLD if <50.
```
- 💰 Cost: minimal (tiny prompt)

---

**Column 29: `top_pain`**
- Type: **Claygent (AI)**
- **Run when:** `score` >= 50
- Model: **Claude Haiku**
- Prompt:
```
In max 12 words, what is {{company}}'s biggest interview/hiring pain right now?
Facts: {{open_roles}} open roles, ATS: {{tech_stack}}, news: {{company_news}}
Be specific. No generic phrases. Return the pain only.
```
- 💰 Cost: ~0.5 credits/lead

---

**Column 30: `suggested_hook`**
- Type: **Claygent (AI)**
- **Run when:** `score` >= 50
- Model: **Claude Haiku**
- Prompt:
```
Write ONE cold email opening sentence (max 18 words) for {{first_name}} at {{company}}.
Use exactly one of these facts: {{open_roles}} open roles, or: {{company_news}}, or: {{tech_stack}}
Reference a specific number or event. No "I noticed", no "I hope", no generic openers.
Return only the sentence.
```
- 💰 Cost: ~0.5 credits/lead

---

**Column 31: `email_subject`**
- Type: **Claygent (AI)**
- **Run when:** `ready_for_email_gen` is `true`
- Model: **Claude Haiku**
- Prompt:
```
Cold email subject line for {{first_name}} at {{company}} ({{open_roles}} open roles).
Max 7 words. Specific. No clickbait. Reference one real signal.
Return subject line text only.
```
- 💰 Cost: ~0.3 credits/lead

---

**Column 32: `email_body`**
- Type: **Claygent (AI)**
- **Run when:** `ready_for_email_gen` is `true`
- Model: **Claude Haiku**
- Prompt:
```
Write a cold outreach email. Max 90 words. No subject line.

To: {{first_name}}, {{title}} at {{company}} ({{company_size}} employees, {{industry}})
Signal: {{open_roles}} open roles | ATS: {{tech_stack}}
Hook: {{suggested_hook}}
Pain: {{top_pain}}

Structure:
Line 1: Use the hook — reference a specific fact about {{company}}
Line 2: Name the pain — what manual interviews cost at {{open_roles}}-role scale
Line 3: Proof — "We helped Mahindra Logistics save 250+ recruiter hours/month with AI interviews"
Line 4: CTA — "Worth 15 minutes this week?"
Sign off: "Avinash | Northstarz.ai"

Rules: No buzzwords. Numbers where possible. First name only. Under 90 words.
```
- 💰 Cost: ~1 credit/lead

---

### ━━ SECTION F: Output Flags ━━

---

**Column 33: `webhook_sent`**
- Type: **Checkbox** (default: unchecked)
- Set by automation after webhook fires

---

**Column 34: `disqualified`**
- Type: **Formula → Boolean**
```
OR(
  AND(NOT(ISBLANK({score})), {score} < 50),
  {passes_pre_filter} = FALSE()
)
```

---

## STEP 4 — Set Up Automations

### Automation 1 — Send to backend when score >= 70

1. Click **"Automations"** tab (top of table)
2. **New automation:**
   - Trigger: **"When row is updated"**
   - Condition: `score >= 70` AND `webhook_sent = false` AND `best_email is not empty`
   - Action: **HTTP Request (POST)**
   - URL: `http://localhost:8080/webhooks/clay`
   - Body (JSON):
```json
{
  "lead_id": "{{lead_id}}",
  "email": "{{best_email}}",
  "score": "{{score}}",
  "tier": "{{tier}}",
  "score_rationale": "Score {{score}}: {{top_pain}}",
  "score_breakdown": "",
  "top_pain": "{{top_pain}}",
  "suggested_hook": "{{suggested_hook}}",
  "open_roles": "{{open_roles}}",
  "tech_stack": "{{tech_stack}}",
  "company_news": "{{company_news}}",
  "email_subject": "{{email_subject}}",
  "email_body": "{{email_body}}"
}
```
   - Then: Set `webhook_sent = true`

### Automation 2 — Mark disqualified, skip webhook
1. Trigger: **"When score is set"**
2. Condition: `score < 50`
3. Action: Set `disqualified = true`
4. No HTTP call — saves credits

---

## STEP 5 — Column Order in Table View

Recommended view order for daily use:
1. `full_name`
2. `title`
3. `company`
4. `score` ← highlight with color scale
5. `tier` ← color: HOT=red, WARM=yellow, COLD=grey
6. `open_roles`
7. `best_email`
8. `top_pain`
9. `webhook_sent`
10. Hide Section A raw columns (collapse them)

---

## COST SUMMARY

| Leads in | Pass filter (est. 40%) | Credits used |
|----------|----------------------|--------------|
| 100/day  | 40 leads             | ~320 credits |
| 500/day  | 200 leads            | ~1,600 credits |

Leads that fail `passes_pre_filter` = **0 credits spent**
