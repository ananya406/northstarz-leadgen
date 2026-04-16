package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/models"
	"github.com/northstarz/leadgen/internal/services"
	"gorm.io/gorm"
)

type EmailsHandler struct {
	DB           *gorm.DB
	ClayService  *services.ClayService
	Instantly    *services.InstantlyService
	ResendSvc    *services.ResendService
	CampaignID   string
	CalendlyURL  string
}

func NewEmailsHandler(db *gorm.DB, clay *services.ClayService, instantly *services.InstantlyService, resend *services.ResendService, campaignID, calendlyURL string) *EmailsHandler {
	return &EmailsHandler{DB: db, ClayService: clay, Instantly: instantly, ResendSvc: resend, CampaignID: campaignID, CalendlyURL: calendlyURL}
}

// GetForLead returns all emails for a lead
func (h *EmailsHandler) GetForLead(c *gin.Context) {
	var emails []models.OutreachEmail
	h.DB.Where("lead_id = ?", c.Param("id")).Order("created_at DESC").Find(&emails)
	c.JSON(http.StatusOK, emails)
}

// ListSent returns all sent/approved emails with their lead data (for the Sent view)
func (h *EmailsHandler) ListSent(c *gin.Context) {
	var emails []models.OutreachEmail
	h.DB.Preload("Lead").
		Where("status IN ?", []string{"sent", "approved", "opened", "clicked"}).
		Order("created_at DESC").
		Limit(100).
		Find(&emails)
	c.JSON(http.StatusOK, gin.H{"emails": emails, "count": len(emails)})
}

// Generate calls Clay (mock) to generate a personalized email for a lead
func (h *EmailsHandler) Generate(c *gin.Context) {
	var lead models.Lead
	if err := h.DB.First(&lead, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found"})
		return
	}

	subject, body := h.ClayService.GenerateEmail(&lead)

	// Determine sequence number
	var count int64
	h.DB.Model(&models.OutreachEmail{}).Where("lead_id = ?", lead.ID).Count(&count)

	email := models.OutreachEmail{
		LeadID:      lead.ID,
		Subject:     subject,
		Body:        body,
		Status:      "draft",
		SequenceNum: int(count) + 1,
	}
	h.DB.Create(&email)

	c.JSON(http.StatusOK, email)
}

// Approve marks an email as approved, updates lead status, and sends via Instantly
func (h *EmailsHandler) Approve(c *gin.Context) {
	var email models.OutreachEmail
	if err := h.DB.Preload("Lead").First(&email, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Email not found"})
		return
	}

	h.DB.Model(&email).Update("status", "approved")

	lead := email.Lead
	willSend := lead.Email != "" && h.CampaignID != ""

	// Only mark contacted if we can actually send — otherwise leave status as-is
	if willSend {
		h.DB.Model(&models.Lead{}).Where("id = ?", email.LeadID).Update("status", "contacted")
	}

	if willSend {
		firstName, lastName := splitNameParts(lead.Name)
		emailID := email.ID
		emailSubject := email.Subject
		emailBody := email.Body
		go func() {
			err := h.Instantly.AddLeadToCampaign(
				h.CampaignID,
				lead.Email,
				firstName, lastName,
				lead.Company,
				emailSubject,
				emailBody,
			)
			if err != nil {
				log.Printf("[Instantly] ERROR sending to %s (%s): %v", lead.Email, lead.Name, err)
				// Roll back to approved (not sent) so user knows it failed
				h.DB.Model(&models.OutreachEmail{}).Where("id = ?", emailID).Update("status", "approved")
			} else {
				log.Printf("[Instantly] ✓ Sent to %s (%s) via campaign %s", lead.Email, lead.Name, h.CampaignID)
				now := time.Now()
				h.DB.Model(&models.OutreachEmail{}).Where("id = ?", emailID).Updates(map[string]interface{}{
					"status":  "sent",
					"sent_at": now,
				})
			}
		}()
	} else {
		log.Printf("[Instantly] No send for lead %d (%s) — email=%q campaignID=%q", lead.ID, lead.Name, lead.Email, h.CampaignID)
	}

	// Reload email with latest status
	h.DB.Preload("Lead").First(&email, email.ID)
	c.JSON(http.StatusOK, gin.H{
		"email":       email,
		"sent":        willSend,
		"send_target": lead.Email,
		"message":     fmt.Sprintf("Email approved. %s", sendStatus(lead.Email, h.CampaignID)),
	})
}

func sendStatus(email, campaignID string) string {
	if email == "" {
		return "No email address on lead — add one to enable sending."
	}
	if campaignID == "" {
		return "No Instantly campaign configured — set INSTANTLY_CAMPAIGN_ID in .env."
	}
	return "Queued for delivery via Instantly."
}

