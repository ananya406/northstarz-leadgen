package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/config"
	"github.com/northstarz/leadgen/internal/models"
	"github.com/northstarz/leadgen/internal/services"
	"gorm.io/gorm"
)

// pbLead is the normalised lead shape used by both webhook handlers
type pbLead struct {
	Name        string
	Title       string
	Company     string
	LinkedInURL string
	Location    string
	Industry    string
	CompanySize int
}

// saveLeads deduplicates, saves, sends to Clay for email/phone/funding + AI enrichment + scoring.
func saveLeads(db *gorm.DB, clay *services.ClayService, ai *services.AIScorerService, enricher *services.AIEnricherService, leads []pbLead) (newCount, dupCount int) {
	log.Printf("[saveLeads] Processing %d leads", len(leads))
	for _, l := range leads {
		var existing models.Lead
		isDup := false
		if l.LinkedInURL != "" {
			if db.Where("linked_in_url = ?", l.LinkedInURL).First(&existing).Error == nil {
				isDup = true
			}
		}
		if !isDup {
			if db.Where("LOWER(name) = LOWER(?) AND LOWER(company) = LOWER(?)", l.Name, l.Company).First(&existing).Error == nil {
				isDup = true
			}
		}
		if isDup {
			log.Printf("[saveLeads] DUP: %s at %s", l.Name, l.Company)
			dupCount++
			continue
		}
		log.Printf("[saveLeads] NEW: %s at %s", l.Name, l.Company)
		lead := models.Lead{
			Name:        l.Name,
			Title:       l.Title,
			Company:     l.Company,
			LinkedInURL: l.LinkedInURL,
			Location:    l.Location,
			Industry:    l.Industry,
			CompanySize: l.CompanySize,
			Status:      "new",
			SourcedFrom: "phantombuster",
			SourcedDate: time.Now().Format("2006-01-02"),
		}
		db.Create(&lead)
		newCount++

		// AI enrichment: fill domain, ICP, description, score fields immediately
		go func(l models.Lead) {
			if enricher != nil {
				if err := enricher.EnrichAndSave(db, &l); err != nil {
					log.Printf("[AIEnricher] Lead %d (%s): %v", l.ID, l.Name, err)
				}
			}
			// Score after enrichment so scorer has richer context
			scoreAndDraft(db, ai, l)
		}(lead)

		// Send to Clay for work email, phone, funding, job openings (best-effort)
		go func(l models.Lead) {
			if err := clay.SendToClay(&l); err != nil {
				log.Printf("[Clay] Failed to send lead %d (%s): %v", l.ID, l.Name, err)
			}
		}(lead)
	}
	return
}

// scoreAndDraft runs AI scoring + email generation for a lead and saves results
func scoreAndDraft(db *gorm.DB, ai *services.AIScorerService, lead models.Lead) {
	// Reload lead to get latest Clay enrichment data
	db.First(&lead, lead.ID)
	scored, err := ai.ScoreAndDraft(&lead)
	if err != nil {
		log.Printf("[AIScorer] %s: %v", lead.Name, err)
		return
	}
	db.Model(&models.Lead{}).Where("id = ?", lead.ID).Updates(map[string]interface{}{
		"score":           scored.Score,
		"tier":            scored.Tier,
		"score_rationale": scored.ScoreRationale,
		"score_breakdown": scored.ScoreBreakdown,
		"top_pain":        scored.TopPain,
		"suggested_hook":  scored.SuggestedHook,
	})
	if scored.EmailSubject != "" && scored.EmailBody != "" {
		// Replace existing draft if any
		db.Where("lead_id = ? AND status = 'draft' AND sequence_num = 1", lead.ID).Delete(&models.OutreachEmail{})
		db.Create(&models.OutreachEmail{
			LeadID:      lead.ID,
			Subject:     scored.EmailSubject,
			Body:        scored.EmailBody,
			Status:      "draft",
			SequenceNum: 1,
		})
	}
	log.Printf("[AIScorer] %s → score=%d tier=%s", lead.Name, scored.Score, scored.Tier)
}

