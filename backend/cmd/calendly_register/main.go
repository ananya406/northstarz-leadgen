package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// token, userURI, and tunnelURL are read from env vars set by start.ps1
// CALENDLY_TOKEN, CALENDLY_USER_URI, TUNNEL_URL
var (
	token     = os.Getenv("CALENDLY_TOKEN")
	userURI   = os.Getenv("CALENDLY_USER_URI")
	tunnelURL = os.Getenv("TUNNEL_URL")
)

func main() {
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	// Step 1: get user info to find org URI
	req, _ := http.NewRequest("GET", "https://api.calendly.com/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("users/me error: %v\n", err)
		os.Exit(1)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("users/me status %d: %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	var me struct {
		Resource struct {
			URI                 string `json:"uri"`
			CurrentOrganization string `json:"current_organization"`
		} `json:"resource"`
	}
	json.Unmarshal(body, &me)
	fmt.Printf("User URI: %s\n", me.Resource.URI)
	fmt.Printf("Org URI:  %s\n", me.Resource.CurrentOrganization)

	orgURI := me.Resource.CurrentOrganization
	if orgURI == "" {
		fmt.Println("ERROR: could not get org URI")
		os.Exit(1)
	}

	// Step 2: register webhook
	payload := map[string]interface{}{
		"url":          tunnelURL + "/webhooks/calendly",
		"events":       []string{"invitee.created", "invitee.canceled"},
		"organization": orgURI,
		"user":         userURI,
		"scope":        "user",
	}
	payloadBytes, _ := json.Marshal(payload)

	req2, _ := http.NewRequest("POST", "https://api.calendly.com/webhook_subscriptions", bytes.NewReader(payloadBytes))
	req2.Header.Set("Authorization", "Bearer "+token)
	req2.Header.Set("Content-Type", "application/json")

	resp2, err := client.Do(req2)
	if err != nil {
		fmt.Printf("webhook register error: %v\n", err)
		os.Exit(1)
	}
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()

	if resp2.StatusCode == 201 || resp2.StatusCode == 200 {
		fmt.Printf("Webhook registered → %s/webhooks/calendly\n", tunnelURL)
	} else {
		fmt.Printf("Status: %d — Response: %s\n", resp2.StatusCode, string(body2))
	}
}