func splitNameParts(name string) (string, string) {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

// Send sends the email via Instantly (mock) and updates status
func (h *EmailsHandler) Send(c *gin.Context) {
	var email models.OutreachEmail
	if err := h.DB.Preload("Lead").First(&email, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Email not found"})
		return
	}

	// Mock send via Instantly
	h.Instantly.SendEmail(email.Lead.Email, email.Subject, email.Body)

	now := time.Now()
	h.DB.Model(&email).Updates(map[string]interface{}{
		"status":  "sent",
		"sent_at": now,
	})

	// Update lead status to "contacted"
	h.DB.Model(&models.Lead{}).Where("id = ?", email.LeadID).Update("status", "contacted")

	email.Status = "sent"
	email.SentAt = &now
	c.JSON(http.StatusOK, email)
}

// Resend re-queues an already-approved/sent email to Instantly, optionally with an updated lead email address
func (h *EmailsHandler) Resend(c *gin.Context) {
	var email models.OutreachEmail
	if err := h.DB.Preload("Lead").First(&email, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Email not found"})
		return
	}

	var req struct {
		LeadEmail string `json:"lead_email"` // optional override
		Subject   string `json:"subject"`    // optional edit
		Body      string `json:"body"`       // optional edit
	}
	c.ShouldBindJSON(&req)

	// Update subject/body if provided
	if req.Subject != "" || req.Body != "" {
		updates := map[string]interface{}{}
		if req.Subject != "" {
			updates["subject"] = req.Subject
			email.Subject = req.Subject
		}
		if req.Body != "" {
			updates["body"] = req.Body
			email.Body = req.Body
		}
		h.DB.Model(&email).Updates(updates)
	}

	// Update lead email if provided
	lead := email.Lead
	if req.LeadEmail != "" && req.LeadEmail != lead.Email {
		if err := h.DB.Model(&models.Lead{}).Where("id = ?", lead.ID).Update("email", req.LeadEmail).Error; err != nil {
			log.Printf("[Resend] Failed to save email for lead %d: %v", lead.ID, err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Could not save email: " + err.Error()})
			return
		}
		lead.Email = req.LeadEmail
	}

	if lead.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Lead has no email address. Provide lead_email in request body."})
		return
	}
	if h.CampaignID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No Instantly campaign configured."})
		return
	}

	firstName, lastName := splitNameParts(lead.Name)
	emailID := email.ID
	emailSubject := email.Subject
	emailBody := email.Body
	campaignID := h.CampaignID

	go func() {
		err := h.Instantly.AddLeadToCampaign(campaignID, lead.Email, firstName, lastName, lead.Company, emailSubject, emailBody)
		if err != nil {
			log.Printf("[Instantly] Resend ERROR to %s: %v", lead.Email, err)
		} else {
			now := time.Now()
			h.DB.Model(&models.OutreachEmail{}).Where("id = ?", emailID).Updates(map[string]interface{}{
				"status":  "sent",
				"sent_at": now,
			})
			h.DB.Model(&models.Lead{}).Where("id = ?", lead.ID).Update("status", "contacted")
			log.Printf("[Instantly] Resent to %s (%s)", lead.Email, lead.Name)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"send_target": lead.Email,
		"message":     fmt.Sprintf("Email queued for resend to %s", lead.Email),
	})
}

// SendCalendlyLink sends a personalised Calendly booking link directly to a lead via Resend
func (h *EmailsHandler) SendCalendlyLink(c *gin.Context) {
	var lead models.Lead
	if err := h.DB.First(&lead, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lead not found"})
		return
	}

	// Allow overriding email and calendly URL in request body
	var req struct {
		Email       string `json:"email"`
		CalendlyURL string `json:"calendly_url"`
	}
	c.ShouldBindJSON(&req)

	toEmail := lead.Email
	if req.Email != "" {
		toEmail = req.Email
		// Persist the email update to the lead
		h.DB.Model(&models.Lead{}).Where("id = ?", lead.ID).Update("email", toEmail)
		lead.Email = toEmail
	}

	if toEmail == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Lead has no email address. Provide email in request body."})
		return
	}

	calendlyURL := h.CalendlyURL
	if req.CalendlyURL != "" {
		calendlyURL = req.CalendlyURL
	}
	if calendlyURL == "" {
		calendlyURL = "https://calendly.com/avinash-northstarz"
	}

	emailID, err := h.ResendSvc.SendCalendlyLink(toEmail, lead.Name, lead.Company, calendlyURL)
	if err != nil {
		log.Printf("[SendCalendlyLink] Failed to send to %s: %v", toEmail, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email: " + err.Error()})
		return
	}

	log.Printf("[SendCalendlyLink] ✓ Sent to %s (%s) | Resend ID: %s", lead.Name, toEmail, emailID)

	// Update lead status to contacted if not already further along
	if lead.Status == "new" || lead.Status == "contacted" {
		h.DB.Model(&models.Lead{}).Where("id = ?", lead.ID).Update("status", "contacted")
	}

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"sent_to":      toEmail,
		"resend_id":    emailID,
		"calendly_url": calendlyURL,
		"message":      "Calendly link sent to " + toEmail,
	})
}

// Update allows editing the email body/subject before sending
func (h *EmailsHandler) Update(c *gin.Context) {
	var email models.OutreachEmail
	if err := h.DB.First(&email, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Email not found"})
		return
	}

	var req struct {
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if req.Subject != "" {
		updates["subject"] = req.Subject
	}
	if req.Body != "" {
		updates["body"] = req.Body
	}
	h.DB.Model(&email).Updates(updates)

	c.JSON(http.StatusOK, email)
}
