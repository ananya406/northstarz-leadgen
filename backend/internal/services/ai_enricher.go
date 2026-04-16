package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/northstarz/leadgen/internal/models"
	"gorm.io/gorm"
)

// AIEnricherService fills company enrichment fields using Claude.
// Covers: domain, company_description, founded, icp, target_company_score, ownership_structure.
// Runs in background after lead is saved — Clay covers work email, phone, funding, job openings.
type AIEnricherService struct {
	client *anthropic.Client
	scorer *AIScorerService // shares rate limiter
}

func NewAIEnricherService(scorer *AIScorerService) *AIEnricherService {
	return &AIEnricherService{
		client: scorer.client,
		scorer: scorer,
	}
}

type EnrichedCompany struct {
	Domain              string  `json:"domain"`
	CompanyDescription  string  `json:"company_description"`
	Founded             string  `json:"founded"`
	OwnershipStructure  string  `json:"ownership_structure"`
	ICP                 string  `json:"icp"`
	TargetCompanyScore  float64 `json:"target_company_score"`
	PriceRelativeToMkt  string  `json:"price_relative_to_market"`
}

// Enrich calls Claude to infer company enrichment fields from name, industry, size, location.
func (s *AIEnricherService) Enrich(lead *models.Lead) (*EnrichedCompany, error) {
	// Share scorer's rate limiter
	s.scorer.sem <- struct{}{}
	defer func() { <-s.scorer.sem }()

	s.scorer.mu.Lock()
	wait := time.Until(s.scorer.lastReq.Add(minInterval))
	s.scorer.mu.Unlock()
	if wait > 0 {
		time.Sleep(wait)
	}
	s.scorer.mu.Lock()
	s.scorer.lastReq = time.Now()
	s.scorer.mu.Unlock()

	prompt := fmt.Sprintf(`You are a company research AI. Given a company name and context, infer the following fields.
Return ONLY valid JSON — no markdown, no explanation.

Company: %s
Industry: %s
Size: %d employees
Location: %s
Person Title: %s

ICP (Ideal Customer Profile for Northstarz.ai — an AI interview automation tool for Indian HR teams):
- ICP = "Yes" if: India-based, 50-2000 employees, HR/People function exists, title is HR Director/VP/CHRO/Head HR
- ICP = "No" otherwise

Target Company Score (0-100): How good a fit is this company for an AI interview tool?
- 80-100: Large Indian company, 200-2000 employees, active hiring (manufacturing, IT, BFSI, logistics)
- 60-79: Mid-size Indian company, clear HR function
- 40-59: Small or non-India company
- 0-39: Poor fit

Price Relative To Market: "Budget", "Mid-market", or "Premium" — based on company size and industry.

Domain: the company website domain (e.g. "infosys.com"). Infer from company name. If truly unknown use "".

Return this exact JSON:
{
  "domain": "<company domain or empty string>",
  "company_description": "<1-2 sentence description of what this company does>",
  "founded": "<founding year or empty string if unknown>",
  "ownership_structure": "<Public, Private, or Startup>",
  "icp": "<Yes or No>",
  "target_company_score": <number 0-100>,
  "price_relative_to_market": "<Budget, Mid-market, or Premium>"
}`,
		lead.Company, lead.Industry, lead.CompanySize, lead.Location, lead.Title,
	)

	msg, err := s.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5,
		MaxTokens: 512,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude enrichment API: %w", err)
	}

	raw := ""
	for _, block := range msg.Content {
		if block.Type == "text" {
			raw = block.Text
			break
		}
	}

	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) > 2 {
			raw = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	var result EnrichedCompany
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		log.Printf("[AIEnricher] JSON parse error for %s: %v\nRaw: %s", lead.Company, err, raw)
		return nil, fmt.Errorf("json parse: %w", err)
	}

	return &result, nil
}

// EnrichAndSave enriches a lead and saves the results to the DB.
func (s *AIEnricherService) EnrichAndSave(db *gorm.DB, lead *models.Lead) error {
	result, err := s.Enrich(lead)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{
		"domain":                  result.Domain,
		"company_description":     result.CompanyDescription,
		"founded":                 result.Founded,
		"ownership_structure":     result.OwnershipStructure,
		"icp":                     result.ICP,
		"target_company_score":    result.TargetCompanyScore,
		"price_relative_to_market": result.PriceRelativeToMkt,
	}

	db.Model(&models.Lead{}).Where("id = ?", lead.ID).Updates(updates)
	log.Printf("[AIEnricher] %s @ %s → icp=%s score=%.0f domain=%s",
		lead.Name, lead.Company, result.ICP, result.TargetCompanyScore, result.Domain)
	return nil
}
