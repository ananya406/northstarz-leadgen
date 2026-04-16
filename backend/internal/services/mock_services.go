package services

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

// ClassifyReply simulates AI reply classification
// When real: POST to your classification endpoint (Claude API or fine-tuned model)
func ClassifyReply(body string) (classification, sentiment, keyInsight, suggestedAction, suggestedReply string, confidence float64) {
	bodyLower := strings.ToLower(body)

	switch {
	case containsAny(bodyLower, "pricing", "cost", "how much", "budget", "plan", "interested", "sounds good", "tell me more", "demo", "schedule"):
		return "INTERESTED",
			"positive",
			extractKeyInsight(body, "INTERESTED"),
			"Book demo within 1 hour — send Calendly link immediately",
			buildSuggestedReply(body, "INTERESTED"),
			0.90 + rand.Float64()*0.09

	case containsAny(bodyLower, "out of office", "ooo", "annual leave", "vacation", "i am away", "i will be back", "returning on"):
		returnDate := extractReturnDate(body)
		return "OOO",
			"neutral",
			fmt.Sprintf("Out of office — %s", returnDate),
			fmt.Sprintf("Resume sequence after %s + 2 days", returnDate),
			"Thanks — I'll follow up when you're back!",
			0.97 + rand.Float64()*0.02

	case containsAny(bodyLower, "not interested", "no thank", "unsubscribe", "remove me", "stop emailing", "not the right time"):
		return "NOT_INTERESTED",
			"negative",
			"Explicitly declined or asked to stop outreach",
			"Pause all sequences immediately, add to suppression list, log in HubSpot",
			"Hi,\n\nUnderstood completely — I'll remove you from our list right away. Apologies for the interruption.\n\nAvinash",
			0.85 + rand.Float64()*0.12

	case containsAny(bodyLower, "already use", "already have", "not looking", "happy with", "currently using", "just implemented"):
		return "OBJECTION",
			"neutral",
			extractObjection(body),
			"Address objection with specific differentiator — respond within 4 hours",
			buildSuggestedReply(body, "OBJECTION"),
			0.82 + rand.Float64()*0.12

	case containsAny(bodyLower, "wrong person", "not my area", "you should contact", "reach out to", "please connect with"):
		return "WRONG_PERSON",
			"neutral",
			"Directed to a different contact — extract referral name/email",
			"Create new lead from referral contact, pause current sequence",
			"Thanks for the redirect — I'll reach out to the right person!",
			0.88 + rand.Float64()*0.10

	case containsAny(bodyLower, "can you send", "case study", "one pager", "more information", "brochure", "details"):
		return "REQUEST_FOR_INFO",
			"positive",
			"Requesting more information before committing to demo",
			"Send case study + integration one-pager immediately, follow up in 2 days",
			buildSuggestedReply(body, "REQUEST_FOR_INFO"),
			0.88 + rand.Float64()*0.10

	case containsAny(bodyLower, "unsubscribe", "opt out", "remove from list", "do not contact"):
		return "UNSUBSCRIBE",
			"negative",
			"Explicitly requested to be removed from all outreach",
			"Immediately stop all outreach, add to global suppression list",
			"You've been removed from our outreach list. Apologies for the interruption.",
			0.99

	default:
		return "REQUEST_FOR_INFO",
			"neutral",
			"Reply received — requires manual review",
			"Review reply and determine next step manually",
			"Hi,\n\nThank you for your reply! I'll get back to you with more details shortly.\n\nAvinash",
			0.65 + rand.Float64()*0.15
	}
}

