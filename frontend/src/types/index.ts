export interface User {
  id: number
  email: string
  name: string
  role: 'admin' | 'sdr'
  initials: string
}

export interface Lead {
  id: number
  name: string
  title: string
  company: string
  email: string
  linkedin_url: string
  location: string
  industry: string
  company_size: number
  score: number
  tier: 'HOT' | 'WARM' | 'COLD'
  score_rationale: string
  score_breakdown: string // JSON: {headcount, ats, open_roles, growth, industry}
  top_pain: string
  suggested_hook: string
  open_roles: number
  tech_stack: string // JSON array
  company_news: string
  funding: string
  // Clay enrichment
  domain?: string
  company_description?: string
  founded?: string
  ownership_structure?: string
  price_relative_to_market?: string
  target_company_score?: number
  icp?: string
  customer_domains?: string
  customers?: string
  job_openings?: number
  clay_enriched?: boolean
  status: LeadStatus
  sourced_from: string
  assigned_sdr_id?: number
  assigned_sdr?: User
  emails?: OutreachEmail[]
  replies?: Reply[]
  created_at: string
  updated_at: string
}

export type LeadStatus =
  | 'new'
  | 'contacted'
  | 'replied'
  | 'interested'
  | 'demo_booked'
  | 'disqualified'
  | 'nurture'

export type LeadTier = 'HOT' | 'WARM' | 'COLD'

export interface OutreachEmail {
  id: number
  lead_id: number
  subject: string
  body: string
  status: 'draft' | 'approved' | 'sent' | 'opened' | 'clicked'
  sequence_num: number
  sent_at?: string
  opened_at?: string
  created_at: string
  lead?: Lead
}

export type ReplyClassification =
  | 'INTERESTED'
  | 'NOT_INTERESTED'
  | 'OBJECTION'
  | 'OOO'
  | 'WRONG_PERSON'
  | 'REQUEST_FOR_INFO'
  | 'UNSUBSCRIBE'

export interface Reply {
  id: number
  lead_id: number
  email_id?: number
  body: string
  classification: ReplyClassification
  confidence: number
  sentiment: 'positive' | 'negative' | 'neutral'
  key_insight: string
  suggested_action: string
  suggested_reply: string
  is_handled: boolean
  received_at: string
  lead: Lead
}

export interface Campaign {
  id: number
  name: string
  status: 'draft' | 'active' | 'paused' | 'completed'
  lead_count: number
  sent_count: number
  open_count: number
  reply_count: number
  booked_count: number
  created_by_id: number
  created_by: User
  created_at: string
}

export interface Booking {
  id: number
  lead_id: number
  sdr_user_id?: number
  meeting_time: string
  status: 'scheduled' | 'completed' | 'no_show' | 'cancelled'
  calendly_url: string
  hubspot_deal_id: string
  meeting_prep: string
  lead: Lead
  sdr_user?: User
  created_at: string
}

export interface FunnelStage {
  name: string
  count: number
  percentage: number
}

export interface AnalyticsMetrics {
  total_sent: number
  open_rate: number
  reply_rate: number
  booking_rate: number
  demos_booked: number
  hot_leads: number
  leads_sourced_today: number
  open_replies: number
}

export interface ScoreBreakdown {
  headcount: number
  ats: number
  open_roles: number
  growth: number
  industry: number
}