// normalisePBRaw converts Phantombuster's raw profile maps into pbLeads
func normalisePBRaw(profiles []map[string]interface{}) []pbLead {
	str := func(p map[string]interface{}, keys ...string) string {
		for _, k := range keys {
			if v, ok := p[k]; ok {
				if s, ok := v.(string); ok && s != "" {
					return s
				}
			}
		}
		return ""
	}

	var leads []pbLead
	for _, p := range profiles {
		name := strings.TrimSpace(str(p, "firstName") + " " + str(p, "lastName"))
		if name == " " || name == "" {
			name = str(p, "fullName", "name")
		}
		// Prefer clean /in/username URL for Signal Hire compatibility
		linkedIn := str(p, "defaultProfileUrl") // e.g. https://linkedin.com/in/username
		if linkedIn == "" {
			// linkedInProfileUrl is /in/vmid — still usable
			linkedIn = str(p, "linkedInProfileUrl", "linkedInUrl")
		}
		// Ensure https
		if linkedIn != "" && !strings.HasPrefix(linkedIn, "https://") {
			linkedIn = "https://www.linkedin.com/in/" + strings.TrimPrefix(linkedIn, "https://linkedin.com/in/")
		}
		company := str(p, "companyName", "currentCompany", "company")
		if name == "" || linkedIn == "" || company == "" {
			continue
		}

		size := 0
		if v, ok := p["companyHeadcount"]; ok {
			if n, ok := v.(float64); ok {
				size = int(n)
			}
		}
		if size == 0 {
			if v, ok := p["companyStaffCountRange"]; ok {
				if s, ok := v.(string); ok {
					parts := strings.SplitN(strings.ReplaceAll(s, ",", ""), "-", 2)
					if len(parts) == 2 {
						var lo, hi int
						fmt.Sscanf(strings.TrimSpace(parts[0]), "%d", &lo)
						fmt.Sscanf(strings.TrimSpace(parts[1]), "%d", &hi)
						if lo+hi > 0 {
							size = (lo + hi) / 2
						}
					}
				}
			}
		}

		leads = append(leads, pbLead{
			Name:        name,
			Title:       str(p, "title", "occupation", "headline"),
			Company:     company,
			LinkedInURL: linkedIn,
			Location:    str(p, "location", "geoRegion", "city"),
			Industry:    str(p, "industry", "companyIndustry"),
			CompanySize: size,
		})
	}
	return leads
}

// PhantombusterDirectWebhook — Phantombuster posts here directly when a run finishes.
// Responds 200 immediately so PB doesn't retry; processes leads in background.
func PhantombusterDirectWebhook(db *gorm.DB, clay *services.ClayService, ai *services.AIScorerService, enricher *services.AIEnricherService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			AgentID      string `json:"agentId"`
			ContainerID  string `json:"containerId"`
			Status       string `json:"status"`
			ResultObject string `json:"resultObject"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if payload.Status != "finished" && payload.Status != "" {
			c.JSON(http.StatusOK, gin.H{"skipped": true, "status": payload.Status})
			return
		}

		var rawProfiles []map[string]interface{}
		ro := strings.TrimSpace(payload.ResultObject)
		if ro != "" && ro != "null" && ro != "[]" {
			if err := json.Unmarshal([]byte(ro), &rawProfiles); err != nil {
				log.Printf("[PB Direct] Failed to parse resultObject: %v", err)
			}
		}

		if len(rawProfiles) == 0 {
			log.Printf("[PB Direct] No profiles in container %s", payload.ContainerID)
			c.JSON(http.StatusOK, gin.H{"received": 0})
			return
		}

		leads := normalisePBRaw(rawProfiles)
		// Ack immediately — PB won't retry if it gets 200 fast
		c.JSON(http.StatusOK, gin.H{"received": len(rawProfiles), "message": "processing in background"})
		go func() {
			newCount, dupCount := saveLeads(db, clay, ai, enricher, leads)
			log.Printf("[PB Direct] %d raw → %d new, %d dup", len(rawProfiles), newCount, dupCount)
		}()
	}
}

// PhantombusterWebhook — called by n8n with pre-normalised lead data.
// Responds 200 immediately so n8n doesn't timeout; processes leads in background.
func PhantombusterWebhook(db *gorm.DB, clay *services.ClayService, ai *services.AIScorerService, enricher *services.AIEnricherService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			Leads []struct {
				Name        string `json:"name"`
				Title       string `json:"title"`
				Company     string `json:"company"`
				LinkedInURL string `json:"linkedin_url"`
				Location    string `json:"location"`
				Industry    string `json:"industry"`
				CompanySize int    `json:"company_size"`
			} `json:"leads"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var leads []pbLead
		for _, l := range payload.Leads {
			leads = append(leads, pbLead{
				Name:        l.Name,
				Title:       l.Title,
				Company:     l.Company,
				LinkedInURL: l.LinkedInURL,
				Location:    l.Location,
				Industry:    l.Industry,
				CompanySize: l.CompanySize,
			})
		}

		// Ack immediately — prevents n8n timeout
		c.JSON(http.StatusOK, gin.H{
			"received": len(payload.Leads),
			"message":  "processing in background",
		})
		go func() {
			newCount, dupCount := saveLeads(db, clay, ai, enricher, leads)
			log.Printf("[PB n8n] %d received → %d new, %d dup", len(leads), newCount, dupCount)
		}()
	}
}

