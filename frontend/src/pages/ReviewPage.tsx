import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  CheckCircle,
  SkipForward,
  Building2,
  Briefcase,
  Users,
  Lightbulb,
  ChevronLeft,
  ChevronRight,
  Inbox,
  RefreshCw,
  Plus,
  MessageSquare,
  Calendar,
} from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import ScoreBadge from '../components/common/ScoreBadge'
import { leadsApi, emailsApi, repliesApi } from '../api'
import type { Lead, LeadTier } from '../types'

function AddTestLeadModal({ onClose }: { onClose: () => void }) {
  const queryClient = useQueryClient()
  const [email, setEmail] = useState('')
  const [name, setName] = useState('')
  const [company, setCompany] = useState('')

  const mutation = useMutation({
    mutationFn: () => leadsApi.addTestLead(email, name, company),
    onSuccess: (res) => {
      toast.success(`Test lead created (ID ${res.data.lead_id}) — appears in Review Queue now`)
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      onClose()
    },
    onError: (e: any) => toast.error(e?.response?.data?.error ?? 'Failed to create test lead'),
  })

  return (
    <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50" onClick={onClose}>
      <div className="bg-surface border border-border rounded-2xl p-6 w-full max-w-md space-y-4" onClick={(e) => e.stopPropagation()}>
        <h3 className="text-lg font-bold text-white">Add Test Lead</h3>
        <p className="text-sm text-slate-400">Creates a pre-scored HOT lead (score 88) with a draft email so you can test the full send flow.</p>
        <input className="input w-full" placeholder="Email *" value={email} onChange={(e) => setEmail(e.target.value)} type="email" />
        <input className="input w-full" placeholder="Name (default: Test Lead)" value={name} onChange={(e) => setName(e.target.value)} />
        <input className="input w-full" placeholder="Company (default: Test Company)" value={company} onChange={(e) => setCompany(e.target.value)} />
        <div className="flex gap-3 pt-2">
          <button onClick={onClose} className="flex-1 btn-secondary">Cancel</button>
          <button
            onClick={() => mutation.mutate()}
            disabled={!email || mutation.isPending}
            className="flex-1 btn-primary"
          >
            {mutation.isPending ? 'Creating…' : 'Create & Score'}
          </button>
        </div>
      </div>
    </div>
  )
}

function SimulateReplyModal({ leadId, leadName, onClose }: { leadId: number; leadName: string; onClose: () => void }) {
  const queryClient = useQueryClient()
  const [body, setBody] = useState("Hi, this looks interesting — what's the pricing for 100 interviews a month?")

  const mutation = useMutation({
    mutationFn: () => repliesApi.simulateReply(leadId, body),
    onSuccess: (res) => {
      toast.success(`Reply classified as ${res.data.classification} (${Math.round(res.data.confidence * 100)}%) — check Inbox`)
      queryClient.invalidateQueries({ queryKey: ['replies'] })
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      onClose()
    },
    onError: () => toast.error('Failed to simulate reply'),
  })

  return (
    <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center z-50" onClick={onClose}>
      <div className="bg-surface border border-border rounded-2xl p-6 w-full max-w-md space-y-4" onClick={(e) => e.stopPropagation()}>
        <h3 className="text-lg font-bold text-white">Simulate Reply from {leadName}</h3>
        <p className="text-sm text-slate-400">Injects a reply as if it came from Instantly — classifies it and updates lead status.</p>
        <textarea
          className="input w-full resize-none text-sm leading-relaxed"
          rows={5}
          value={body}
          onChange={(e) => setBody(e.target.value)}
        />
        <div className="flex gap-3 pt-2">
          <button onClick={onClose} className="flex-1 btn-secondary">Cancel</button>
          <button
            onClick={() => mutation.mutate()}
            disabled={!body || mutation.isPending}
            className="flex-1 btn-primary"
          >
            {mutation.isPending ? 'Simulating…' : 'Simulate Reply'}
          </button>
        </div>
      </div>
    </div>
  )
}

