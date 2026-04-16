package seed

import (
	"encoding/json"
	"log"
	"time"

	"github.com/northstarz/leadgen/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Run(db *gorm.DB) {
	// Only seed if no users exist
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Database already seeded, skipping")
		return
	}

	log.Println("🌱 Seeding database...")

	users := seedUsers(db)
	leads := seedLeads(db, users)
	seedEmails(db, leads)
	seedReplies(db, leads)
	seedCampaigns(db, users, leads)
	seedBookings(db, leads, users)

	log.Println("✅ Database seeded successfully")
}

func seedUsers(db *gorm.DB) []models.User {
	hash := func(pw string) string {
		b, _ := bcrypt.GenerateFromPassword([]byte(pw), 12)
		return string(b)
	}

	users := []models.User{
		{
			Email:    "admin@northstarz.ai",
			Password: hash("admin123"),
			Name:     "Avinash Sharma",
			Role:     "admin",
			Initials: "AS",
		},
		{
			Email:    "sdr@northstarz.ai",
			Password: hash("sdr123"),
			Name:     "Riya Kapoor",
			Role:     "sdr",
			Initials: "RK",
		},
		{
			Email:    "sdr2@northstarz.ai",
			Password: hash("sdr123"),
			Name:     "Karan Malhotra",
			Role:     "sdr",
			Initials: "KM",
		},
	}
	db.Create(&users)
	return users
}

func techJSON(stack []string) string {
	b, _ := json.Marshal(stack)
	return string(b)
}