// ClayWebhook — called by Clay after enrichment.
// Clay sends column names as-is (with spaces), so we decode into a raw map
// and handle both "Work Email" and "work_email" style keys.
func ClayWebhook(db *gorm.DB, ai *services.AIScorerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read raw body so we can log it on failure
		rawBody, _ := io.ReadAll(c.Request.Body)
		log.Printf("[Clay] Incoming payload: %s", string(rawBody))

		var raw map[string]interface{}
		if err := json.Unmarshal(rawBody, &raw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
			return
		}

		// Helper: get string from map trying multiple key variants
		str := func(keys ...string) string {
			for _, k := range keys {
				if v, ok := raw[k]; ok {
					if s, ok := v.(string); ok {
						return s
					}
				}
			}
			return ""
		}
		num := func(keys ...string) float64 {
			for _, k := range keys {
				if v, ok := raw[k]; ok {
					switch n := v.(type) {
					case float64:
						return n
					case int:
						return float64(n)
					}
				}
			}
			return 0
		}

		// Extract lead_id — Clay stores it as the field we sent in (lead_id)
		leadID := uint(num("lead_id", "Lead ID", "leadId", "id"))
		if leadID == 0 {
			log.Printf("[Clay] Missing lead_id in payload: %s", string(rawBody))
			c.JSON(http.StatusBadRequest, gin.H{"error": "lead_id required"})
			return
		}

		var check models.Lead
		if err := db.First(&check, leadID).Error; err != nil {
			log.Printf("[Clay] Lead %d not found", leadID)
			c.JSON(http.StatusNotFound, gin.H{"error": "lead not found"})
			return
		}

		updates := map[string]interface{}{"clay_enriched": true}

		if v := str("work_email", "Work Email", "email", "Email"); v != "" {
			updates["email"] = v
		}
		if v := str("domain", "Domain"); v != "" {
			updates["domain"] = v
		}
		if v := str("company_description", "Description", "Company Description"); v != "" {
			updates["company_description"] = v
		}
		if v := str("founded", "Founded"); v != "" {
			updates["founded"] = v
		}
		if v := str("ownership_structure", "Ownership Structure"); v != "" {
			updates["ownership_structure"] = v
		}
		if v := str("price_relative_to_market", "Price Relative To Market", "Price Relative to Market"); v != "" {
			updates["price_relative_to_market"] = v
		}
		if v := str("icp", "ICP"); v != "" {
			updates["icp"] = v
		}
		if v := str("customer_domains", "Customer Domains"); v != "" {
			updates["customer_domains"] = v
		}
		if v := str("customers", "Customers"); v != "" {
			updates["customers"] = v
		}
		if v := str("company_news", "Company News", "Latest News"); v != "" {
			updates["company_news"] = v
		}
		if v := str("funding", "Latest Funding", "Funding", "latest_funding"); v != "" {
			updates["funding"] = v
		}
		if v := str("tech_stack", "Tech Stack"); v != "" {
			updates["tech_stack"] = v
		}
		if n := num("target_company_score", "Target Company Score"); n > 0 {
			updates["target_company_score"] = n
		}
		if n := num("job_openings", "Job Openings"); n > 0 {
			updates["job_openings"] = int(n)
			updates["open_roles"] = int(n)
		} else if n := num("open_roles", "Open Roles"); n > 0 {
			updates["open_roles"] = int(n)
		}

		db.Model(&models.Lead{}).Where("id = ?", leadID).Updates(updates)

		var lead models.Lead
		if err := db.First(&lead, leadID).Error; err == nil {
			go scoreAndDraft(db, ai, lead)
		}

		log.Printf("[Clay] Lead %d enriched OK — domain=%s icp=%s jobOpenings=%v",
			leadID, updates["domain"], updates["icp"], updates["job_openings"])
		c.JSON(http.StatusOK, gin.H{"success": true})
	}
}

