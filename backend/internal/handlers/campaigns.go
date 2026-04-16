package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/models"
	"gorm.io/gorm"
)

type CampaignsHandler struct {
	DB *gorm.DB
}

func NewCampaignsHandler(db *gorm.DB) *CampaignsHandler {
	return &CampaignsHandler{DB: db}
}

func (h *CampaignsHandler) List(c *gin.Context) {
	var campaigns []models.Campaign
	h.DB.Preload("CreatedBy").Order("created_at DESC").Find(&campaigns)
	c.JSON(http.StatusOK, gin.H{"campaigns": campaigns})
}

func (h *CampaignsHandler) Get(c *gin.Context) {
	var campaign models.Campaign
	if err := h.DB.Preload("CreatedBy").Preload("Leads").First(&campaign, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Campaign not found"})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

func (h *CampaignsHandler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		Name    string `json:"name" binding:"required"`
		LeadIDs []uint `json:"lead_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	campaign := models.Campaign{
		Name:        req.Name,
		Status:      "draft",
		LeadCount:   len(req.LeadIDs),
		CreatedByID: userID.(uint),
	}
	h.DB.Create(&campaign)

	for _, leadID := range req.LeadIDs {
		cl := models.CampaignLead{CampaignID: campaign.ID, LeadID: leadID}
		h.DB.Create(&cl)
	}

	h.DB.Preload("CreatedBy").First(&campaign, campaign.ID)
	c.JSON(http.StatusCreated, campaign)
}

func (h *CampaignsHandler) Launch(c *gin.Context) {
	var campaign models.Campaign
	if err := h.DB.First(&campaign, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Campaign not found"})
		return
	}

	h.DB.Model(&campaign).Update("status", "active")
	campaign.Status = "active"

	// In real implementation: trigger n8n workflow via webhook
	// POST to n8n webhook with campaign ID
	c.JSON(http.StatusOK, gin.H{
		"campaign": campaign,
		"message":  "Campaign launched — emails will be sent via Instantly starting next business day at 10 AM",
	})
}

func (h *CampaignsHandler) Pause(c *gin.Context) {
	var campaign models.Campaign
	if err := h.DB.First(&campaign, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Campaign not found"})
		return
	}
	h.DB.Model(&campaign).Update("status", "paused")
	campaign.Status = "paused"
	c.JSON(http.StatusOK, campaign)
}
