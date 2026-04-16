package config

import "os"

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	Port       string

	// Integration keys
	PhantombusterAPIKey    string
	SignalHireAPIKey       string
	ClayWebhookURL         string
	InstantlyAPIKey        string
	InstantlyCampaignID    string
	HubSpotAPIKey          string
	CalendlyWebhookSecret  string
	CalendlyToken          string
	CalendlyURL            string
	SlackWebhookURL        string
	AnthropicAPIKey        string
	ResendAPIKey           string
}

func Load() *Config {
	return &Config{
		DBHost:     env("DB_HOST", "localhost"),
		DBPort:     env("DB_PORT", "5432"),
		DBUser:     env("DB_USER", "northstarz"),
		DBPassword: env("DB_PASSWORD", "northstarz_secret"),
		DBName:     env("DB_NAME", "northstarz"),
		JWTSecret:  env("JWT_SECRET", "dev-secret-change-in-production"),
		Port:       env("PORT", "8080"),

		PhantombusterAPIKey:   os.Getenv("PHANTOMBUSTER_API_KEY"),
		SignalHireAPIKey:      os.Getenv("SIGNAL_HIRE_API_KEY"),
		ClayWebhookURL:        os.Getenv("CLAY_WEBHOOK_URL"),
		InstantlyAPIKey:       os.Getenv("INSTANTLY_API_KEY"),
		InstantlyCampaignID:   env("INSTANTLY_CAMPAIGN_ID", ""),
		HubSpotAPIKey:         os.Getenv("HUBSPOT_API_KEY"),
		CalendlyWebhookSecret: os.Getenv("CALENDLY_WEBHOOK_SECRET"),
		CalendlyToken:         os.Getenv("CALENDLY_TOKEN"),
		CalendlyURL:           env("CALENDLY_URL", "https://calendly.com/avinash-northstarz"),
		SlackWebhookURL:       os.Getenv("SLACK_WEBHOOK_URL"),
		AnthropicAPIKey:       os.Getenv("ANTHROPIC_API_KEY"),
		ResendAPIKey:          os.Getenv("RESEND_API_KEY"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