func scoreJSON(headcount, ats, openRoles, growth, industry int) string {
	m := map[string]int{
		"headcount":  headcount,
		"ats":        ats,
		"open_roles": openRoles,
		"growth":     growth,
		"industry":   industry,
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func seedLeads(db *gorm.DB, users []models.User) []models.Lead {
	sdrID := users[1].ID
	sdrID2 := users[2].ID

	leads := []models.Lead{
		{
			Name:           "Priya Sharma",
			Title:          "CHRO",
			Company:        "Tata Consultancy Services",
			Email:          "priya.sharma@tcs.com",
			LinkedInURL:    "https://linkedin.com/in/priya-sharma-tcs",
			Location:       "Mumbai, India",
			Industry:       "Information Technology",
			CompanySize:    600000,
			Score:          88,
			Tier:           "HOT",
			ScoreRationale: "TCS is scaling GCC ops aggressively — 47 open roles in the last 30 days signals high interview volume. They use legacy ATS (iCIMS) with no AI layer. Priya directly controls the hiring budget.",
			ScoreBreakdown: scoreJSON(18, 20, 20, 15, 15),
			TopPain:        "Manual interview scheduling across 47 open roles",
			SuggestedHook:  "47 open roles at TCS right now — that's a lot of interviews for your team to manage manually. We helped Mahindra Logistics save 250+ recruiter hours. Worth 15 minutes?",
			OpenRoles:      47,
			TechStack:      techJSON([]string{"iCIMS", "SAP SuccessFactors", "LinkedIn Recruiter"}),
			CompanyNews:    "Expanded GCC operations Q1 2025 — added 3 new delivery centers",
			Funding:        "Public (NSE: TCS)",
			Status:         "new",
			SourcedFrom:    "phantombuster",
			AssignedSDRID:  &sdrID,
		},
		{
			Name:           "Rajesh Kumar",
			Title:          "CHRO",
			Company:        "HCL Technologies",
			Email:          "rajesh.kumar@hcltech.com",
			LinkedInURL:    "https://linkedin.com/in/rajesh-kumar-hcl",
			Location:       "Noida, India",
			Industry:       "Information Technology",
			CompanySize:    225000,
			Score:          91,
			Tier:           "HOT",
			ScoreRationale: "HCL is in aggressive hiring mode — 55 open roles, recent $200M GCC expansion. Using BambooHR (SMB-grade ATS) for enterprise scale is a clear mismatch. Rajesh was quoted in ET about 'hiring velocity challenges'.",
			ScoreBreakdown: scoreJSON(20, 18, 20, 18, 15),
			TopPain:        "BambooHR not scaling for enterprise hiring velocity",
			SuggestedHook:  "Saw your quote in ET about 'hiring velocity' — with 55 open roles and BambooHR, the bottleneck is probably interview throughput. We fixed this for Mahindra. Quick call?",
			OpenRoles:      55,
			TechStack:      techJSON([]string{"BambooHR", "Naukri RMS", "Keka HR"}),
			CompanyNews:    "$200M GCC expansion announced Feb 2025 — targeting 10,000 new hires",
			Funding:        "Public (NSE: HCLTECH)",
			Status:         "contacted",
			SourcedFrom:    "phantombuster",
			AssignedSDRID:  &sdrID,
		},
		{
			Name:           "Anita Desai",
			Title:          "Head of Talent Acquisition",
			Company:        "HDFC Bank",
			Email:          "anita.desai@hdfcbank.com",
			LinkedInURL:    "https://linkedin.com/in/anita-desai-hdfc",
			Location:       "Mumbai, India",
			Industry:       "Banking & Financial Services",
			CompanySize:    177000,
			Score:          85,
			Tier:           "HOT",
			ScoreRationale: "HDFC Bank hiring aggressively post-HDFC merger integration — 31 open roles in branch banking, tech, and risk. Anita recently posted on LinkedIn about 'interview experience as employer brand'. No AI in their TA stack.",
			ScoreBreakdown: scoreJSON(16, 19, 18, 17, 15),
			TopPain:        "Interview experience directly impacting employer brand at scale",
			SuggestedHook:  "You posted about interview experience as employer brand — we help banks like Kotak run 5x faster structured interviews with instant candidate feedback. Would love to show you what that looks like for HDFC.",
			OpenRoles:      31,
			TechStack:      techJSON([]string{"Zoho Recruit", "BambooHR", "Oracle HCM"}),
			CompanyNews:    "Post HDFC-HDFC Bank merger integration — 3 new business verticals added",
			Funding:        "Public (NSE: HDFCBANK)",
			Status:         "interested",
			SourcedFrom:    "signal_hire",
			AssignedSDRID:  &sdrID2,
		},
		{
			Name:           "Deepika Singh",
			Title:          "CHRO",
			Company:        "Bajaj Finserv",
			Email:          "deepika.singh@bajajfinserv.in",
			LinkedInURL:    "https://linkedin.com/in/deepika-singh-bajaj",
			Location:       "Pune, India",
			Industry:       "Financial Services",
			CompanySize:    40000,
			Score:          82,
			Tier:           "HOT",
			ScoreRationale: "Bajaj Finserv scaling collections and sales teams rapidly — 38 open roles, mostly high-volume frontline hiring. Deepika was promoted to CHRO 6 months ago and is modernizing TA. Currently on legacy Taleo.",
			ScoreBreakdown: scoreJSON(15, 18, 17, 17, 15),
			TopPain:        "High-volume frontline hiring with legacy Taleo — major bottleneck",
			SuggestedHook:  "38 open roles at Bajaj Finserv — mostly frontline? That's where AI interviews make the biggest dent. We helped IIFL Finance cut time-to-offer by 40%. Happy to share that case study?",
			OpenRoles:      38,
			TechStack:      techJSON([]string{"Oracle Taleo", "Darwinbox", "LinkedIn Recruiter"}),
			CompanyNews:    "Launched 'Bajaj Markets' super-app — hiring 2000+ customer-facing roles in FY25",
			Funding:        "Public (NSE: BAJAJFINSV)",
			Status:         "replied",
			SourcedFrom:    "phantombuster",
			AssignedSDRID:  &sdrID2,
		},
		{
			Name:           "Rahul Mehta",
			Title:          "VP HR",
			Company:        "Infosys",
			Email:          "rahul.mehta@infosys.com",
			LinkedInURL:    "https://linkedin.com/in/rahul-mehta-infosys",
			Location:       "Bengaluru, India",
			Industry:       "Information Technology",
			CompanySize:    343000,
			Score:          72,
			Tier:           "WARM",
			ScoreRationale: "Infosys has internal AI tools from InfyAI but 23 open roles still suggests interview bottlenecks. Rahul is VP-level, not CHRO — may need internal champion. Company growth rate slowing slightly.",
			ScoreBreakdown: scoreJSON(15, 12, 16, 12, 17),
			TopPain:        "Internal AI tools not solving interview scheduling at scale",
			SuggestedHook:  "Even with InfyAI, 23 open roles means your team is still spending hours on interview coordination. We integrate alongside existing tools. Happy to show a quick 10-minute demo?",
			OpenRoles:      23,
			TechStack:      techJSON([]string{"InfyAI (internal)", "SAP SuccessFactors", "Workday"}),
			CompanyNews:    "InfyAI internal platform launched — partial automation of TA workflows",
			Funding:        "Public (NSE: INFY)",
			Status:         "new",
			SourcedFrom:    "phantombuster",
			AssignedSDRID:  &sdrID,
		},
		{
			Name:           "Sanjay Gupta",
			Title:          "Director - Human Resources",
			Company:        "Cognizant Technology Solutions",
			Email:          "sanjay.gupta@cognizant.com",
			LinkedInURL:    "https://linkedin.com/in/sanjay-gupta-cognizant",
			Location:       "Chennai, India",
			Industry:       "Information Technology",
			CompanySize:    350000,
			Score:          74,
			Tier:           "WARM",
			ScoreRationale: "Cognizant is growing but facing attrition-driven backfills — 21 open roles. Sanjay is Director-level with direct TA ownership. They use Workday (has ATS module) but LinkedIn posts suggest manual interview scheduling still happening.",
			ScoreBreakdown: scoreJSON(14, 13, 15, 15, 17),
			TopPain:        "Attrition-driven backfill hiring overwhelming the TA team",
			SuggestedHook:  "21 open roles, mostly backfills — that's the most stressful kind of hiring. We help TA teams move 60% faster on backfill roles. Can I show you how in 15 minutes?",
			OpenRoles:      21,
			TechStack:      techJSON([]string{"Workday Recruit", "LinkedIn Recruiter", "HireVue"}),
			CompanyNews:    "Q4 attrition down to 17% — still above industry average, driving high backfill load",
			Funding:        "Public (NASDAQ: CTSH)",
			Status:         "new",
			SourcedFrom:    "signal_hire",
			AssignedSDRID:  &sdrID2,
		},
		{
			Name:           "Meena Iyer",
			Title:          "Head of Human Resources",
			Company:        "Axis Bank",
			Email:          "meena.iyer@axisbank.com",
			LinkedInURL:    "https://linkedin.com/in/meena-iyer-axis",
			Location:       "Mumbai, India",
			Industry:       "Banking & Financial Services",
			CompanySize:    85000,
			Score:          68,
			Tier:           "WARM",
			ScoreRationale: "Axis Bank mid-scale hiring — 14 open roles in tech and retail banking. Meena controls HR budget but reports to CHRO. Current ATS is adequate but no AI interview layer. Medium urgency.",
			ScoreBreakdown: scoreJSON(12, 14, 13, 15, 14),
			TopPain:        "No structured interview process across retail banking branches",
			SuggestedHook:  "Axis Bank's branch hiring must be incredibly high-volume with 14 open roles right now. We helped Yes Bank standardize interviews across 500+ branches. Worth exploring?",
			OpenRoles:      14,
			TechStack:      techJSON([]string{"Taleo", "PeopleStrong", "LinkedIn Recruiter"}),
			CompanyNews:    "Digital banking push — 200 new tech roles planned for FY25",
			Funding:        "Public (NSE: AXISBANK)",
			Status:         "new",
			SourcedFrom:    "phantombuster",
			AssignedSDRID:  &sdrID,
		},
		{
			Name:           "Vikram Nair",
			Title:          "Talent Acquisition Director",
			Company:        "Wipro Limited",
			Email:          "vikram.nair@wipro.com",
			LinkedInURL:    "https://linkedin.com/in/vikram-nair-wipro",
			Location:       "Bengaluru, India",
			Industry:       "Information Technology",
			CompanySize:    258000,
			Score:          65,
			Tier:           "WARM",
			ScoreRationale: "Wipro has strong internal tools and Vikram is Director-level (not CHRO). 18 open roles is moderate. Company went through layoffs last quarter — hiring budget sensitivity possible.",
			ScoreBreakdown: scoreJSON(12, 11, 14, 13, 15),
			TopPain:        "Post-restructuring hiring with tighter budgets and high scrutiny",
			SuggestedHook:  "Post-restructuring, every hire at Wipro gets extra scrutiny — structured AI interviews give you an auditable, bias-free record. Quick to show, quick to deploy. Interested?",
			OpenRoles:      18,
			TechStack:      techJSON([]string{"Cornerstone OnDemand", "SAP SuccessFactors", "Harver"}),
			CompanyNews:    "Completed 2000-person workforce restructuring — now in selective re-hiring mode",
			Funding:        "Public (NSE: WIPRO)",
			Status:         "new",
			SourcedFrom:    "signal_hire",
			AssignedSDRID:  &sdrID,
		},
		{
			Name:           "Sunita Patel",
			Title:          "HR Director",
			Company:        "ICICI Bank",
			Email:          "sunita.patel@icicibank.com",
			LinkedInURL:    "https://linkedin.com/in/sunita-patel-icici",
			Location:       "Mumbai, India",
			Industry:       "Banking & Financial Services",
			CompanySize:    150000,
			Score:          42,
			Tier:           "COLD",
			ScoreRationale: "ICICI Bank has robust internal HR tech (recently invested in Darwinbox). Only 8 open roles — low urgency. Sunita is Director-level, not decision-maker for new tools. Re-evaluate in 6 months.",
			ScoreBreakdown: scoreJSON(8, 6, 8, 10, 10),
			TopPain:        "Low urgency — internal Darwinbox investment recently made",
			SuggestedHook:  "ICICI recently invested in Darwinbox — we complement rather than replace it by adding AI interview layer on top. Happy to share a one-pager?",
			OpenRoles:      8,
			TechStack:      techJSON([]string{"Darwinbox", "Workday", "LinkedIn Recruiter"}),
			CompanyNews:    "Completed Darwinbox enterprise rollout Q4 2024",
			Funding:        "Public (NSE: ICICIBANK)",
			Status:         "nurture",
			SourcedFrom:    "phantombuster",
			AssignedSDRID:  &sdrID2,
		},
		{
			Name:           "Arun Krishnan",
			Title:          "VP - Talent Acquisition",
			Company:        "Tech Mahindra",
			Email:          "arun.krishnan@techmahindra.com",
			LinkedInURL:    "https://linkedin.com/in/arun-krishnan-techmahindra",
			Location:       "Pune, India",
			Industry:       "Information Technology",
			CompanySize:    163000,
			Score:          38,
			Tier:           "COLD",
			ScoreRationale: "Tech Mahindra in hiring freeze post-restructuring — only 5 open roles. Arun's LinkedIn shows no activity in 3 months. Budget freeze likely. Move to nurture.",
			ScoreBreakdown: scoreJSON(6, 7, 6, 8, 11),
			TopPain:        "Hiring freeze — not actively recruiting",
			SuggestedHook:  "Tech Mahindra will need to ramp hiring when the freeze lifts — would you like early access to our platform now so you're ready when the time comes?",
			OpenRoles:      5,
			TechStack:      techJSON([]string{"iCIMS", "SAP SuccessFactors"}),
			CompanyNews:    "Workforce restructuring completed — hiring freeze in effect Q1 2025",
			Funding:        "Public (NSE: TECHM)",
			Status:         "disqualified",
			SourcedFrom:    "manual",
			AssignedSDRID:  nil,
		},
	}

	db.Create(&leads)
	return leads
}

func seedEmails(db *gorm.DB, leads []models.Lead) {
	now := time.Now()
	sent := now.Add(-48 * time.Hour)
	opened := now.Add(-36 * time.Hour)

	emails := []models.OutreachEmail{
		{
			LeadID:      leads[0].ID, // Priya Sharma - TCS
			Subject:     "47 open roles at TCS — quick Q",
			Body:        "Hi Priya,\n\nNoticed TCS is scaling fast — 47 open roles in the last 30 days. That's a lot of interviews for your team to manage manually.\n\nAt Northstarz.ai, we helped Mahindra Logistics save 250+ recruiter hours using AI-powered interviews. Our system handles scheduling, conducting, and shortlisting automatically.\n\nWorth 15 minutes to see if we can help?\n\nAvinash | Northstarz.ai",
			Status:      "sent",
			SequenceNum: 1,
			SentAt:      &sent,
			OpenedAt:    &opened,
		},
		{
			LeadID:      leads[1].ID, // Rajesh Kumar - HCL
			Subject:     "HCL's 55 open roles + BambooHR — there's a better way",
			Body:        "Hi Rajesh,\n\nSaw your quote in ET about hiring velocity challenges. With 55 open roles and BambooHR, the bottleneck is likely interview throughput — not sourcing.\n\nWe built an AI interview layer that integrates with your existing stack and cuts time-to-shortlist by 60%.\n\nMahindra Logistics cut 250+ recruiter hours/month. Happy to share that case study?\n\nAvinash | Northstarz.ai",
			Status:      "opened",
			SequenceNum: 1,
			SentAt:      &sent,
			OpenedAt:    &opened,
		},
		{
			LeadID:      leads[2].ID, // Anita Desai - HDFC
			Subject:     "Interview experience as employer brand — HDFC Bank",
			Body:        "Hi Anita,\n\nLoved your LinkedIn post on interview experience as employer brand. We're solving exactly that — AI-powered structured interviews that give every candidate a consistent, high-quality experience.\n\nKotak Mahindra Bank runs 5x faster interviews with instant feedback to candidates. HDFC Bank would see similar results.\n\nWould love to show you a 10-minute demo — this week?\n\nAvinash | Northstarz.ai",
			Status:      "approved",
			SequenceNum: 1,
		},
	}
	db.Create(&emails)
}

func seedReplies(db *gorm.DB, leads []models.Lead) {
	t1 := time.Now().Add(-2 * time.Hour)
	t2 := time.Now().Add(-5 * time.Hour)
	t3 := time.Now().Add(-1 * time.Hour)
	t4 := time.Now().Add(-8 * time.Hour)
	t5 := time.Now().Add(-30 * time.Minute)

	replies := []models.Reply{
		{
			LeadID:          leads[2].ID, // Anita Desai - INTERESTED
			Body:            "Hi Avinash,\n\nYes, this is interesting — what's your pricing for 100 interviews a month? We're also curious how the AI handles domain-specific technical questions for our risk and tech roles.\n\nLet me know and we can set up a call.\n\nAnita",
			Classification:  "INTERESTED",
			Confidence:      0.94,
			Sentiment:       "positive",
			KeyInsight:      "Asked about pricing for 100 interviews/month and has domain-specific technical question requirement",
			SuggestedAction: "Book demo within 1 hour — respond with pricing deck and schedule Calendly",
			SuggestedReply:  "Hi Anita,\n\nGreat to hear! For 100 interviews/month, you'd be on our Growth plan at ₹45,000/month — that includes unlimited AI interviews, custom question banks, and instant candidate reports.\n\nOn domain-specific questions — yes, we train custom question banks per role. Your risk and tech roles would have separate validated question sets.\n\nCan we do a 20-minute demo this week? Here's my Calendly: https://calendly.com/avinash-northstarz\n\nAvinash",
			IsHandled:       false,
			ReceivedAt:      t1,
		},
		{
			LeadID:          leads[3].ID, // Deepika Singh - OBJECTION
			Body:            "Hi,\n\nThanks for reaching out. We already evaluated a couple of AI interview tools last year and the feedback from candidates was not great. How is Northstarz different?\n\nDeepu",
			Classification:  "OBJECTION",
			Confidence:      0.89,
			Sentiment:       "neutral",
			KeyInsight:      "Previous bad experience with AI interview tools — candidate feedback was negative",
			SuggestedAction: "Address candidate experience objection with social proof and specific differentiator — respond within 4 hours",
			SuggestedReply:  "Hi Deepika,\n\nFair concern — most AI interview tools feel robotic and candidates hate them. That's actually why we built Northstarz differently.\n\nOur interviews are conversational, not Q&A forms. Candidate NPS at Mahindra Logistics went UP 23 points after switching to us. I'd love to show you a live candidate walkthrough — takes 5 minutes.\n\nAvinash",
			IsHandled:       false,
			ReceivedAt:      t2,
		},
		{
			LeadID:          leads[1].ID, // Rajesh Kumar - OOO
			Body:            "Thank you for your email. I am currently out of office until April 7th, 2026 attending the NASSCOM HR Summit. I will respond to your email upon my return.\n\nFor urgent matters, please contact my team at hr-team@hcltech.com\n\nRajesh Kumar\nCHRO, HCL Technologies",
			Classification:  "OOO",
			Confidence:      0.98,
			Sentiment:       "neutral",
			KeyInsight:      "Out of office until April 7th, 2026 — at NASSCOM HR Summit",
			SuggestedAction: "Resume Instantly sequence after April 9th, 2026 (return date + 2 days)",
			SuggestedReply:  "Hi Rajesh,\n\nThanks — I'll follow up on April 9th when you're back. Hope NASSCOM is going well!\n\nAvinash",
			IsHandled:       true,
			ReceivedAt:      t3,
		},
		{
			LeadID:          leads[4].ID, // Rahul Mehta - REQUEST_FOR_INFO
			Body:            "Hi Avinash,\n\nInteresting product. Can you send over a one-pager or case study? We'd like to understand the integration effort with SAP SuccessFactors before committing to a demo.\n\nRahul",
			Classification:  "REQUEST_FOR_INFO",
			Confidence:      0.91,
			Sentiment:       "positive",
			KeyInsight:      "Wants case study and SAP SuccessFactors integration details before agreeing to demo",
			SuggestedAction: "Send SAP SuccessFactors integration one-pager + Mahindra case study immediately",
			SuggestedReply:  "Hi Rahul,\n\nAbsolutely — attaching our SAP SuccessFactors integration guide (2-page, no IT effort needed — it's a plug-in) and the Mahindra Logistics case study.\n\nTL;DR: 250+ hours saved/month, 60% faster shortlisting, zero change to existing SuccessFactors workflow.\n\nHappy to walk you through it live if that's easier?\n\nAvinash",
			IsHandled:       false,
			ReceivedAt:      t4,
		},
		{
			LeadID:          leads[5].ID, // Sanjay Gupta - NOT_INTERESTED
			Body:            "Hi,\n\nThanks for reaching out but we're not looking to change our current setup at this time. Our Workday implementation is still being optimized and we want to stabilize before evaluating new tools.\n\nSanjay",
			Classification:  "NOT_INTERESTED",
			Confidence:      0.87,
			Sentiment:       "negative",
			KeyInsight:      "Mid-Workday optimization — not ready to evaluate new tools right now",
			SuggestedAction: "Pause sequence, add to 6-month re-engagement list, log reason in HubSpot",
			SuggestedReply:  "Hi Sanjay,\n\nCompletely understood — Workday optimization takes priority. I'll circle back in Q3 when things have stabilized.\n\nMeanwhile, if you ever want to see how we layer onto Workday without disrupting your setup, happy to share a quick overview.\n\nAvinash",
			IsHandled:       true,
			ReceivedAt:      t5,
		},
	}
	db.Create(&replies)
}

func seedCampaigns(db *gorm.DB, users []models.User, leads []models.Lead) {
	adminID := users[0].ID
	campaigns := []models.Campaign{
		{
			Name:        "IT CHROs — April 2025 Wave 1",
			Status:      "active",
			LeadCount:   6,
			SentCount:   4,
			OpenCount:   3,
			ReplyCount:  2,
			BookedCount: 1,
			CreatedByID: adminID,
		},
		{
			Name:        "BFSI HR Leaders — Q1 2025",
			Status:      "active",
			LeadCount:   4,
			SentCount:   3,
			OpenCount:   2,
			ReplyCount:  1,
			BookedCount: 1,
			CreatedByID: adminID,
		},
		{
			Name:        "Mid-Market IT — Cold Outreach",
			Status:      "draft",
			LeadCount:   12,
			SentCount:   0,
			OpenCount:   0,
			ReplyCount:  0,
			BookedCount: 0,
			CreatedByID: adminID,
		},
	}
	db.Create(&campaigns)

	// Link some leads to campaign 1
	for i := 0; i < 4; i++ {
		cl := models.CampaignLead{
			CampaignID: campaigns[0].ID,
			LeadID:     leads[i].ID,
			Status:     "sent",
		}
		db.Create(&cl)
	}
}

func seedBookings(db *gorm.DB, leads []models.Lead, users []models.User) {
	sdrID := users[1].ID
	sdrID2 := users[2].ID

	t1 := time.Now().Add(24 * time.Hour)
	t2 := time.Now().Add(48 * time.Hour)
	t3 := time.Now().Add(-24 * time.Hour)

	bookings := []models.Booking{
		{
			LeadID:        leads[2].ID, // Anita Desai - HDFC
			SDRUserID:     &sdrID2,
			MeetingTime:   t1,
			Status:        "scheduled",
			CalendlyURL:   "https://calendly.com/avinash-northstarz/demo-hdfc",
			HubSpotDealID: "DEAL-2847",
			MeetingPrep:   "Anita's key interest: interview experience as employer brand. Pain: 31 open roles, no AI in stack. Proof point to use: Kotak Mahindra case study. Decision maker: Yes (Head of TA). Budget Q: Pricing for 100 interviews/month.",
		},
		{
			LeadID:        leads[3].ID, // Deepika Singh - Bajaj Finserv
			SDRUserID:     &sdrID,
			MeetingTime:   t2,
			Status:        "scheduled",
			CalendlyURL:   "https://calendly.com/avinash-northstarz/demo-bajaj",
			HubSpotDealID: "DEAL-2851",
			MeetingPrep:   "Deepika's concern: previous bad AI interview tool experience. Address: show live candidate walkthrough first. Pain: 38 open roles, frontline hiring at scale. Proof point: IIFL Finance case study. Note: New CHRO — eager to make her mark with modern tools.",
		},
		{
			LeadID:        leads[0].ID, // Priya Sharma - TCS
			SDRUserID:     &sdrID,
			MeetingTime:   t3,
			Status:        "completed",
			CalendlyURL:   "https://calendly.com/avinash-northstarz/demo-tcs",
			HubSpotDealID: "DEAL-2839",
			MeetingPrep:   "TCS demo completed. Priya loved the bulk interview feature. Sent proposal for 500 interviews/month enterprise plan. Follow up: waiting on internal procurement approval.",
		},
	}
	db.Create(&bookings)
}
