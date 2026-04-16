package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/models"
	"github.com/northstarz/leadgen/internal/services"
	"gorm.io/gorm"
)

type RepliesHandler struct {
	DB          *gorm.DB
	Slack       *services.SlackService
	HubSpot     *services.HubSpotService
	Instantly   *services.InstantlyService
	Resend      *services.ResendService
	CalendlyURL string
}

func NewRepliesHandler(db *gorm.DB, slack *services.SlackService, hubspot *services.HubSpotService, instantly *services.InstantlyService, resend *services.ResendService, calendlyURL string) *RepliesHandler {
	return &RepliesHandler{DB: db, Slack: slack, HubSpot: hubspot, Instantly: instantly, Resend: resend, CalendlyURL: calendlyURL}
}

// List returns all replies for the inbox
func (h *RepliesHandler) List(c *gin.Context) {
	query := h.DB.Model(&models.Reply{}).Preload("Lead")

	if classification := c.Query("classification"); classification != "" && classification != "all" {
		query = query.Where("classification = ?", classification)
	}
	if handled := c.Query("handled"); handled == "false" {
		query = query.Where("is_handled = false")
	} else if handled == "true" {
		query = query.Where("is_handled = true")
	}

	var replies []models.Reply
	query.Order("received_at DESC").Find(&replies)

	// Unhandled count
	var unhandledCount int64
	h.DB.Model(&models.Reply{}).Where("is_handled = false").Count(&unhandledCount)

	c.JSON(http.StatusOK, gin.H{
		"replies":         replies,
		"unhandled_count": unhandledCount,
	})
}

// Get returns a single reply with full details
func (h *RepliesHandler) Get(c *gin.Context) {
	var reply models.Reply
	if err := h.DB.Preload("Lead").First(&reply, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reply not found"})
		return
	}
	c.JSON(http.StatusOK, reply)
}

// Classify runs AI classification on a reply
func (h *RepliesHandler) Classify(c *gin.Context) {
	var reply models.Reply
	if err := h.DB.Preload("Lead").First(&reply, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reply not found"})
		return
	}

	classification, sentiment, keyInsight, suggestedAction, suggestedReply, confidence :=
		services.ClassifyReply(reply.Body)

	updates := map[string]interface{}{
		"classification":   classification,
		"sentiment":        sentiment,
		"key_insight":      keyInsight,
		"suggested_action": suggestedAction,
		"suggested_reply":  suggestedReply,
		"confidence":       confidence,
	}
	h.DB.Model(&reply).Updates(updates)

	// Side effects based on classification
	h.handleClassificationSideEffects(&reply, classification)

	// Reload
	h.DB.Preload("Lead").First(&reply, reply.ID)
	c.JSON(http.StatusOK, reply)
}

// Handle marks a reply as handled
func (h *RepliesHandler) Handle(c *gin.Context) {
	var reply models.Reply
	if err := h.DB.First(&reply, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reply not found"})
		return
	}
	h.DB.Model(&reply).Update("is_handled", true)
	reply.IsHandled = true
	c.JSON(http.StatusOK, reply)
}

// Respond sends an AI-drafted (or edited) reply
func (h *RepliesHandler) Respond(c *gin.Context) {
	var reply models.Reply
	if err := h.DB.Preload("Lead").First(&reply, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reply not found"})
		return
	}

	var req struct {
		Body string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mock send the response
	h.DB.Model(&reply).Update("is_handled", true)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reply sent successfully"})
}

// CreateFromWebhook is called by the Instantly webhook when a new reply arrives
func (h *RepliesHandler) CreateFromWebhook(leadID uint, emailID *uint, body string) (*models.Reply, error) {
	classification, sentiment, keyInsight, suggestedAction, suggestedReply, confidence :=
		services.ClassifyReply(body)

	reply := models.Reply{
		LeadID:          leadID,
		EmailID:         emailID,
		Body:            body,
		Classification:  classification,
		Confidence:      confidence,
		Sentiment:       sentiment,
		KeyInsight:      keyInsight,
		SuggestedAction: suggestedAction,
		SuggestedReply:  suggestedReply,
		ReceivedAt:      time.Now(),
	}
	h.DB.Create(&reply)
	h.DB.Preload("Lead").First(&reply, reply.ID)
	h.handleClassificationSideEffects(&reply, classification)
	return &reply, nil
}

func (h *RepliesHandler) handleClassificationSideEffects(reply *models.Reply, classification string) {
	// Reload lead to get latest data including email
	var lead models.Lead
	h.DB.First(&lead, reply.LeadID)

	switch classification {
	case "INTERESTED":
		h.DB.Model(&models.Lead{}).Where("id = ?", reply.LeadID).Update("status", "interested")
		h.Slack.SendAlert("🔴 HOT REPLY — " + lead.Name + " at " + lead.Company + " is interested. Respond within 1 hour.")
		h.HubSpot.CreateDeal(lead.Name, lead.Company, lead.Score)

		// Auto-send Calendly link via Resend if we have the lead's email
		if lead.Email != "" && h.CalendlyURL != "" && h.Resend != nil {
			leadEmail := lead.Email
			leadName := lead.Name
			leadCompany := lead.Company
			calendlyURL := h.CalendlyURL
			go func() {
				if _, err := h.Resend.SendCalendlyLink(leadEmail, leadName, leadCompany, calendlyURL); err != nil {
					log.Printf("[Calendly] Failed to send to %s: %v", leadEmail, err)
				} else {
					log.Printf("[Calendly] Link sent to %s (%s)", leadName, leadEmail)
				}
			}()
		}

	case "NOT_INTERESTED":
		h.DB.Model(&models.Lead{}).Where("id = ?", reply.LeadID).Update("status", "disqualified")

	case "UNSUBSCRIBE":
		h.DB.Model(&models.Lead{}).Where("id = ?", reply.LeadID).Update("status", "disqualified")
		h.Slack.SendAlert("🚫 UNSUBSCRIBE — " + lead.Name + " at " + lead.Company + " unsubscribed.")

	case "OBJECTION":
		h.Slack.SendAlert("⚠️ OBJECTION — " + lead.Name + " at " + lead.Company + " has an objection. Review within 4 hours.")
	}
}

// SimulateReply injects a fake reply for a lead — useful for demo/testing without needing a real Instantly webhook
func (h *RepliesHandler) SimulateReply(c *gin.Context) {
	var req struct {
		LeadID uint   `json:"lead_id" binding:"required"`
		Body   string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var lead models.Lead
	if err := h.DB.First(&lead, req.LeadID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found"})
		return
	}

	reply, err := h.CreateFromWebhook(lead.ID, nil, req.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process reply"})
		return
	}

	log.Printf("[SimulateReply] Lead %d (%s) → %s (%.0f%%)", lead.ID, lead.Name, reply.Classification, reply.Confidence*100)
	c.JSON(http.StatusOK, gin.H{
		"reply_id":       reply.ID,
		"classification": reply.Classification,
		"confidence":     reply.Confidence,
		"suggested_reply": reply.SuggestedReply,
		"message":        "Reply simulated and classified",
	})
}
