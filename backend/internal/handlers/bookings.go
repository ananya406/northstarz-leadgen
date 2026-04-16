package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/models"
	"gorm.io/gorm"
)

type BookingsHandler struct {
	DB *gorm.DB
}

func NewBookingsHandler(db *gorm.DB) *BookingsHandler {
	return &BookingsHandler{DB: db}
}

func (h *BookingsHandler) List(c *gin.Context) {
	query := h.DB.Model(&models.Booking{}).Preload("Lead").Preload("SDRUser")

	if status := c.Query("status"); status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	var bookings []models.Booking
	query.Order("meeting_time ASC").Find(&bookings)

	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}

func (h *BookingsHandler) Get(c *gin.Context) {
	var booking models.Booking
	if err := h.DB.Preload("Lead").Preload("SDRUser").First(&booking, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}
	c.JSON(http.StatusOK, booking)
}

func (h *BookingsHandler) UpdateStatus(c *gin.Context) {
	var booking models.Booking
	if err := h.DB.First(&booking, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.DB.Model(&booking).Update("status", req.Status)
	booking.Status = req.Status
	c.JSON(http.StatusOK, booking)
}
