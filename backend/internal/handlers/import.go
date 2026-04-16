package handlers

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/models"
	"github.com/northstarz/leadgen/internal/services"
	"gorm.io/gorm"
)

type ImportHandler struct {
	DB       *gorm.DB
	AIScorer *services.AIScorerService
}

func NewImportHandler(db *gorm.DB, ai *services.AIScorerService) *ImportHandler {
	return &ImportHandler{DB: db, AIScorer: ai}
}

// ImportCSV accepts a multipart CSV file from the frontend, parses Clay enrichment columns,
// matches each row to an existing lead by lead_id (primary) or name+company (fallback),
// updates enrichment fields, and re-scores with the richer data.
func (h *ImportHandler) ImportCSV(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded — field name must be 'file'"})
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot read CSV headers: " + err.Error()})
		return
	}

	// Build column index map (case-insensitive, trim spaces)
	col := map[string]int{}
	for i, h := range headers {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	log.Printf("[ImportCSV] Columns found: %v", headers)

	// Helper: get cell value by trying multiple header name variants
	get := func(row []string, variants ...string) string {
		for _, v := range variants {
			if idx, ok := col[strings.ToLower(v)]; ok && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
		}
		return ""
	}
	getNum := func(row []string, variants ...string) float64 {
		s := get(row, variants...)
		if s == "" {
			return 0
		}
		// Strip common non-numeric chars ($, %, commas)
		s = strings.NewReplacer("$", "", "%", "", ",", "").Replace(s)
		f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
		return f
	}

	type result struct {
		Row     int    `json:"row"`
		LeadID  uint   `json:"lead_id"`
		Name    string `json:"name"`
		Company string `json:"company"`
		Action  string `json:"action"` // updated | skipped | not_found
	}

	var results []result
	updated, skipped, notFound := 0, 0, 0
	rowNum := 1

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("[ImportCSV] Row %d read error: %v", rowNum, err)
			rowNum++
			continue
		}
		rowNum++

		// Match priority: lead_id → linkedin_url → domain (CSV) → email domain → work email → name+company → company (unique)
		leadIDStr := get(row, "lead_id", "lead id", "leadid", "id")
		linkedinURL := get(row, "linkedin_url", "linkedin url", "linkedin profile url", "linkedinurl", "profile url", "social profile url", "linkedin")
		domain := get(row, "domain", "company domain", "website", "company website", "use ai (2) domain")
		workEmail := get(row, "work email", "work_email", "email", "email address")
		name := get(row, "full_name", "name", "full name", "fullname", "contact name", "person name")
		company := get(row, "company", "company name", "companyname", "company_name", "organization")

		// Extract domain from email address (e.g. "user@acme.com" → "acme.com")
		emailDomain := ""
		if workEmail != "" {
			if parts := strings.Split(workEmail, "@"); len(parts) == 2 {
				emailDomain = strings.ToLower(strings.TrimSpace(parts[1]))
			}
		}

		var lead models.Lead
		matched := false

		if !matched && leadIDStr != "" {
			if id, err := strconv.ParseUint(leadIDStr, 10, 64); err == nil && id > 0 {
				if h.DB.First(&lead, id).Error == nil {
					matched = true
				}
			}
		}
		if !matched && linkedinURL != "" {
			if h.DB.Where("linkedin_url = ?", linkedinURL).First(&lead).Error == nil {
				matched = true
			}
		}
		// Match by domain column (when present in CSV)
		if !matched && domain != "" {
			var count int64
			h.DB.Model(&models.Lead{}).Where("LOWER(domain) = LOWER(?)", domain).Count(&count)
			if count == 1 {
				h.DB.Where("LOWER(domain) = LOWER(?)", domain).First(&lead)
				matched = true
			}
		}
		// Match by email domain against DB domain field
		if !matched && emailDomain != "" {
			var count int64
			h.DB.Model(&models.Lead{}).Where("LOWER(domain) = ?", emailDomain).Count(&count)
			if count == 1 {
				h.DB.Where("LOWER(domain) = ?", emailDomain).First(&lead)
				matched = true
			}
		}
		// FUZZY: extract company keyword from email domain and search DB company name
		// e.g. "unipartsgroup.com" → ILIKE '%unipartsgroup%' against company field
		if !matched && emailDomain != "" {
			// Strip TLD to get the company keyword: "unipartsgroup.com" → "unipartsgroup"
			keyword := emailDomain
			if idx := strings.LastIndex(keyword, "."); idx > 0 {
				keyword = keyword[:idx]
			}
			// Also strip second-level TLD for domains like "kvatco.co.in" → "kvatco"
			if idx := strings.LastIndex(keyword, "."); idx > 0 {
				keyword = keyword[:idx]
			}
			if len(keyword) >= 4 { // avoid matching on too-short keywords
				var count int64
				h.DB.Model(&models.Lead{}).Where("LOWER(company) LIKE ?", "%"+strings.ToLower(keyword)+"%").Count(&count)
				if count == 1 {
					h.DB.Where("LOWER(company) LIKE ?", "%"+strings.ToLower(keyword)+"%").First(&lead)
					matched = true
				}
			}
		}
		// REVERSE FUZZY: check if DB company's first significant word appears inside the email domain.
		// e.g. DB company "Uniparts India Ltd." → first word "uniparts" → in "unipartsgroup.com"? YES
		// When both name and domain are available, combine them for precision.
		if !matched && emailDomain != "" && name != "" {
			var count int64
			h.DB.Model(&models.Lead{}).Where(
				"LENGTH(SPLIT_PART(LOWER(TRIM(company)), ' ', 1)) >= 4 AND LOWER(?) LIKE '%' || SPLIT_PART(LOWER(TRIM(company)), ' ', 1) || '%' AND LOWER(name) = LOWER(?)",
				emailDomain, name,
			).Count(&count)
			if count == 1 {
				h.DB.Where(
					"LENGTH(SPLIT_PART(LOWER(TRIM(company)), ' ', 1)) >= 4 AND LOWER(?) LIKE '%' || SPLIT_PART(LOWER(TRIM(company)), ' ', 1) || '%' AND LOWER(name) = LOWER(?)",
					emailDomain, name,
				).First(&lead)
				matched = true
			}
		}
		// REVERSE FUZZY (no name): unique match on company first-word in email domain
		if !matched && emailDomain != "" {
			var count int64
			h.DB.Model(&models.Lead{}).Where(
				"LENGTH(SPLIT_PART(LOWER(TRIM(company)), ' ', 1)) >= 4 AND LOWER(?) LIKE '%' || SPLIT_PART(LOWER(TRIM(company)), ' ', 1) || '%'",
				emailDomain,
			).Count(&count)
			if count == 1 {
				h.DB.Where(
					"LENGTH(SPLIT_PART(LOWER(TRIM(company)), ' ', 1)) >= 4 AND LOWER(?) LIKE '%' || SPLIT_PART(LOWER(TRIM(company)), ' ', 1) || '%'",
					emailDomain,
				).First(&lead)
				matched = true
			}
		}
		// Match by exact work email if it's already in DB
		if !matched && workEmail != "" {
			if h.DB.Where("LOWER(email) = LOWER(?)", workEmail).First(&lead).Error == nil {
				matched = true
			}
		}
		if !matched && name != "" && company != "" {
			if h.DB.Where("LOWER(name) = LOWER(?) AND LOWER(company) = LOWER(?)", name, company).First(&lead).Error == nil {
				matched = true
			}
		}
		// Last resort: unique company name
		if !matched && company != "" {
			var count int64
			h.DB.Model(&models.Lead{}).Where("LOWER(company) = LOWER(?)", company).Count(&count)
			if count == 1 {
				h.DB.Where("LOWER(company) = LOWER(?)", company).First(&lead)
				matched = true
			}
		}

		if !matched {
			log.Printf("[ImportCSV] Row %d: no match — email=%s emailDomain=%s domain=%s", rowNum, workEmail, emailDomain, domain)
			results = append(results, result{Row: rowNum, Name: workEmail, Company: company, Action: "not_found"})
			notFound++
			continue
		}

		// Collect all real enrichment data first — only mark clay_enriched if something useful came in
		updates := map[string]interface{}{}

		if v := get(row, "work email", "work_email", "email"); v != "" {
			updates["email"] = v
		}
		if v := get(row, "domain", "use ai (2) domain"); v != "" {
			updates["domain"] = v
		}
		if v := get(row, "description", "company description", "company_description"); v != "" {
			updates["company_description"] = v
		}
		if v := get(row, "founded"); v != "" {
			updates["founded"] = v
		}
		if v := get(row, "ownership structure", "ownership_structure"); v != "" {
			updates["ownership_structure"] = v
		}
		if v := get(row, "price relative to market", "price_relative_to_market", "price vs market"); v != "" {
			updates["price_relative_to_market"] = v
		}
		if v := get(row, "icp"); v != "" {
			updates["icp"] = v
		}
		if v := get(row, "customer domains", "customer_domains"); v != "" {
			updates["customer_domains"] = v
		}
		if v := get(row, "customers"); v != "" {
			updates["customers"] = v
		}
		if v := get(row, "latest funding", "funding", "latest_funding"); v != "" {
			updates["funding"] = v
		}
		if v := get(row, "tech stack", "tech_stack", "techstack"); v != "" {
			updates["tech_stack"] = v
		}
		if v := get(row, "company news", "company_news", "latest news"); v != "" {
			updates["company_news"] = v
		}
		if n := getNum(row, "target company score", "target_company_score"); n > 0 {
			updates["target_company_score"] = n
		}
		if n := getNum(row, "job openings", "job_openings", "open roles", "open_roles"); n > 0 {
			updates["job_openings"] = int(n)
			updates["open_roles"] = int(n)
		}
		if n := getNum(row, "company size", "company_size", "headcount"); n > 0 {
			updates["company_size"] = int(n)
		}

		// Only mark clay_enriched=true if at least one real enrichment field came in
		// (not just the work email — that's useful but not "enrichment")
		hasEnrichment := false
		for k := range updates {
			if k == "job_openings" || k == "funding" || k == "domain" || k == "company_description" || k == "company_size" {
				hasEnrichment = true
				break
			}
		}
		if hasEnrichment {
			updates["clay_enriched"] = true
		}

		// Always save if we have at least the email
		if len(updates) == 0 {
			skipped++
			results = append(results, result{Row: rowNum, LeadID: lead.ID, Name: lead.Name, Company: lead.Company, Action: "skipped"})
			continue
		}

		h.DB.Model(&models.Lead{}).Where("id = ?", lead.ID).Updates(updates)

		// Re-score only if meaningful enrichment arrived
		if hasEnrichment {
			go func(id uint) {
				var l models.Lead
				if h.DB.First(&l, id).Error == nil {
					scoreAndDraft(h.DB, h.AIScorer, l)
				}
			}(lead.ID)
		}

		log.Printf("[ImportCSV] Row %d: updated lead %d (%s @ %s)", rowNum, lead.ID, lead.Name, lead.Company)
		results = append(results, result{Row: rowNum, LeadID: lead.ID, Name: lead.Name, Company: lead.Company, Action: "updated"})
		updated++
	}

	summary := fmt.Sprintf("Imported %d rows: %d updated, %d not found, %d skipped", rowNum-2, updated, notFound, skipped)
	log.Printf("[ImportCSV] %s", summary)
	c.JSON(http.StatusOK, gin.H{
		"summary":   summary,
		"updated":   updated,
		"not_found": notFound,
		"skipped":   skipped,
		"rows":      results,
	})
}
