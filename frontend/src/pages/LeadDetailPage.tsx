import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  ArrowLeft,
  ExternalLink,
  Mail,
  CheckCircle,
  Clock,
  Send,
  Building2,
  Briefcase,
  Users,
  Newspaper,
  Cpu,
  Lightbulb,
  ThumbsUp,
  Calendar,
  XCircle,
  Globe,
  TrendingUp,
  Target,
  Star,

} from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import ScoreBadge from '../components/common/ScoreBadge'
import { LeadStatusBadge, EmailStatusBadge } from '../components/common/StatusBadge'
import EmailGenerationModal from '../components/leads/EmailGenerationModal'
import { leadsApi } from '../api'
import type { Lead, LeadTier, ScoreBreakdown } from '../types'

export default function LeadDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [emailModalOpen, setEmailModalOpen] = useState(false)
  const [calendlyEmail, setCalendlyEmail] = useState('')
  const [calendlyModalOpen, setCalendlyModalOpen] = useState(false)

  const { data, isLoading } = useQuery({
    queryKey: ['lead', Number(id)],
    queryFn: () => leadsApi.get(Number(id)),
    enabled: !!id,
  })

  const updateMutation = useMutation({
    mutationFn: (updates: Partial<Lead>) => leadsApi.update(Number(id), updates),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['lead', Number(id)] })
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      toast.success('Lead updated')
    },
  })

  const sendCalendlyMutation = useMutation({
    mutationFn: (email?: string) =>
      leadsApi.sendCalendlyLink(Number(id), email ? { email } : undefined),
    onSuccess: (res) => {
      toast.success(`Calendly link sent to ${res.data.sent_to}`)
      queryClient.invalidateQueries({ queryKey: ['lead', Number(id)] })
      setCalendlyModalOpen(false)
      setCalendlyEmail('')
    },
    onError: (err: any) => {
      toast.error(err?.response?.data?.error ?? 'Failed to send Calendly link')
    },
  })

  const lead = data?.data

  if (isLoading) {
    return (
      <div className="p-6 space-y-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="shimmer h-24 rounded-xl" />
        ))}
      </div>
    )
  }

  if (!lead) {
    return (
      <div className="p-6 text-slate-400">
        Lead not found. <button onClick={() => navigate('/leads')} className="text-indigo-400">Go back</button>
      </div>
    )
  }

  let scoreBreakdown: ScoreBreakdown | null = null
  try {
    scoreBreakdown = JSON.parse(lead.score_breakdown)
  } catch {}

  let techStack: string[] = []
  try {
    techStack = JSON.parse(lead.tech_stack)
  } catch {}

  const initials = lead.name.split(' ').map((n) => n[0]).join('').slice(0, 2)

  const outlineTimeline = [
    ...(lead.emails ?? []).map((e) => ({
      type: 'email',
      label: `Email ${e.sequence_num}: "${e.subject}"`,
      status: e.status,
      date: e.sent_at ?? e.created_at,
    })),
    ...(lead.replies ?? []).map((r) => ({
      type: 'reply',
      label: `Reply received: ${r.classification}`,
      status: r.classification,
      date: r.received_at,
    })),
  ].sort((a, b) => new Date(a.date).getTime() - new Date(b.date).getTime())

  return (
    <div className="flex flex-col h-full">
      <Header
        title={lead.name}
        subtitle={`${lead.title} · ${lead.company}`}
        actions={
          <button onClick={() => navigate('/leads')} className="btn-ghost flex items-center gap-2">
            <ArrowLeft className="w-4 h-4" />
            Back to Leads
          </button>
        }
      />

      <div className="flex-1 p-6">
        <div className="grid grid-cols-5 gap-6 h-full">
          {/* LEFT COLUMN — 40% */}
          <div className="col-span-2 space-y-5">
            {/* Identity card */}
            <div className="card p-5">
              <div className="flex items-start gap-4 mb-5">
                <div className="w-16 h-16 rounded-2xl bg-gradient-to-br from-indigo-600 to-indigo-800 flex items-center justify-center text-xl font-bold text-white flex-shrink-0">
                  {initials}
                </div>
                <div className="flex-1 min-w-0">
                  <h2 className="text-lg font-bold text-white">{lead.name}</h2>
                  <p className="text-sm text-slate-400">{lead.title}</p>
                  <p className="text-sm font-medium text-slate-300 mt-0.5">{lead.company}</p>
                  <div className="mt-2">
                    <LeadStatusBadge status={lead.status} />
                  </div>
                </div>
              </div>

              <div className="space-y-2.5">
                <div className="flex items-center gap-2 text-sm text-slate-400">
                  <Mail className="w-4 h-4 text-slate-500 flex-shrink-0" />
                  <span className="truncate">{lead.email}</span>
                  <span className="ml-auto text-green-400 text-xs font-medium">✓ Verified</span>
                </div>
                {lead.linkedin_url && (
                  <a
                    href={lead.linkedin_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="flex items-center gap-2 text-sm text-indigo-400 hover:text-indigo-300 transition-colors"
                  >
                    <ExternalLink className="w-4 h-4 flex-shrink-0" />
                    LinkedIn Profile
                  </a>
                )}
              </div>
            </div>

            {/* Score card */}
            <div className="card p-5">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-sm font-medium text-slate-400">AI Score</h3>
                <ScoreBadge score={lead.score} tier={lead.tier as LeadTier} showPulse />
              </div>

              {/* Big score number */}
              <div className="flex items-end gap-3 mb-4">
                <span className="text-6xl font-bold text-white animate-count leading-none">
                  {lead.score}
                </span>
                <span className="text-slate-500 text-lg mb-2">/100</span>
              </div>

              {/* Score breakdown bars */}
              {scoreBreakdown && (
                <div className="space-y-2.5">
                  {Object.entries(scoreBreakdown).map(([key, val]) => (
                    <div key={key}>
                      <div className="flex justify-between text-xs text-slate-500 mb-1">
                        <span className="capitalize">{key.replace('_', ' ')}</span>
                        <span className="text-slate-400">{val}/20</span>
                      </div>
                      <div className="h-1.5 bg-surface-2 rounded-full overflow-hidden">
                        <div
                          className="h-full bg-indigo-500 rounded-full transition-all duration-700"
                          style={{ width: `${(val / 20) * 100}%` }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              )}

              {/* Rationale */}
              {lead.score_rationale && (
                <div className="mt-4 pt-4 border-t border-border">
                  <p className="text-xs text-slate-500 font-medium mb-1.5">AI RATIONALE</p>
                  <p className="text-xs text-slate-400 leading-relaxed">{lead.score_rationale}</p>
                </div>
              )}
            </div>

            {/* Suggested Hook */}
            {lead.suggested_hook && (
              <div className="card p-5">
                <div className="flex items-center gap-2 mb-3">
                  <Lightbulb className="w-4 h-4 text-amber-400" />
                  <p className="text-sm font-medium text-amber-400">Suggested Hook</p>
                </div>
                <p className="text-sm text-slate-300 leading-relaxed italic">
                  "{lead.suggested_hook}"
                </p>
                <p className="text-xs text-slate-500 mt-2">AI-generated opening</p>
              </div>
            )}

            {/* Top Pain */}
            {lead.top_pain && (
              <div className="card p-4">
                <p className="text-xs text-slate-500 font-medium mb-1.5">TOP PAIN POINT</p>
                <p className="text-sm text-slate-300">{lead.top_pain}</p>
              </div>
            )}

            {/* Actions */}
            <div className="card p-4 space-y-2.5">
              <button
                onClick={() => setEmailModalOpen(true)}
                className="w-full btn-primary flex items-center justify-center gap-2"
              >
                <Mail className="w-4 h-4" />
                Generate Email
              </button>
              <button
                onClick={() => {
                  if (lead.email) {
                    sendCalendlyMutation.mutate(undefined)
                  } else {
                    setCalendlyModalOpen(true)
                  }
                }}
                disabled={sendCalendlyMutation.isPending}
                className="w-full btn-secondary flex items-center justify-center gap-2 text-indigo-400 border-indigo-900/50 hover:bg-indigo-900/20"
              >
                <Calendar className="w-4 h-4" />
                {sendCalendlyMutation.isPending ? 'Sending…' : 'Send Calendly Link'}
              </button>
              <div className="grid grid-cols-2 gap-2">
                <button
                  onClick={() => updateMutation.mutate({ status: 'interested' })}
                  className="btn-secondary flex items-center justify-center gap-2 text-green-400 border-green-900/50 hover:bg-green-900/20"
                >
                  <ThumbsUp className="w-4 h-4" />
                  Mark Interested
                </button>
                <button
                  onClick={() => updateMutation.mutate({ status: 'demo_booked' })}
                  className="btn-secondary flex items-center justify-center gap-2"
                >
                  <Calendar className="w-4 h-4" />
                  Book Demo
                </button>
              </div>
              <button
                onClick={() => updateMutation.mutate({ status: 'disqualified' })}
                className="w-full btn-danger flex items-center justify-center gap-2"
              >
                <XCircle className="w-4 h-4" />
                Disqualify Lead
              </button>
            </div>
          </div>

          {/* RIGHT COLUMN — 60% */}
          <div className="col-span-3 space-y-5">
            {/* Company Signals */}
            <div className="card p-5">
              <h3 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
                <Building2 className="w-4 h-4 text-indigo-400" />
                Company Signals
              </h3>
              <div className="grid grid-cols-3 gap-4 mb-4">
                <div className="bg-surface-2 rounded-xl p-3 text-center">
                  <Briefcase className="w-4 h-4 text-slate-500 mx-auto mb-1" />
                  <p className={`text-2xl font-bold ${lead.open_roles > 30 ? 'text-red-400' : lead.open_roles > 15 ? 'text-amber-400' : 'text-slate-300'}`}>
                    {lead.open_roles}
                  </p>
                  <p className="text-xs text-slate-500">Active Roles</p>
                </div>
                <div className="bg-surface-2 rounded-xl p-3 text-center">
                  <Users className="w-4 h-4 text-slate-500 mx-auto mb-1" />
                  <p className="text-2xl font-bold text-slate-300">
                    {lead.company_size.toLocaleString()}
                  </p>
                  <p className="text-xs text-slate-500">Headcount</p>
                </div>
                <div className="bg-surface-2 rounded-xl p-3 text-center">
                  <Building2 className="w-4 h-4 text-slate-500 mx-auto mb-1" />
                  <p className="text-xs font-semibold text-slate-300 mt-1 leading-tight">
                    {lead.industry}
                  </p>
                  <p className="text-xs text-slate-500 mt-1">Industry</p>
                </div>
              </div>

              {lead.company_news && (
                <div className="flex items-start gap-2.5 p-3 bg-surface-2 rounded-xl mb-3">
                  <Newspaper className="w-4 h-4 text-amber-400 flex-shrink-0 mt-0.5" />
                  <div>
                    <p className="text-xs text-amber-400 font-medium mb-0.5">RECENT NEWS</p>
                    <p className="text-sm text-slate-300">{lead.company_news}</p>
                  </div>
                </div>
              )}

              {lead.funding && (
                <div className="text-xs text-slate-500 mt-2">
                  <span className="text-slate-400">Funding:</span> {lead.funding}
                </div>
              )}

              {techStack.length > 0 && (
                <div className="mt-3 pt-3 border-t border-border">
                  <div className="flex items-center gap-2 mb-2">
                    <Cpu className="w-3.5 h-3.5 text-slate-500" />
                    <p className="text-xs text-slate-500 font-medium">TECH STACK</p>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    {techStack.map((tech) => (
                      <span
                        key={tech}
                        className="text-xs px-2 py-1 rounded-lg bg-surface-2 border border-border text-slate-400"
                      >
                        {tech}
                      </span>
                    ))}
                  </div>
                </div>
              )}
            </div>

            {/* Clay Enrichment — always show, pending state if not enriched yet */}
            <div className="card p-5">
              <h3 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
                <Target className="w-4 h-4 text-emerald-400" />
                Clay Enrichment
                {lead.clay_enriched ? (
                  <span className="ml-auto text-xs px-2 py-0.5 rounded-full bg-emerald-900/40 text-emerald-400 border border-emerald-700/40">Enriched</span>
                ) : (
                  <span className="ml-auto text-xs px-2 py-0.5 rounded-full bg-slate-800 text-slate-500 border border-border">Pending</span>
                )}
              </h3>

              {!lead.clay_enriched ? (
                <p className="text-sm text-slate-500 text-center py-4">Waiting for Clay to enrich this lead...</p>
              ) : (
                <div className="space-y-4">
                  {/* Row 1: score + ICP + job openings */}
                  <div className="grid grid-cols-3 gap-3">
                    {(lead.target_company_score ?? 0) > 0 && (
                      <div className="bg-surface-2 rounded-xl p-3 text-center">
                        <Star className="w-4 h-4 text-amber-400 mx-auto mb-1" />
                        <p className="text-xl font-bold text-amber-400">{lead.target_company_score}</p>
                        <p className="text-xs text-slate-500 mt-0.5">Target Score</p>
                      </div>
                    )}
                    {lead.icp && (
                      <div className="bg-surface-2 rounded-xl p-3 text-center">
                        <Target className="w-4 h-4 text-slate-500 mx-auto mb-1" />
                        <p className={`text-sm font-bold ${
                          lead.icp.toLowerCase() === 'yes' || lead.icp.toLowerCase() === 'true'
                            ? 'text-emerald-400' : 'text-slate-300'
                        }`}>{lead.icp}</p>
                        <p className="text-xs text-slate-500 mt-0.5">ICP</p>
                      </div>
                    )}
                    {(lead.job_openings ?? 0) > 0 && (
                      <div className="bg-surface-2 rounded-xl p-3 text-center">
                        <Briefcase className="w-4 h-4 text-slate-500 mx-auto mb-1" />
                        <p className={`text-xl font-bold ${lead.job_openings! > 30 ? 'text-red-400' : lead.job_openings! > 15 ? 'text-amber-400' : 'text-slate-300'}`}>
                          {lead.job_openings}
                        </p>
                        <p className="text-xs text-slate-500 mt-0.5">Job Openings</p>
                      </div>
                    )}
                  </div>

                  {/* Domain */}
                  {lead.domain && (
                    <div className="flex items-center gap-2 p-2.5 bg-surface-2 rounded-lg">
                      <Globe className="w-3.5 h-3.5 text-slate-500 flex-shrink-0" />
                      <a
                        href={`https://${lead.domain.replace(/^https?:\/\//, '')}`}
                        target="_blank" rel="noopener noreferrer"
                        className="text-sm text-indigo-400 hover:text-indigo-300 truncate"
                      >
                        {lead.domain}
                      </a>
                    </div>
                  )}

                  {/* Description */}
                  {lead.company_description && (
                    <div>
                      <p className="text-xs text-slate-500 font-medium mb-1.5 uppercase tracking-wider">Description</p>
                      <p className="text-sm text-slate-300 leading-relaxed">{lead.company_description}</p>
                    </div>
                  )}

                  {/* Founded / Ownership / Pricing */}
                  {(lead.founded || lead.ownership_structure || lead.price_relative_to_market) && (
                    <div className="grid grid-cols-3 gap-3">
                      {lead.founded && (
                        <div className="bg-surface-2 rounded-xl p-3">
                          <p className="text-xs text-slate-500 mb-1">Founded</p>
                          <p className="text-sm font-semibold text-slate-300">{lead.founded}</p>
                        </div>
                      )}
                      {lead.ownership_structure && (
                        <div className="bg-surface-2 rounded-xl p-3">
                          <p className="text-xs text-slate-500 mb-1">Ownership</p>
                          <p className="text-sm font-semibold text-slate-300">{lead.ownership_structure}</p>
                        </div>
                      )}
                      {lead.price_relative_to_market && (
                        <div className="bg-surface-2 rounded-xl p-3">
                          <div className="flex items-center gap-1 mb-1">
                            <TrendingUp className="w-3 h-3 text-slate-500" />
                            <p className="text-xs text-slate-500">Price vs Market</p>
                          </div>
                          <p className="text-sm font-semibold text-slate-300">{lead.price_relative_to_market}</p>
                        </div>
                      )}
                    </div>
                  )}

                  {/* Funding */}
                  {lead.funding && (
                    <div className="flex items-center gap-2 p-2.5 bg-surface-2 rounded-lg">
                      <TrendingUp className="w-3.5 h-3.5 text-emerald-400 flex-shrink-0" />
                      <div>
                        <p className="text-xs text-slate-500">Latest Funding</p>
                        <p className="text-sm text-slate-300">{lead.funding}</p>
                      </div>
                    </div>
                  )}

                  {/* Customers */}
                  {lead.customers && (
                    <div>
                      <p className="text-xs text-slate-500 font-medium mb-1.5 uppercase tracking-wider">Customers</p>
                      <p className="text-sm text-slate-300">{lead.customers}</p>
                    </div>
                  )}

                  {/* Customer Domains */}
                  {lead.customer_domains && (
                    <div>
                      <p className="text-xs text-slate-500 font-medium mb-1.5 uppercase tracking-wider">Customer Domains</p>
                      <div className="flex flex-wrap gap-1.5">
                        {lead.customer_domains.split(',').map((d) => d.trim()).filter(Boolean).map((d) => (
                          <span key={d} className="text-xs px-2 py-0.5 rounded bg-surface-2 border border-border text-slate-400">{d}</span>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              )}
            </div>

            {/* Outreach Timeline */}
            <div className="card p-5">
              <h3 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
                <Clock className="w-4 h-4 text-indigo-400" />
                Outreach Timeline
              </h3>

              {outlineTimeline.length === 0 ? (
                <div className="text-center py-6 text-slate-500 text-sm">
                  No outreach yet. Generate an email to start.
                </div>
              ) : (
                <div className="space-y-4">
                  {outlineTimeline.map((item, i) => (
                    <div key={i} className="flex items-start gap-3">
                      <div
                        className={`w-7 h-7 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5 ${
                          item.type === 'reply' ? 'bg-green-600/20 border border-green-500/30' : 'bg-indigo-600/20 border border-indigo-500/30'
                        }`}
                      >
                        {item.type === 'reply' ? (
                          <CheckCircle className="w-3.5 h-3.5 text-green-400" />
                        ) : (
                          <Send className="w-3.5 h-3.5 text-indigo-400" />
                        )}
                      </div>
                      <div className="flex-1">
                        <p className="text-sm text-slate-300">{item.label}</p>
                        <p className="text-xs text-slate-500 mt-0.5">
                          {new Date(item.date).toLocaleDateString('en-IN', {
                            day: 'numeric',
                            month: 'short',
                            hour: '2-digit',
                            minute: '2-digit',
                          })}
                        </p>
                      </div>
                      {item.type === 'email' && (
                        <EmailStatusBadge status={item.status} />
                      )}
                    </div>
                  ))}
                </div>
              )}
            </div>

            {/* Email drafts */}
            {lead.emails && lead.emails.length > 0 && (
              <div className="card p-5">
                <h3 className="text-sm font-semibold text-white mb-4">Email History</h3>
                <div className="space-y-3">
                  {lead.emails.map((email) => (
                    <div
                      key={email.id}
                      className="bg-surface-2 rounded-xl p-4 border border-border"
                    >
                      <div className="flex items-center justify-between mb-2">
                        <p className="text-sm font-medium text-slate-200">{email.subject}</p>
                        <EmailStatusBadge status={email.status} />
                      </div>
                      <pre className="text-xs text-slate-400 leading-relaxed font-sans whitespace-pre-wrap line-clamp-3">
                        {email.body}
                      </pre>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* Replies */}
            {lead.replies && lead.replies.length > 0 && (
              <div className="card p-5">
                <h3 className="text-sm font-semibold text-white mb-4">Reply Thread</h3>
                <div className="space-y-3">
                  {lead.replies.map((reply) => (
                    <div key={reply.id} className="bg-surface-2 rounded-xl p-4 border border-border">
                      <div className="flex items-center justify-between mb-2">
                        <span className="text-xs text-slate-500">
                          {new Date(reply.received_at).toLocaleDateString('en-IN')}
                        </span>
                      </div>
                      <p className="text-sm text-slate-300 leading-relaxed">{reply.body}</p>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        </div>
      </div>

      <EmailGenerationModal
        lead={lead}
        isOpen={emailModalOpen}
        onClose={() => setEmailModalOpen(false)}
      />

      {/* Calendly email entry modal */}
      {calendlyModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4">
          <div className="card p-6 w-full max-w-md space-y-4">
            <div className="flex items-center gap-3">
              <Calendar className="w-5 h-5 text-indigo-400" />
              <h3 className="text-base font-semibold text-white">Send Calendly Link</h3>
            </div>
            <p className="text-sm text-slate-400">
              No email address on file for <strong className="text-slate-200">{lead.name}</strong>. Enter one to send the booking link.
            </p>
            <input
              type="email"
              autoFocus
              placeholder="lead@company.com"
              value={calendlyEmail}
              onChange={(e) => setCalendlyEmail(e.target.value)}
              className="input w-full"
              onKeyDown={(e) => {
                if (e.key === 'Enter' && calendlyEmail) sendCalendlyMutation.mutate(calendlyEmail)
              }}
            />
            <div className="flex gap-2 justify-end">
              <button
                onClick={() => { setCalendlyModalOpen(false); setCalendlyEmail('') }}
                className="btn-ghost"
              >
                Cancel
              </button>
              <button
                onClick={() => sendCalendlyMutation.mutate(calendlyEmail)}
                disabled={!calendlyEmail || sendCalendlyMutation.isPending}
                className="btn-primary flex items-center gap-2"
              >
                <Send className="w-4 h-4" />
                {sendCalendlyMutation.isPending ? 'Sending…' : 'Send'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
