package services

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// ResendService — transactional email via Resend.com
type ResendService struct {
	APIKey     string
	FromEmail  string
	httpClient *http.Client
}

func NewResendService(apiKey string) *ResendService {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	// Use the verified sender from Resend.
	// If northstarz.ai domain DNS is verified → use outreach@northstarz.ai
	// Until then, onboarding@resend.dev is the default test sender on any Resend account.
	from := "Avinash | Northstarz.ai <onboarding@resend.dev>"
	if os.Getenv("RESEND_FROM_EMAIL") != "" {
		from = os.Getenv("RESEND_FROM_EMAIL")
	}
	return &ResendService{
		APIKey:     apiKey,
		FromEmail:  from,
		httpClient: &http.Client{Timeout: 15 * time.Second, Transport: transport},
	}
}

type ResendEmailRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
	HTML    string   `json:"html,omitempty"`
}

type ResendEmailResponse struct {
	ID string `json:"id"`
}

// Send sends a transactional email via Resend.com.
// Returns the Resend email ID on success.
func (s *ResendService) Send(to, subject, textBody string) (string, error) {
	if s.APIKey == "" {
		fmt.Printf("[MOCK Resend] To: %s | Subject: %s\n", to, textBody[:min(50, len(textBody))])
		return "mock-email-id", nil
	}

	htmlBody := textToHTML(textBody)

	payload := ResendEmailRequest{
		From:    s.FromEmail,
		To:      []string{to},
		Subject: subject,
		Text:    textBody,
		HTML:    htmlBody,
	}
	payloadBytes, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewReader(payloadBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("resend send: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("resend error %d: %s", resp.StatusCode, string(respBody))
	}

	var result ResendEmailResponse
	json.Unmarshal(respBody, &result)
	fmt.Printf("[Resend] ✓ Sent to %s | ID: %s\n", to, result.ID)
	return result.ID, nil
}

// SendCalendlyLink sends a personalised Calendly booking link email to a lead.
func (s *ResendService) SendCalendlyLink(toEmail, leadName, company, calendlyURL string) (string, error) {
	firstName := leadName
	if parts := strings.Fields(leadName); len(parts) > 0 {
		firstName = parts[0]
	}

	subject := "Let's connect — book a time with me"
	body := fmt.Sprintf(`Hi %s,

Thanks for your interest in Northstarz.ai!

I'd love to show you how we can help %s streamline your hiring with AI-powered candidate screening.

Here's my calendar — pick a time that works best for you:
%s

It's just 20 minutes, no prep needed.

Looking forward to it!

Avinash | Northstarz.ai
https://northstarz.ai`, firstName, company, calendlyURL)

	return s.Send(toEmail, subject, body)
}

// textToHTML converts plain text to basic HTML (preserves line breaks).
func textToHTML(text string) string {
	escaped := strings.ReplaceAll(text, "&", "&amp;")
	escaped = strings.ReplaceAll(escaped, "<", "&lt;")
	escaped = strings.ReplaceAll(escaped, ">", "&gt;")
	lines := strings.Split(escaped, "\n")
	return "<html><body style='font-family:Arial,sans-serif;font-size:14px;line-height:1.6;color:#333'><p>" +
		strings.Join(lines, "<br>") +
		"</p></body></html>"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
