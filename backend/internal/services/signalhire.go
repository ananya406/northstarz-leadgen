package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const signalHireBaseURL = "https://api.signalhire.com/v1"

type SignalHireService struct {
	APIKey     string
	httpClient *http.Client
}

func NewSignalHireService(apiKey string) *SignalHireService {
	return &SignalHireService{
		APIKey: apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

type SHContactItem struct {
	LinkedIn string `json:"linkedin,omitempty"`
	Email    string `json:"email,omitempty"`
	Name     string `json:"name,omitempty"`
}

type SHSearchRequest struct {
	Items []SHContactItem `json:"items"`
}

type SHEmail struct {
	Email  string `json:"email"`
	Status string `json:"status"` // verified, unverified
}

type SHPhone struct {
	Phone string `json:"phone"`
	Type  string `json:"type"`
}

type SHCandidate struct {
	Name        string    `json:"name"`
	CurrentJob  string    `json:"currentJob"`
	CompanyName string    `json:"companyName"`
	Emails      []SHEmail `json:"emails"`
	Phones      []SHPhone `json:"phones"`
	LinkedIn    string    `json:"linkedin"`
}

type SHResult struct {
	Status    string      `json:"status"` // found, not_found, pending
	Candidate SHCandidate `json:"candidate"`
}

type SHSearchResponse struct {
	Results []SHResult `json:"results"`
}

// FindByLinkedIn enriches a lead with verified email using their LinkedIn URL
// Returns best verified email found, or empty string if not found
func (s *SignalHireService) FindByLinkedIn(linkedInURL string) (verifiedEmail string, allEmails []SHEmail, err error) {
	if s.APIKey == "" {
		fmt.Printf("[MOCK SignalHire] Would look up LinkedIn: %s\n", linkedInURL)
		return "", nil, nil
	}

	reqBody := SHSearchRequest{
		Items: []SHContactItem{{LinkedIn: linkedInURL}},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", signalHireBaseURL+"/candidate/search", bytes.NewReader(bodyBytes))
	req.Header.Set("x-api-key", s.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("signalhire request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 402 {
		return "", nil, fmt.Errorf("signalhire: insufficient credits")
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", nil, fmt.Errorf("signalhire error %d: %s", resp.StatusCode, string(body))
	}

	var result SHSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", nil, fmt.Errorf("signalhire decode: %w", err)
	}

	if len(result.Results) == 0 || result.Results[0].Status == "not_found" {
		return "", nil, nil
	}

	candidate := result.Results[0].Candidate
	emails := candidate.Emails

	// Prefer verified emails
	for _, e := range emails {
		if e.Status == "verified" {
			return e.Email, emails, nil
		}
	}

	// Fall back to first email if none verified
	if len(emails) > 0 {
		return emails[0].Email, emails, nil
	}

	return "", nil, nil
}

// FindByName enriches using name + company (costs more credits, use sparingly)
func (s *SignalHireService) FindByName(fullName, company string) (verifiedEmail string, err error) {
	if s.APIKey == "" {
		fmt.Printf("[MOCK SignalHire] Would look up %s at %s\n", fullName, company)
		return "", nil
	}

	reqBody := SHSearchRequest{
		Items: []SHContactItem{{Name: fullName}},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", signalHireBaseURL+"/candidate/search", bytes.NewReader(bodyBytes))
	req.Header.Set("x-api-key", s.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("signalhire request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("signalhire error %d: %s", resp.StatusCode, string(body))
	}

	var result SHSearchResponse
	json.NewDecoder(resp.Body).Decode(&result)

	if len(result.Results) == 0 {
		return "", nil
	}

	for _, e := range result.Results[0].Candidate.Emails {
		if e.Status == "verified" {
			return e.Email, nil
		}
	}
	return "", nil
}