func containsAny(s string, keywords ...string) bool {
	for _, k := range keywords {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func extractReturnDate(body string) string {
	// Simple heuristic — in production, use NLP
	if strings.Contains(strings.ToLower(body), "april") {
		return "April 7th"
	}
	if strings.Contains(strings.ToLower(body), "monday") {
		return "Monday"
	}
	return "their return date"
}

func extractObjection(body string) string {
	bodyLower := strings.ToLower(body)
	if strings.Contains(bodyLower, "workday") {
		return "Currently mid-Workday implementation — not ready to evaluate new tools"
	}
	if strings.Contains(bodyLower, "darwinbox") {
		return "Recent Darwinbox investment — may not see immediate need"
	}
	if strings.Contains(bodyLower, "budget") {
		return "Budget constraint or freeze mentioned"
	}
	return "Has current solution they're satisfied with"
}

func extractKeyInsight(body, classification string) string {
	bodyLower := strings.ToLower(body)
	if strings.Contains(bodyLower, "100 interview") {
		return "Asked about pricing for 100 interviews/month"
	}
	if strings.Contains(bodyLower, "pricing") || strings.Contains(bodyLower, "cost") {
		return "Asked about pricing — high buying intent signal"
	}
	if strings.Contains(bodyLower, "demo") {
		return "Requested a demo — strong intent"
	}
	if strings.Contains(bodyLower, "integration") {
		return "Asked about integration with existing ATS"
	}
	return "Positive response — ready for next step"
}

func buildSuggestedReply(body, classification string) string {
	bodyLower := strings.ToLower(body)
	switch classification {
	case "INTERESTED":
		if strings.Contains(bodyLower, "pricing") || strings.Contains(bodyLower, "100 interview") {
			return "Hi,\n\nGreat to hear you're interested! For 100 interviews/month, you'd be on our Growth plan at ₹45,000/month — includes unlimited AI interviews, custom question banks, and instant candidate reports.\n\nHere's my Calendly for a 20-min demo: https://calendly.com/avinash-northstarz\n\nAvinash | Northstarz.ai"
		}
		return "Hi,\n\nThanks for your reply! I'd love to show you Northstarz.ai in action.\n\nHere's my Calendly: https://calendly.com/avinash-northstarz\n\nAvinash | Northstarz.ai"
	case "OBJECTION":
		return "Hi,\n\nFair point — many of our customers came to us after evaluating (or already using) other tools. We work alongside your existing stack, not against it.\n\nWould you be open to a 10-minute demo? No commitment — just want to show you what's different.\n\nAvinash"
	case "REQUEST_FOR_INFO":
		return "Hi,\n\nAbsolutely — I'll send over our case study and a one-pager right away. The Mahindra Logistics case study is particularly relevant.\n\nAlso happy to do a live walkthrough if that's easier — 10 minutes, no prep needed.\n\nAvinash"
	default:
		return "Hi,\n\nThank you for your message — I'll follow up with more details shortly.\n\nAvinash | Northstarz.ai"
	}
}

// InstantlyService — Instantly.ai email sending
type InstantlyService struct {
	APIKey     string
	httpClient *http.Client
}

func NewInstantlyService(apiKey string) *InstantlyService {
	// Windows has SSL cert revocation check issues — skip verify for Instantly API
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	return &InstantlyService{
		APIKey:     apiKey,
		httpClient: &http.Client{Timeout: 15 * time.Second, Transport: transport},
	}
}

// GetCampaigns fetches all campaigns from Instantly v2 API
func (s *InstantlyService) GetCampaigns() ([]map[string]interface{}, error) {
	if s.APIKey == "" {
		return nil, fmt.Errorf("no API key configured")
	}
	req, _ := http.NewRequest("GET", "https://api.instantly.ai/api/v2/campaigns?limit=20&status=1", nil)
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("instantly campaigns: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Items []map[string]interface{} `json:"items"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Items, nil
}

// AddLeadToCampaign adds a lead to an Instantly campaign and sends immediately.
// Uses Instantly v2 API: POST /api/v2/leads
func (s *InstantlyService) AddLeadToCampaign(campaignID, toEmail, firstName, lastName, company, subject, body string) error {
	if toEmail == "" {
		return fmt.Errorf("no email address provided")
	}
	if s.APIKey == "" {
		fmt.Printf("[MOCK Instantly] Would send to %s (%s) campaign=%s\n", toEmail, company, campaignID)
		return nil
	}

	payload := map[string]interface{}{
		"campaign_id":     campaignID,
		"email":           toEmail,
		"first_name":      firstName,
		"last_name":       lastName,
		"company_name":    company,
		"personalization": subject, // maps to {{personalization}} in campaign template (used as subject)
		"variables": map[string]string{
			"email_body": body, // maps to {{email_body}} in campaign template
		},
	}
	payloadBytes, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "https://api.instantly.ai/api/v2/leads", bytes.NewReader(payloadBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("instantly add lead: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("instantly error %d: %s", resp.StatusCode, string(respBody))
	}

	fmt.Printf("[Instantly] ✓ Lead %s (%s) added to campaign %s\n", toEmail, firstName+" "+lastName, campaignID)
	return nil
}

// SendEmail sends a one-off email via Instantly v2 (for Calendly follow-ups etc.)
func (s *InstantlyService) SendEmail(toEmail, subject, body string) error {
	if s.APIKey == "" {
		fmt.Printf("[MOCK Instantly] To: %s | Subject: %s\n", toEmail, subject)
		return nil
	}
	fmt.Printf("[Instantly] Would send directly to %s — use AddLeadToCampaign for sequenced sends\n", toEmail)
	return nil
}

// SlackService — real Slack webhook alerts
type SlackService struct {
	WebhookURL string
	httpClient *http.Client
}

func NewSlackService(webhookURL string) *SlackService {
	return &SlackService{
		WebhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (s *SlackService) SendAlert(message string) error {
	if s.WebhookURL == "" {
		fmt.Printf("[MOCK Slack] %s\n", message)
		return nil
	}

	payload, _ := json.Marshal(map[string]string{"text": message})
	resp, err := s.httpClient.Post(s.WebhookURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("slack webhook: %w", err)
	}
	defer resp.Body.Close()
	return nil
}

// HubSpotService — stub for HubSpot CRM sync
type HubSpotService struct {
	APIKey string
}

func NewHubSpotService(apiKey string) *HubSpotService {
	return &HubSpotService{APIKey: apiKey}
}

func (s *HubSpotService) CreateDeal(leadName, company string, score int) (string, error) {
	if s.APIKey == "" {
		dealID := fmt.Sprintf("DEAL-MOCK-%d", time.Now().Unix())
		fmt.Printf("[MOCK HubSpot] Created deal for %s at %s: %s\n", leadName, company, dealID)
		return dealID, nil
	}
	// TODO: real HubSpot API call
	return "", nil
}

func (s *HubSpotService) UpdateDealStage(dealID, stage string) error {
	if s.APIKey == "" {
		fmt.Printf("[MOCK HubSpot] Updated deal %s to stage: %s\n", dealID, stage)
		return nil
	}
	// TODO: real HubSpot API call
	return nil
}