func InstantlyWebhook(db *gorm.DB, repliesHandler *RepliesHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Instantly sends different field names across event types — accept all variants
		var payload struct {
			EventType string `json:"event_type"`
			FromEmail string `json:"from_email"`
			FromName  string `json:"from_name"`
			BodyText  string `json:"body_text"`
			Body      string `json:"body"`       // fallback
			BodyHTML  string `json:"body_html"`
			Subject   string `json:"subject"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Only process reply events
		if payload.EventType != "" && payload.EventType != "reply_received" {
			c.JSON(http.StatusOK, gin.H{"skipped": true, "event": payload.EventType})
			return
		}

		// Use body_text preferentially, fall back to body
		body := payload.BodyText
		if body == "" {
			body = payload.Body
		}
		if body == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Empty reply body"})
			return
		}

		var lead models.Lead
		if err := db.Where("email = ?", payload.FromEmail).First(&lead).Error; err != nil {
			log.Printf("[InstantlyWebhook] Lead not found for email: %s", payload.FromEmail)
			c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found: " + payload.FromEmail})
			return
		}

		reply, err := repliesHandler.CreateFromWebhook(lead.ID, nil, body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process reply"})
			return
		}

		log.Printf("[InstantlyWebhook] Reply from %s (%s) → %s (%.0f%%)",
			lead.Name, payload.FromEmail, reply.Classification, reply.Confidence*100)

		c.JSON(http.StatusOK, gin.H{
			"reply_id":       reply.ID,
			"classification": reply.Classification,
			"confidence":     reply.Confidence,
		})
	}
}

func CalendlyWebhook(db *gorm.DB, slack *services.SlackService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Calendly v2 webhook envelope
		var payload struct {
			Event   string `json:"event"` // "invitee.created" | "invitee.canceled"
			Payload struct {
				Event struct {
					StartTime string `json:"start_time"`
					EndTime   string `json:"end_time"`
					Location  struct {
						JoinURL string `json:"join_url"`
					} `json:"location"`
				} `json:"event"`
				Invitee struct {
					Name  string `json:"name"`
					Email string `json:"email"`
				} `json:"invitee"`
			} `json:"payload"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Only handle new bookings
		if payload.Event != "invitee.created" {
			log.Printf("[Calendly] Skipping event: %s", payload.Event)
			c.JSON(http.StatusOK, gin.H{"skipped": true, "event": payload.Event})
			return
		}

		inviteeEmail := payload.Payload.Invitee.Email
		inviteeName := payload.Payload.Invitee.Name
		startTime := payload.Payload.Event.StartTime
		joinURL := payload.Payload.Event.Location.JoinURL

		var lead models.Lead
		if err := db.Where("email = ?", inviteeEmail).First(&lead).Error; err != nil {
			// Lead not found — create a minimal record so the booking isn't lost
			log.Printf("[Calendly] Lead not found for %s (%s) — creating placeholder", inviteeName, inviteeEmail)
			lead = models.Lead{Name: inviteeName, Email: inviteeEmail, Status: "demo_booked", SourcedFrom: "calendly"}
			db.Create(&lead)
		} else {
			db.Model(&lead).Update("status", "demo_booked")
		}

		booking := models.Booking{
			LeadID:      lead.ID,
			CalendlyURL: joinURL,
			Status:      "scheduled",
		}
		if startTime != "" {
			if t, err := time.Parse(time.RFC3339, startTime); err == nil {
				booking.MeetingTime = t
			}
		}
		db.Create(&booking)

		slackMsg := fmt.Sprintf(":calendar: *DEMO BOOKED* — %s at %s | Score: %d | Time: %s",
			lead.Name, lead.Company, lead.Score, startTime)
		if joinURL != "" {
			slackMsg += "\nJoin: " + joinURL
		}
		slack.SendAlert(slackMsg)

		log.Printf("[Calendly] Booking created — %s (%s) at %s", lead.Name, inviteeEmail, startTime)
		c.JSON(http.StatusOK, gin.H{"success": true, "booking_id": booking.ID, "lead_id": lead.ID})
	}
}

func HubSpotWebhook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"received": true})
	}
}

func IntegrationsStatus(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"phantombuster": gin.H{"connected": cfg.PhantombusterAPIKey != "", "key_prefix": maskKey(cfg.PhantombusterAPIKey)},
			"clay":          gin.H{"connected": cfg.ClayWebhookURL != "", "webhook": cfg.ClayWebhookURL != ""},
			"instantly":     gin.H{"connected": cfg.InstantlyAPIKey != ""},
			"hubspot":       gin.H{"connected": cfg.HubSpotAPIKey != ""},
			"calendly":      gin.H{"connected": cfg.CalendlyWebhookSecret != ""},
			"slack":         gin.H{"connected": cfg.SlackWebhookURL != ""},
		})
	}
}

func maskKey(key string) string {
	if len(key) < 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