export default function ReviewPage() {
  const queryClient = useQueryClient()
  const [currentIndex, setCurrentIndex] = useState(0)
  const [skipped, setSkipped] = useState<Set<number>>(new Set())
  const [approved, setApproved] = useState<Set<number>>(new Set())
  const [showAddLead, setShowAddLead] = useState(false)
  const [simulateLead, setSimulateLead] = useState<Lead | null>(null)

  const { data, isLoading, refetch } = useQuery({
    queryKey: ['leads', 'review-queue'],
    queryFn: () => leadsApi.reviewQueue(),
    refetchInterval: 60_000,
  })

  const sendCalendlyMutation = useMutation({
    mutationFn: (lead: Lead) =>
      leadsApi.sendCalendlyLink(lead.id, lead.email ? undefined : undefined),
    onSuccess: (res) => {
      toast.success(`Calendly link sent to ${res.data.sent_to}`)
    },
    onError: (err: any) => {
      toast.error(err?.response?.data?.error ?? 'Failed to send Calendly link')
    },
  })

  const approveMutation = useMutation({
    mutationFn: (emailId: number) => emailsApi.approve(emailId),
    onSuccess: (res, emailId) => {
      setApproved((prev) => new Set([...prev, emailId]))
      const msg = res.data?.message ?? 'Email approved ✓'
      if (res.data?.sent) {
        toast.success(`✈️ Email sent to ${res.data.send_target}`)
      } else {
        toast.success(msg)
      }
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      queryClient.invalidateQueries({ queryKey: ['leads', 'review-queue'] })
      advanceToNext()
    },
    onError: () => toast.error('Failed to approve email'),
  })

  const leads: Lead[] = data?.data.leads ?? []
  const totalCount = data?.data.count ?? 0

  const advanceToNext = () => {
    if (currentIndex < leads.length - 1) {
      setCurrentIndex((i) => i + 1)
    }
  }

  const handleSkip = () => {
    const lead = leads[currentIndex]
    if (lead) setSkipped((prev) => new Set([...prev, lead.id]))
    advanceToNext()
  }

  const handleApprove = () => {
    const lead = leads[currentIndex]
    const email = lead?.emails?.[0]
    if (!email) return
    approveMutation.mutate(email.id)
  }

  const unapprovedLeads = leads.filter(
    (l) => l.emails?.[0] && !approved.has(l.emails[0].id)
  )

  const currentLead = leads[currentIndex]
  const currentEmail = currentLead?.emails?.[0]
  const isCurrentApproved = currentEmail ? approved.has(currentEmail.id) : false
  const isCurrentSkipped = currentLead ? skipped.has(currentLead.id) : false
  const allDone = leads.length > 0 && currentIndex >= leads.length

  const approvedCount = approved.size
  const skippedCount = skipped.size

  if (isLoading) {
    return (
      <div className="flex flex-col h-full">
        <Header title="Review Queue" subtitle="Loading hot leads..." />
        <div className="flex-1 p-6 space-y-4">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="shimmer h-48 rounded-xl" />
          ))}
        </div>
      </div>
    )
  }

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Review Queue"
        subtitle={
          totalCount === 0
            ? 'No hot leads pending review'
            : `${unapprovedLeads.length} leads awaiting approval · ${approvedCount} approved · ${skippedCount} skipped`
        }
        actions={
          <div className="flex items-center gap-2">
            <button
              onClick={() => setShowAddLead(true)}
              className="btn-secondary text-xs flex items-center gap-1.5"
            >
              <Plus className="w-3.5 h-3.5" />
              Add Test Lead
            </button>
            <button onClick={() => { setCurrentIndex(0); refetch() }} className="btn-ghost flex items-center gap-2">
              <RefreshCw className="w-4 h-4" />
              Refresh
            </button>
          </div>
        }
      />

      <div className="flex-1 p-6 flex flex-col items-center justify-start">
        {/* Empty state */}
        {totalCount === 0 && (
          <div className="flex flex-col items-center justify-center flex-1 text-center">
            <div className="w-16 h-16 rounded-2xl bg-surface flex items-center justify-center mb-4">
              <Inbox className="w-8 h-8 text-slate-500" />
            </div>
            <p className="text-lg font-semibold text-white mb-2">No leads to review</p>
            <p className="text-slate-400 text-sm max-w-md">
              Leads scoring ≥ 60 with AI-generated emails will appear here. Scoring runs automatically after each Phantombuster import — check back in a few minutes.
            </p>
            <button
              onClick={() => refetch()}
              className="mt-6 btn-secondary flex items-center gap-2"
            >
              <RefreshCw className="w-4 h-4" />
              Check again
            </button>
          </div>
        )}

        {/* All done state */}
        {totalCount > 0 && allDone && (
          <div className="flex flex-col items-center justify-center flex-1 text-center">
            <div className="w-20 h-20 rounded-full bg-emerald-600/20 border border-emerald-500/30 flex items-center justify-center mb-5">
              <CheckCircle className="w-10 h-10 text-emerald-400" />
            </div>
            <p className="text-xl font-bold text-white mb-2">All caught up!</p>
            <div className="flex gap-6 mt-4 text-center">
              <div>
                <p className="text-3xl font-bold text-emerald-400">{approvedCount}</p>
                <p className="text-xs text-slate-500 mt-1">Approved</p>
              </div>
              <div className="w-px bg-border" />
              <div>
                <p className="text-3xl font-bold text-slate-400">{skippedCount}</p>
                <p className="text-xs text-slate-500 mt-1">Skipped</p>
              </div>
            </div>
            <p className="text-sm text-slate-400 mt-6 max-w-sm">
              Approved emails are queued and will be sent once you connect Instantly.
            </p>
            <button
              onClick={() => { setCurrentIndex(0); setApproved(new Set()); setSkipped(new Set()); refetch() }}
              className="mt-5 btn-secondary"
            >
              Start over
            </button>
          </div>
        )}

        {/* Main review card */}
        {totalCount > 0 && !allDone && currentLead && (
          <div className="w-full max-w-3xl space-y-5">
            {/* Progress bar */}
            <div className="flex items-center gap-3">
              <div className="flex-1 h-1.5 bg-surface-2 rounded-full overflow-hidden">
                <div
                  className="h-full bg-indigo-600 rounded-full transition-all duration-500"
                  style={{ width: `${((currentIndex) / leads.length) * 100}%` }}
                />
              </div>
              <span className="text-xs text-slate-500 whitespace-nowrap">
                {currentIndex + 1} / {leads.length}
              </span>
            </div>

            {/* Lead identity + score */}
            <div className="card p-5 flex items-start gap-5">
              <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-indigo-600 to-indigo-800 flex items-center justify-center text-lg font-bold text-white flex-shrink-0">
                {currentLead.name.split(' ').map((n) => n[0]).join('').slice(0, 2)}
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <h2 className="text-lg font-bold text-white leading-tight">{currentLead.name}</h2>
                    <p className="text-sm text-slate-400 mt-0.5">{currentLead.title} · {currentLead.company}</p>
                    <p className="text-xs text-slate-500 mt-1">{currentLead.email}</p>
                  </div>
                  <ScoreBadge score={currentLead.score} tier={currentLead.tier as LeadTier} showPulse />
                </div>

                <div className="flex gap-4 mt-4">
                  <div className="flex items-center gap-1.5 text-xs text-slate-400">
                    <Briefcase className="w-3.5 h-3.5 text-slate-500" />
                    <span className={currentLead.open_roles > 20 ? 'text-red-400 font-medium' : ''}>
                      {currentLead.open_roles} open roles
                    </span>
                  </div>
                  <div className="flex items-center gap-1.5 text-xs text-slate-400">
                    <Users className="w-3.5 h-3.5 text-slate-500" />
                    {currentLead.company_size.toLocaleString()} employees
                  </div>
                  <div className="flex items-center gap-1.5 text-xs text-slate-400">
                    <Building2 className="w-3.5 h-3.5 text-slate-500" />
                    {currentLead.industry}
                  </div>
                </div>

                {currentLead.top_pain && (
                  <div className="mt-3 flex items-start gap-2 p-2.5 bg-amber-950/30 border border-amber-700/20 rounded-lg">
                    <Lightbulb className="w-3.5 h-3.5 text-amber-400 flex-shrink-0 mt-0.5" />
                    <p className="text-xs text-amber-300">{currentLead.top_pain}</p>
                  </div>
                )}
              </div>
            </div>

            {/* Email preview */}
            {currentEmail ? (
              <div className={`card overflow-hidden transition-all ${isCurrentApproved ? 'border-emerald-600/40' : ''}`}>
                <div className="flex items-center justify-between px-5 py-3 border-b border-border bg-surface-2">
                  <div>
                    <p className="text-xs text-slate-500 font-medium uppercase tracking-wide">AI-Generated Email</p>
                    <p className="text-sm font-semibold text-white mt-0.5">{currentEmail.subject}</p>
                  </div>
                  {isCurrentApproved && (
                    <span className="flex items-center gap-1.5 text-xs text-emerald-400 font-medium bg-emerald-900/30 px-2.5 py-1 rounded-full border border-emerald-700/30">
                      <CheckCircle className="w-3.5 h-3.5" />
                      Approved
                    </span>
                  )}
                </div>
                <div className="p-5">
                  <pre className="text-sm text-slate-300 leading-relaxed font-sans whitespace-pre-wrap">
                    {currentEmail.body}
                  </pre>
                </div>
              </div>
            ) : (
              <div className="card p-8 text-center text-slate-500 text-sm">
                No email draft found for this lead.
              </div>
            )}

            {/* Action buttons */}
            {!isCurrentApproved && (
              <div className="flex gap-3">
                <button
                  onClick={handleSkip}
                  className="flex-1 btn-secondary flex items-center justify-center gap-2 py-3 text-slate-400 hover:text-slate-200"
                >
                  <SkipForward className="w-4 h-4" />
                  Skip for now
                </button>
                <button
                  onClick={handleApprove}
                  disabled={!currentEmail || approveMutation.isPending}
                  className="flex-[2] btn-primary flex items-center justify-center gap-2 py-3 text-base font-semibold disabled:opacity-50"
                >
                  <CheckCircle className="w-5 h-5" />
                  Approve — queue this email
                </button>
              </div>
            )}

            {isCurrentApproved && (
              <div className="flex gap-3 flex-wrap">
                <button
                  onClick={() => setSimulateLead(currentLead)}
                  className="flex-1 btn-secondary flex items-center justify-center gap-2 py-3 text-indigo-400 border-indigo-800/50 hover:bg-indigo-900/20"
                >
                  <MessageSquare className="w-4 h-4" />
                  Simulate Reply
                </button>
                <button
                  onClick={() => sendCalendlyMutation.mutate(currentLead)}
                  disabled={sendCalendlyMutation.isPending}
                  className="flex-1 btn-secondary flex items-center justify-center gap-2 py-3 text-emerald-400 border-emerald-900/50 hover:bg-emerald-900/20"
                >
                  <Calendar className="w-4 h-4" />
                  {sendCalendlyMutation.isPending ? 'Sending…' : 'Send Calendly Link'}
                </button>
                <button
                  onClick={advanceToNext}
                  className="flex-1 btn-secondary flex items-center justify-center gap-2 py-3"
                >
                  Next lead
                  <ChevronRight className="w-4 h-4" />
                </button>
              </div>
            )}

            {isCurrentSkipped && !isCurrentApproved && (
              <p className="text-center text-xs text-slate-500">Skipped — use the nav below to revisit</p>
            )}

            {/* Lead navigator */}
            {leads.length > 1 && (
              <div className="flex items-center justify-between pt-2">
                <button
                  onClick={() => setCurrentIndex((i) => Math.max(0, i - 1))}
                  disabled={currentIndex === 0}
                  className="btn-ghost flex items-center gap-1.5 text-xs disabled:opacity-30"
                >
                  <ChevronLeft className="w-4 h-4" />
                  Previous
                </button>

                <div className="flex gap-1.5">
                  {leads.map((l, i) => {
                    const emailId = l.emails?.[0]?.id
                    const isApproved = emailId ? approved.has(emailId) : false
                    const isSkipped = skipped.has(l.id)
                    return (
                      <button
                        key={l.id}
                        onClick={() => setCurrentIndex(i)}
                        className={`w-2 h-2 rounded-full transition-all ${
                          i === currentIndex
                            ? 'bg-indigo-400 scale-125'
                            : isApproved
                            ? 'bg-emerald-500'
                            : isSkipped
                            ? 'bg-slate-600'
                            : 'bg-slate-700 hover:bg-slate-500'
                        }`}
                        title={l.name}
                      />
                    )
                  })}
                </div>

                <button
                  onClick={() => setCurrentIndex((i) => Math.min(leads.length - 1, i + 1))}
                  disabled={currentIndex >= leads.length - 1}
                  className="btn-ghost flex items-center gap-1.5 text-xs disabled:opacity-30"
                >
                  Next
                  <ChevronRight className="w-4 h-4" />
                </button>
              </div>
            )}
          </div>
        )}
      </div>

      {showAddLead && <AddTestLeadModal onClose={() => setShowAddLead(false)} />}
      {simulateLead && (
        <SimulateReplyModal
          leadId={simulateLead.id}
          leadName={simulateLead.name}
          onClose={() => setSimulateLead(null)}
        />
      )}
    </div>
  )
}
