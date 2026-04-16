package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/northstarz/leadgen/internal/models"
)

// ClayService sends leads to Clay for enrichment, scoring, and email generation.
// Clay processes asynchronously and calls back via POST /webhooks/clay
type ClayService struct {
	WebhookURL string
	httpClient *http.Client
}

func NewClayService(webhookURL string) *ClayService {
	return &ClayService{
		WebhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// ClayLeadPayload is the data we send to Clay's webhook input
// Fields map directly to columns in your Clay table
type ClayLeadPayload struct {
	// Identity — used for dedup in Clay
	LeadID      uint   `json:"lead_id"`       // Our DB ID — Clay stores this to call back
	LinkedInURL string `json:"linkedin_url"`
	Email       string `json:"email,omitempty"` // pre-filled if Signal Hire already found it

	// Raw profile (from Phantombuster)
	FullName    string `json:"full_name"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Title       string `json:"title"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	Industry    string `json:"industry"`
	CompanySize int    `json:"company_size"`

	// Source metadata
	SourcedFrom string `json:"sourced_from"`
	DateAdded   string `json:"date_added"`
}

// SendToClay POSTs a lead to Clay's webhook source table.
// Clay will:
//  1. Deduplicate by linkedin_url
//  2. Run pre-filters (title, size, geo)
//  3. Enrich (open roles, tech stack, news)
//  4. Score (AI column 0-100)
//  5. Generate email (AI column)
//  6. Webhook back to our /webhooks/clay endpoint
func (s *ClayService) SendToClay(lead *models.Lead) error {
	if s.WebhookURL == "" {
		fmt.Printf("[MOCK Clay] Would send lead %d (%s at %s) to Clay\n", lead.ID, lead.Name, lead.Company)
		return nil
	}

	firstName := ""
	lastName := ""
	parts := splitName(lead.Name)
	if len(parts) > 0 {
		firstName = parts[0]
	}
	if len(parts) > 1 {
		lastName = parts[len(parts)-1]
	}

	payload := ClayLeadPayload{
		LeadID:      lead.ID,
		LinkedInURL: lead.LinkedInURL,
		Email:       lead.Email,
		FullName:    lead.Name,
		FirstName:   firstName,
		LastName:    lastName,
		Title:       lead.Title,
		Company:     lead.Company,
		Location:    lead.Location,
		Industry:    lead.Industry,
		CompanySize: lead.CompanySize,
		SourcedFrom: lead.SourcedFrom,
		DateAdded:   time.Now().Format("2006-01-02"),
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("clay marshal: %w", err)
	}

	req, err := http.NewRequest("POST", s.WebhookURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("clay request build: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("clay webhook POST: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("clay webhook error %d: %s", resp.StatusCode, string(respBody))
	}

	fmt.Printf("[Clay] Lead %d (%s) sent OK — status %d response: %s\n", lead.ID, lead.Name, resp.StatusCode, string(respBody))
	return nil
}

// GenerateEmail is the LOCAL mock used by the dashboard "Generate Email" button.
// In production: Clay generates the email asynchronously and sends it back via webhook.
// This mock is only used when Clay hasn't processed the lead yet.
func (s *ClayService) GenerateEmail(lead *models.Lead) (subject, body string) {
	firstName := ""
	parts := splitName(lead.Name)
	if len(parts) > 0 {
		firstName = parts[0]
	}

	openRoles := lead.OpenRoles
	company := lead.Company

	if lead.SuggestedHook != "" {
		subject = fmt.Sprintf("%d open roles at %s — quick Q", openRoles, company)
		body = fmt.Sprintf(
			"Hi %s,\n\n%s\n\nAt Northstarz.ai, we've helped companies like Mahindra Logistics save 250+ recruiter hours/month with AI interviews.\n\nWorth 15 minutes?\n\nAvinash | Northstarz.ai",
			firstName, lead.SuggestedHook,
		)
		return
	}

	subject = fmt.Sprintf("%d open roles at %s — quick Q", openRoles, company)
	body = fmt.Sprintf(
		"Hi %s,\n\nNoticed %s is scaling fast — %d open roles in the last 30 days. That's a lot of interviews for your team to manage manually.\n\nAt Northstarz.ai, we helped Mahindra Logistics save 250+ recruiter hours using AI-powered structured interviews.\n\nWorth 15 minutes?\n\nAvinash | Northstarz.ai",
		firstName, company, openRoles,
	)
	return
}

// SplitName is exported for use by other packages
func SplitName(name string) []string { return splitName(name) }

func splitName(name string) []string {
	parts := []string{}
	current := ""
	for _, r := range name {
		if r == ' ' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
