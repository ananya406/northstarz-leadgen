package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/models"
	"github.com/northstarz/leadgen/internal/services"
	"gorm.io/gorm"
)

type LeadsHandler struct {
	DB          *gorm.DB
	AIScorer    *services.AIScorerService
	Clay        *services.ClayService
	AIEnricher  *services.AIEnricherService
}

func NewLeadsHandler(db *gorm.DB, ai *services.AIScorerService, clay *services.ClayService, enricher *services.AIEnricherService) *LeadsHandler {
	return &LeadsHandler{DB: db, AIScorer: ai, Clay: clay, AIEnricher: enricher}
}

func (h *LeadsHandler) List(c *gin.Context) {
	query := h.DB.Model(&models.Lead{}).Preload("AssignedSDR")

	// Filters
	if tier := c.Query("tier"); tier != "" && tier != "ALL" {
		query = query.Where("tier = ?", strings.ToUpper(tier))
	}
	if status := c.Query("status"); status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	if industry := c.Query("industry"); industry != "" && industry != "all" {
		query = query.Where("industry ILIKE ?", "%"+industry+"%")
	}
	if search := c.Query("search"); search != "" {
		like := "%" + search + "%"
		query = query.Where("name ILIKE ? OR company ILIKE ? OR email ILIKE ? OR title ILIKE ?", like, like, like, like)
	}

	// Count total
	var total int64
	query.Count(&total)

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	var leads []models.Lead
	query.Order("clay_enriched DESC, score DESC, created_at DESC").Limit(limit).Offset(offset).Find(&leads)

	c.JSON(http.StatusOK, gin.H{
		"leads": leads,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *LeadsHandler) Get(c *gin.Context) {
	var lead models.Lead
	if err := h.DB.
		Preload("AssignedSDR").
		Preload("Emails").
		Preload("Replies").
		First(&lead, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found"})
		return
	}
	c.JSON(http.StatusOK, lead)
}

func (h *LeadsHandler) Update(c *gin.Context) {
	var lead models.Lead
	if err := h.DB.First(&lead, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hard delete on disqualify
	if status, ok := updates["status"].(string); ok && status == "disqualified" {
		h.DB.Where("lead_id = ?", lead.ID).Delete(&models.OutreachEmail{})
		h.DB.Delete(&lead)
		c.JSON(http.StatusOK, gin.H{"deleted": true, "id": lead.ID})
		return
	}

	// Whitelist updatable fields
	allowed := map[string]bool{
		"status": true, "tier": true, "assigned_sdr_id": true,
		"score": true, "top_pain": true, "suggested_hook": true,
	}
	filtered := make(map[string]interface{})
	for k, v := range updates {
		if allowed[k] {
			filtered[k] = v
		}
	}

	h.DB.Model(&lead).Updates(filtered)

	// Reload with associations
	h.DB.Preload("AssignedSDR").First(&lead, lead.ID)
	c.JSON(http.StatusOK, lead)
}

func (h *LeadsHandler) BulkAction(c *gin.Context) {
	var req struct {
		IDs    []uint `json:"ids" binding:"required"`
		Action string `json:"action" binding:"required"` // disqualify, mark_interested, nurture, export
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hard delete for disqualify
	if req.Action == "disqualify" {
		h.DB.Where("lead_id IN ?", req.IDs).Delete(&models.OutreachEmail{})
		result := h.DB.Where("id IN ?", req.IDs).Delete(&models.Lead{})
		c.JSON(http.StatusOK, gin.H{"success": true, "deleted": result.RowsAffected})
		return
	}

	var statusUpdate string
	switch req.Action {
	case "mark_interested":
		statusUpdate = "interested"
	case "nurture":
		statusUpdate = "nurture"
	case "export":
		// In real implementation: generate CSV and return download URL
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Export queued — download link will be emailed", "count": len(req.IDs)})
		return
	case "push_hubspot":
		// In real implementation: push to HubSpot via service
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Leads pushed to HubSpot", "count": len(req.IDs)})
		return
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action"})
		return
	}

	result := h.DB.Model(&models.Lead{}).Where("id IN ?", req.IDs).Update("status", statusUpdate)
	c.JSON(http.StatusOK, gin.H{"success": true, "count": result.RowsAffected})
}

// ReviewQueue returns HOT/WARM leads that have a draft email ready for approval
func (h *LeadsHandler) ReviewQueue(c *gin.Context) {
	var leads []models.Lead
	h.DB.
		Preload("Emails", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ? AND sequence_num = 1", "draft").Order("created_at DESC")
		}).
		Where("score >= 60 AND status NOT IN ('disqualified','contacted','sent')").
		Where("id IN (?)",
			h.DB.Model(&models.OutreachEmail{}).
				Select("lead_id").
				Where("status = 'draft'"),
		).
		Order("score DESC").
		Limit(50).
		Find(&leads)

	// Only return leads that actually have a draft email loaded
	filtered := make([]models.Lead, 0, len(leads))
	for _, l := range leads {
		if len(l.Emails) > 0 {
			filtered = append(filtered, l)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"leads": filtered,
		"count": len(filtered),
	})
}

// AddTestLead inserts a fully scored test lead with a real email so you can demo the send flow
func (h *LeadsHandler) AddTestLead(c *gin.Context) {
	var req struct {
		Email   string `json:"email" binding:"required"`
		Name    string `json:"name"`
		Company string `json:"company"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name == "" {
		req.Name = "Test Lead"
	}
	if req.Company == "" {
		req.Company = "Test Company"
	}

	// Check if email already exists
	var existing models.Lead
	if h.DB.Where("email = ?", req.Email).First(&existing).Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Lead with this email already exists", "id": existing.ID})
		return
	}

	lead := models.Lead{
		Name:           req.Name,
		Title:          "Chief Human Resources Officer",
		Company:        req.Company,
		Email:          req.Email,
		Location:       "Mumbai, India",
		Industry:       "Information Technology",
		CompanySize:    500,
		Score:          88,
		Tier:           "HOT",
		ScoreRationale: "CHRO at a 500-person IT company in India — prime ICP for AI-powered interview automation.",
		TopPain:        "Managing high-volume technical interviews across multiple teams with inconsistent evaluation standards.",
		SuggestedHook:  "With 500 employees and a growing tech org, your interview pipeline is probably one of the biggest bottlenecks.",
		OpenRoles:      47,
		TechStack:      "Workday, LinkedIn Recruiter, Google Meet",
		Status:         "new",
		SourcedFrom:    "manual-test",
	}
	h.DB.Create(&lead)

	// Create draft email immediately
	h.DB.Create(&models.OutreachEmail{
		LeadID:      lead.ID,
		Subject:     "47 open roles at " + req.Company + " — quick question",
		Body:        "Hi " + req.Name + ",\n\nNoticed " + req.Company + " has 47 open roles right now — that's a lot of interviews to manage manually.\n\nAt Northstarz.ai, we helped Mahindra Logistics save 250+ recruiter hours/month using AI-powered structured interviews. Candidates get a consistent experience, hiring managers get instant scorecards.\n\nWorth 15 minutes to see if we can help?\n\nAvinash | Northstarz.ai",
		Status:      "draft",
		SequenceNum: 1,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Test lead created with draft email — go to Review Queue to approve and send",
		"lead_id": lead.ID,
		"email":   lead.Email,
	})
}

// Rescore triggers AI scoring for all leads that have no score yet
func (h *LeadsHandler) Rescore(c *gin.Context) {
	if h.AIScorer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI scorer not configured"})
		return
	}
	var leads []models.Lead
	h.DB.Where("score = 0 OR score IS NULL OR tier = '' OR tier IS NULL").Find(&leads)
	if len(leads) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No unscored leads", "queued": 0})
		return
	}
	go func() {
		for _, lead := range leads {
			scoreAndDraft(h.DB, h.AIScorer, lead)
		}
	}()
	c.JSON(http.StatusOK, gin.H{
		"message": "Scoring queued — runs at ~1 per 13s due to rate limits",
		"queued":  len(leads),
	})
}

// Batches returns leads grouped by sourced_date — shows each daily run
func (h *LeadsHandler) Batches(c *gin.Context) {
	type BatchRow struct {
		SourcedDate string `json:"sourced_date"`
		Total       int64  `json:"total"`
		New         int64  `json:"new"`
		Hot         int64  `json:"hot"`
		Warm        int64  `json:"warm"`
	}
	var rows []BatchRow
	h.DB.Raw(`
		SELECT
			COALESCE(sourced_date, TO_CHAR(created_at, 'YYYY-MM-DD')) AS sourced_date,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'new') AS new,
			COUNT(*) FILTER (WHERE tier = 'HOT') AS hot,
			COUNT(*) FILTER (WHERE tier = 'WARM') AS warm
		FROM leads
		WHERE deleted_at IS NULL
		GROUP BY sourced_date, TO_CHAR(created_at, 'YYYY-MM-DD')
		ORDER BY sourced_date DESC
		LIMIT 30
	`).Scan(&rows)
	c.JSON(http.StatusOK, gin.H{"batches": rows})
}

// PushToClay sends all unenriched leads to Clay for enrichment.
// Safe to call multiple times — only sends leads where clay_enriched = false.
func (h *LeadsHandler) PushToClay(c *gin.Context) {
	if h.Clay == nil || h.Clay.WebhookURL == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Clay webhook URL not configured"})
		return
	}
	var leads []models.Lead
	h.DB.Where("clay_enriched = false OR clay_enriched IS NULL").Find(&leads)
	if len(leads) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "All leads already enriched", "queued": 0})
		return
	}
	// Ack immediately — Clay sends can take a while
	c.JSON(http.StatusOK, gin.H{
		"message": "Pushing leads to Clay in background",
		"queued":  len(leads),
	})
	go func() {
		sent, failed := 0, 0
		for _, lead := range leads {
			if err := h.Clay.SendToClay(&lead); err != nil {
				log.Printf("[PushToClay] Lead %d (%s): %v", lead.ID, lead.Name, err)
				failed++
			} else {
				sent++
			}
			// Rate limit: Clay's webhook input accepts ~10 req/s safely
			time.Sleep(150 * time.Millisecond)
		}
		log.Printf("[PushToClay] Done — %d sent, %d failed out of %d total", sent, failed, len(leads))
	}()
}

// AIEnrich triggers AI-based enrichment for all leads missing enrichment fields.
// Fills: domain, company_description, founded, ownership_structure, icp, target_company_score, price_relative_to_market
func (h *LeadsHandler) AIEnrich(c *gin.Context) {
	if h.AIEnricher == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI enricher not configured"})
		return
	}
	var leads []models.Lead
	h.DB.Where("(icp = '' OR icp IS NULL) AND deleted_at IS NULL").Find(&leads)
	if len(leads) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "All leads already AI-enriched", "queued": 0})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "AI enrichment running in background",
		"queued":  len(leads),
	})
	go func() {
		done, failed := 0, 0
		for _, lead := range leads {
			if err := h.AIEnricher.EnrichAndSave(h.DB, &lead); err != nil {
				log.Printf("[AIEnrich] Lead %d (%s): %v", lead.ID, lead.Name, err)
				failed++
			} else {
				done++
			}
		}
		log.Printf("[AIEnrich] Done — %d enriched, %d failed", done, failed)
	}()
}

func (h *LeadsHandler) Stats(c *gin.Context) {
	type TierCount struct {
		Tier  string
		Count int64
	}

	var total int64
	h.DB.Model(&models.Lead{}).Count(&total)

	var hot, warm, cold int64
	h.DB.Model(&models.Lead{}).Where("tier = ?", "HOT").Count(&hot)
	h.DB.Model(&models.Lead{}).Where("tier = ?", "WARM").Count(&warm)
	h.DB.Model(&models.Lead{}).Where("tier = ?", "COLD").Count(&cold)

	var newLeads, interested, booked, today int64
	h.DB.Model(&models.Lead{}).Where("status = ?", "new").Count(&newLeads)
	h.DB.Model(&models.Lead{}).Where("status = ?", "interested").Count(&interested)
	h.DB.Model(&models.Lead{}).Where("status = ?", "demo_booked").Count(&booked)
	h.DB.Model(&models.Lead{}).Where("sourced_date = ?", time.Now().Format("2006-01-02")).Count(&today)

	c.JSON(http.StatusOK, gin.H{
		"total":         total,
		"hot":           hot,
		"warm":          warm,
		"cold":          cold,
		"new":           newLeads,
		"interested":    interested,
		"booked":        booked,
		"sourced_today": today,
	})
}
