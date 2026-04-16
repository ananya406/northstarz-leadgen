package models

import (
	"time"

	"gorm.io/gorm"
)

// Base replaces gorm.Model with proper lowercase JSON tags so the frontend gets
// "id", "created_at", "updated_at" instead of Go's default "ID", "CreatedAt", etc.
type Base struct {
	ID        uint           `gorm:"primarykey;autoIncrement" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User — team member (admin or sdr)
type User struct {
	Base
	Email    string `gorm:"uniqueIndex;not null" json:"email"`
	Password string `gorm:"not null" json:"-"`
	Name     string `json:"name"`
	Role     string `gorm:"default:'sdr'" json:"role"` // admin, sdr
	Initials string `json:"initials"`
}

// Lead — prospective customer sourced via Phantombuster
type Lead struct {
	Base
	Name        string `json:"name"`
	Title       string `json:"title"`
	Company     string `json:"company"`
	Email       string `json:"email"`
	LinkedInURL string `json:"linkedin_url"`
	Location    string `json:"location"`
	Industry    string `json:"industry"`
	CompanySize int    `json:"company_size"`

	// AI Scoring
	Score          int    `json:"score"`
	Tier           string `json:"tier"`            // HOT, WARM, COLD
	ScoreRationale string `json:"score_rationale"`
	ScoreBreakdown string `json:"score_breakdown"` // JSON: {headcount, ats, open_roles, growth, industry}
	TopPain        string `json:"top_pain"`
	SuggestedHook  string `json:"suggested_hook"`

	// Company Signals (from Clay enrichment)
	OpenRoles   int    `json:"open_roles"`
	TechStack   string `json:"tech_stack"`   // JSON array string
	CompanyNews string `json:"company_news"`
	Funding     string `json:"funding"`

	// Clay enrichment fields
	Domain                string  `json:"domain"`
	CompanyDescription    string  `json:"company_description"`
	Founded               string  `json:"founded"`
	OwnershipStructure    string  `json:"ownership_structure"`
	PriceRelativeToMarket string  `json:"price_relative_to_market"`
	TargetCompanyScore    float64 `json:"target_company_score"`
	ICP                   string  `json:"icp"`
	CustomerDomains       string  `json:"customer_domains"`
	Customers             string  `json:"customers"`
	JobOpenings           int     `json:"job_openings"`
	ClayEnriched          bool    `gorm:"default:false" json:"clay_enriched"`

	// Status & Routing
	Status        string `gorm:"default:'new'" json:"status"`
	SourcedFrom   string `json:"sourced_from"`
	SourcedDate   string `json:"sourced_date"`
	AssignedSDRID *uint  `json:"assigned_sdr_id"`

	AssignedSDR *User           `gorm:"foreignKey:AssignedSDRID" json:"assigned_sdr,omitempty"`
	Emails      []OutreachEmail `gorm:"foreignKey:LeadID" json:"emails,omitempty"`
	Replies     []Reply         `gorm:"foreignKey:LeadID" json:"replies,omitempty"`
}

// OutreachEmail — email draft / sent via Instantly
type OutreachEmail struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	LeadID      uint           `json:"lead_id"`
	Subject     string         `json:"subject"`
	Body        string         `json:"body"`
	Status      string         `gorm:"default:'draft'" json:"status"`
	SequenceNum int            `gorm:"default:1" json:"sequence_num"`
	SentAt      *time.Time     `json:"sent_at"`
	OpenedAt    *time.Time     `json:"opened_at"`
	CampaignID  *uint          `json:"campaign_id"`

	Lead Lead `gorm:"foreignKey:LeadID" json:"lead,omitempty"`
}

// Reply — inbound reply classified by AI
type Reply struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	LeadID          uint      `json:"lead_id"`
	EmailID         *uint     `json:"email_id"`
	Body            string    `json:"body"`
	Classification  string    `json:"classification"`
	Confidence      float64   `json:"confidence"`
	Sentiment       string    `json:"sentiment"`
	KeyInsight      string    `json:"key_insight"`
	SuggestedAction string    `json:"suggested_action"`
	SuggestedReply  string    `json:"suggested_reply"`
	IsHandled       bool      `gorm:"default:false" json:"is_handled"`
	ReceivedAt      time.Time `json:"received_at"`

	Lead Lead `gorm:"foreignKey:LeadID" json:"lead,omitempty"`
}

// Campaign — outreach campaign tracking
type Campaign struct {
	Base
	Name        string `json:"name"`
	Status      string `gorm:"default:'draft'" json:"status"`
	LeadCount   int    `json:"lead_count"`
	SentCount   int    `json:"sent_count"`
	OpenCount   int    `json:"open_count"`
	ReplyCount  int    `json:"reply_count"`
	BookedCount int    `json:"booked_count"`
	CreatedByID uint   `json:"created_by_id"`

	CreatedBy User           `gorm:"foreignKey:CreatedByID" json:"created_by,omitempty"`
	Leads     []CampaignLead `gorm:"foreignKey:CampaignID" json:"campaign_leads,omitempty"`
}

// CampaignLead — join table
type CampaignLead struct {
	Base
	CampaignID uint   `json:"campaign_id"`
	LeadID     uint   `json:"lead_id"`
	Status     string `gorm:"default:'pending'" json:"status"`
}

// Booking — demo meeting booked via Calendly
type Booking struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	LeadID        uint      `json:"lead_id"`
	SDRUserID     *uint     `json:"sdr_user_id"`
	MeetingTime   time.Time `json:"meeting_time"`
	Status        string    `gorm:"default:'scheduled'" json:"status"`
	CalendlyURL   string    `json:"calendly_url"`
	HubSpotDealID string    `json:"hubspot_deal_id"`
	MeetingPrep   string    `json:"meeting_prep"`

	Lead    Lead  `gorm:"foreignKey:LeadID" json:"lead,omitempty"`
	SDRUser *User `gorm:"foreignKey:SDRUserID" json:"sdr_user,omitempty"`
}
