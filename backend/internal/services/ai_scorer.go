package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/northstarz/leadgen/internal/models"
)

type AIScorerService struct {
	client  *anthropic.Client
	sem     chan struct{} // limits concurrent API calls
	mu      sync.Mutex
	lastReq time.Time
}

// rate limit: 5 req/min = 1 every 13s to be safe
const minInterval = 13 * time.Second

func NewAIScorerService(apiKey string) *AIScorerService {
	client := anthropic.NewClient() // reads ANTHROPIC_API_KEY from env
	return &AIScorerService{
		client: &client,
		sem:    make(chan struct{}, 1), // one at a time
	}
}

type ScoredLead struct {
	Score          int    `json:"score"`
	Tier           string `json:"tier"`
	ScoreRationale string `json:"score_rationale"`
	ScoreBreakdown string `json:"score_breakdown"`
	TopPain        string `json:"top_pain"`
	SuggestedHook  string `json:"suggested_hook"`
	EmailSubject   string `json:"email_subject"`
	EmailBody      string `json:"email_body"`
}

func (s *AIScorerService) ScoreAndDraft(lead *models.Lead) (*ScoredLead, error) {
	// Rate limit: acquire semaphore, then wait if needed
	s.sem <- struct{}{}
	defer func() { <-s.sem }()

	s.mu.Lock()
	wait := time.Until(s.lastReq.Add(minInterval))
	s.mu.Unlock()
	if wait > 0 {
		time.Sleep(wait)
	}
	s.mu.Lock()
	s.lastReq = time.Now()
	s.mu.Unlock()

	// Build enrichment context from Clay data if available
	enrichmentCtx := ""
	if lead.OpenRoles > 0 || lead.TechStack != "" || lead.CompanyNews != "" {
		enrichmentCtx = fmt.Sprintf(`
Clay Enrichment Data:
- Open roles: %d
- Tech stack: %s
- Recent news: %s
- Funding: %s
`, lead.OpenRoles, lead.TechStack, lead.CompanyNews, lead.Funding)
	}

	prompt := fmt.Sprintf(`You are a B2B sales AI for Northstarz.ai, which sells AI-powered interview automation to HR teams in India.

Score this lead and write a cold email. Return ONLY valid JSON, no markdown.

Lead:
- Name: %s
- Title: %s
- Company: %s
- Industry: %s
- Company Size: %d employees
- Location: %s
%s
Scoring criteria (0-100):
- Title seniority: CHRO/CPO/Chief HR = +35, VP HR/Head of HR = +25, HR Director = +20, HR Manager = +10
- Company size: 100-1000 = +25, 50-100 = +15, 1000+ = +20, <50 = +5, unknown = +12
- Industry fit: Tech/SaaS/Startup = +20, Manufacturing/Logistics = +15, Finance/BFSI = +15, Other = +10
- Location: India = +10, Global = +5
- Penalty: -20 if title has "Recruiter" or "Coordinator"
- Bonus: +5 if open_roles > 20 (actively hiring = more interviews to manage)

Return this exact JSON:
{
  "score": <number 0-100>,
  "tier": "<HOT if score>=75, WARM if score>=55, else COLD>",
  "score_rationale": "<2 sentence explanation>",
  "score_breakdown": "{\"title_seniority\": <0-35>, \"company_size\": <0-25>, \"industry_fit\": <0-20>, \"location\": <0-10>}",
  "top_pain": "<#1 HR pain specific to their industry/size — use enrichment data if available>",
  "suggested_hook": "<one punchy opening line referencing their role, company, or open roles count>",
  "email_subject": "<subject under 8 words>",
  "email_body": "<3 paragraph email. Para1: specific hook using their role/company/open roles. Para2: Northstarz.ai value — AI interviews, saves 10+ hrs/hire. Para3: soft CTA for 15 min. Sign: Avinash | Northstarz.ai>"
}`,
		lead.Name, lead.Title, lead.Company, lead.Industry, lead.CompanySize, lead.Location, enrichmentCtx,
	)

	msg, err := s.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5,
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude API: %w", err)
	}

	raw := ""
	for _, block := range msg.Content {
		if block.Type == "text" {
			raw = block.Text
			break
		}
	}

	// Strip markdown code fences if present
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) > 2 {
			raw = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	var result ScoredLead
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		log.Printf("[AIScorer] JSON parse error for %s: %v\nRaw: %s", lead.Name, err, raw)
		return nil, fmt.Errorf("json parse: %w", err)
	}

	return &result, nil
}
