import api from './client'
import type { Lead, OutreachEmail, Reply, Campaign, Booking } from '../types'

// ─── Auth ────────────────────────────────────────────────────────────────────
export const authApi = {
  login: (email: string, password: string) =>
    api.post<{ token: string; user: import('../types').User }>('/auth/login', { email, password }),

  me: () => api.get<import('../types').User>('/auth/me'),
}

// ─── Leads ───────────────────────────────────────────────────────────────────
export const leadsApi = {
  list: (params?: {
    tier?: string
    status?: string
    search?: string
    page?: number
    limit?: number
  }) => api.get<{ leads: Lead[]; total: number; page: number; limit: number }>('/leads', { params }),

  get: (id: number) => api.get<Lead>(`/leads/${id}`),

  update: (id: number, data: Partial<Lead>) => api.patch<Lead>(`/leads/${id}`, data),

  bulk: (ids: number[], action: string) =>
    api.post<{ success: boolean; count: number }>('/leads/bulk', { ids, action }),

  stats: () =>
    api.get<{
      total: number
      hot: number
      warm: number
      cold: number
      new: number
      interested: number
      booked: number
      sourced_today: number
    }>('/leads/stats'),

  reviewQueue: () =>
    api.get<{ leads: Lead[]; count: number }>('/leads/review-queue'),

  batches: () =>
    api.get<{ batches: Array<{ sourced_date: string; total: number; new: number; hot: number; warm: number }> }>('/leads/batches'),

  addTestLead: (email: string, name: string, company: string) =>
    api.post<{ message: string; lead_id: number; email: string }>('/leads/test-lead', { email, name, company }),

  sendCalendlyLink: (leadId: number, data?: { email?: string; calendly_url?: string }) =>
    api.post<{ success: boolean; sent_to: string; resend_id: string; calendly_url: string; message: string }>(
      `/leads/${leadId}/send-calendly`,
      data ?? {}
    ),

  importCSV: (file: File) => {
    const form = new FormData()
    form.append('file', file)
    return api.post<{
      summary: string
      updated: number
      not_found: number
      skipped: number
      rows: Array<{ row: number; lead_id: number; name: string; company: string; action: string }>
    }>('/leads/import-csv', form, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}

// ─── Emails ──────────────────────────────────────────────────────────────────
export const emailsApi = {
  listSent: () =>
    api.get<{ emails: OutreachEmail[]; count: number }>('/emails/sent'),

  getForLead: (leadId: number) =>
    api.get<OutreachEmail[]>(`/leads/${leadId}/emails`),

  generate: (leadId: number) =>
    api.post<OutreachEmail>(`/leads/${leadId}/emails/generate`),

  approve: (emailId: number) =>
    api.patch<{ email: OutreachEmail; sent: boolean; send_target: string; message: string }>(`/emails/${emailId}/approve`),

  resend: (emailId: number, data: { lead_email?: string; subject?: string; body?: string }) =>
    api.post<{ success: boolean; send_target: string; message: string }>(`/emails/${emailId}/resend`, data),

  send: (emailId: number) =>
    api.post<OutreachEmail>(`/emails/${emailId}/send`),

  update: (emailId: number, data: { subject?: string; body?: string }) =>
    api.patch<OutreachEmail>(`/emails/${emailId}`, data),
}

// ─── Replies ─────────────────────────────────────────────────────────────────
export const repliesApi = {
  list: (params?: { classification?: string; handled?: string }) =>
    api.get<{ replies: Reply[]; unhandled_count: number }>('/replies', { params }),

  get: (id: number) => api.get<Reply>(`/replies/${id}`),

  classify: (id: number) => api.post<Reply>(`/replies/${id}/classify`),

  handle: (id: number) => api.post<Reply>(`/replies/${id}/handle`),

  respond: (id: number, body: string) =>
    api.post(`/replies/${id}/respond`, { body }),

  simulateReply: (leadId: number, body: string) =>
    api.post<{ reply_id: number; classification: string; confidence: number; suggested_reply: string }>('/replies/simulate', { lead_id: leadId, body }),
}

// ─── Analytics ───────────────────────────────────────────────────────────────
export const analyticsApi = {
  funnel: () =>
    api.get<{ stages: import('../types').FunnelStage[] }>('/analytics/funnel'),

  metrics: () =>
    api.get<import('../types').AnalyticsMetrics>('/analytics/metrics'),

  timeline: () =>
    api.get<{
      timeline: Array<{
        date: string
        sourced: number
        sent: number
        opened: number
        replied: number
      }>
    }>('/analytics/timeline'),
}

// ─── Bookings ─────────────────────────────────────────────────────────────────
export const bookingsApi = {
  list: (params?: { status?: string }) =>
    api.get<{ bookings: Booking[] }>('/bookings', { params }),

  get: (id: number) => api.get<Booking>(`/bookings/${id}`),

  updateStatus: (id: number, status: string) =>
    api.patch(`/bookings/${id}/status`, { status }),
}

// ─── Integrations ────────────────────────────────────────────────────────────
export const integrationsApi = {
  status: () => api.get('/integrations/status'),
}

// ─── Campaigns ───────────────────────────────────────────────────────────────
export const campaignsApi = {
  list: () => api.get<{ campaigns: Campaign[] }>('/campaigns'),

  get: (id: number) => api.get<Campaign>(`/campaigns/${id}`),

  create: (name: string, leadIds: number[]) =>
    api.post<Campaign>('/campaigns', { name, lead_ids: leadIds }),

  launch: (id: number) =>
    api.post<{ campaign: Campaign; message: string }>(`/campaigns/${id}/launch`),

  pause: (id: number) => api.post<Campaign>(`/campaigns/${id}/pause`),
}
