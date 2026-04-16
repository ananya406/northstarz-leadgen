package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const phantombusterBaseURL = "https://api.phantombuster.com/api/v2"

type PhantombusterService struct {
	APIKey     string
	httpClient *http.Client
}

func NewPhantombusterService(apiKey string) *PhantombusterService {
	return &PhantombusterService{
		APIKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// doWithRetry executes a request and retries on 503/429 with exponential backoff.
func (s *PhantombusterService) doWithRetry(req *http.Request, bodyBytes []byte) (*http.Response, error) {
	const maxRetries = 4
	backoff := 2 * time.Second
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff)
			backoff *= 2
			// Rebuild the request body for each retry (reader is consumed after first use)
			if bodyBytes != nil {
				req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}
		}
		resp, err := s.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusBadGateway && resp.StatusCode != http.StatusServiceUnavailable && resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}
		resp.Body.Close()
		lastErr = fmt.Errorf("phantombuster returned %d", resp.StatusCode)
	}
	return nil, fmt.Errorf("phantombuster: all %d retries failed: %w", maxRetries, lastErr)
}

type PBAgent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PBAgentsResponse struct {
	Agents []PBAgent `json:"agents"`
}

// ListAgents returns all configured Phantombuster agents
func (s *PhantombusterService) ListAgents() ([]PBAgent, error) {
	if s.APIKey == "" {
		return nil, fmt.Errorf("Phantombuster API key not set")
	}

	req, _ := http.NewRequest("GET", phantombusterBaseURL+"/agents/fetch-all", nil)
	req.Header.Set("X-Phantombuster-Key", s.APIKey)

	resp, err := s.doWithRetry(req, nil)
	if err != nil {
		return nil, fmt.Errorf("phantombuster list agents: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("phantombuster error %d: %s", resp.StatusCode, string(body))
	}

	var result PBAgentsResponse
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Agents, nil
}

type PBLaunchArgs struct {
	// LinkedIn Sales Navigator search URL or filters
	Argument map[string]interface{} `json:"argument"`
}

// LaunchAgent triggers a Phantombuster agent (e.g. LinkedIn Sales Navigator Scraper)
// agentID: from ListAgents() or your Phantombuster dashboard
// argument: the agent-specific configuration (search URL, filters, etc.)
func (s *PhantombusterService) LaunchAgent(agentID string, argument map[string]interface{}) error {
	if s.APIKey == "" {
		fmt.Printf("[MOCK Phantombuster] Would launch agent %s\n", agentID)
		return nil
	}

	body := map[string]interface{}{
		"id":       agentID,
		"argument": argument,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", phantombusterBaseURL+"/agents/launch", bytes.NewReader(bodyBytes))
	req.Header.Set("X-Phantombuster-Key", s.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.doWithRetry(req, bodyBytes)
	if err != nil {
		return fmt.Errorf("phantombuster launch agent: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("phantombuster launch error %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// GetContainerResult fetches the result of a specific Phantombuster run by containerId.
// containerId is returned by LaunchAgent. This is the correct v2 API endpoint.
func (s *PhantombusterService) GetContainerResult(containerID string) ([]map[string]interface{}, error) {
	if s.APIKey == "" {
		fmt.Printf("[MOCK Phantombuster] Would fetch result for container %s\n", containerID)
		return nil, nil
	}

	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/containers/fetch-result-object?id=%s", phantombusterBaseURL, containerID), nil)
	req.Header.Set("X-Phantombuster-Key", s.APIKey)

	resp, err := s.doWithRetry(req, nil)
	if err != nil {
		return nil, fmt.Errorf("phantombuster fetch container result: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("phantombuster container result error %d: %s", resp.StatusCode, string(body))
	}

	// containers/fetch-result-object returns the result array directly
	var profiles []map[string]interface{}
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &profiles); err != nil {
		// Some agents wrap it — try unwrapping
		var wrapped struct {
			ResultObject []map[string]interface{} `json:"resultObject"`
		}
		if err2 := json.Unmarshal(body, &wrapped); err2 == nil {
			return wrapped.ResultObject, nil
		}
		return nil, fmt.Errorf("phantombuster parse result: %w", err)
	}
	return profiles, nil
}

// DefaultICPArgument returns the standard ICP search config for daily sourcing
// Paste your LinkedIn Sales Navigator search URL here once you have the agent set up
func DefaultICPArgument(searchURL string) map[string]interface{} {
	return map[string]interface{}{
		"searchUrl":   searchURL,
		"numberOfProfilesToScrape": 100,
		"sessionCookie": "", // set via Phantombuster agent config, not here
	}
}
