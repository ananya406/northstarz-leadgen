import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Search,
  Mail,
  Eye,
  ThumbsUp,
  XCircle,
  Download,
  Rocket,
  RefreshCw,
  Briefcase,
  CalendarDays,
  Upload,
  CheckCircle,
  AlertCircle,
} from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import ScoreBadge from '../components/common/ScoreBadge'
import { LeadStatusBadge } from '../components/common/StatusBadge'
import EmailGenerationModal from '../components/leads/EmailGenerationModal'
import { leadsApi } from '../api'
import type { Lead, LeadTier } from '../types'

interface Batch {
  sourced_date: string
  total: number
  new: number
  hot: number
  warm: number
}

const TIERS: Array<{ label: string; value: string }> = [
  { label: 'All Leads', value: 'ALL' },
  { label: '🔴 HOT', value: 'HOT' },
  { label: '🟡 WARM', value: 'WARM' },
  { label: '⚫ COLD', value: 'COLD' },
]

const STATUSES = [
  { label: 'All Status', value: 'all' },
  { label: 'New', value: 'new' },
  { label: 'Contacted', value: 'contacted' },
  { label: 'Replied', value: 'replied' },
  { label: 'Interested', value: 'interested' },
  { label: 'Demo Booked', value: 'demo_booked' },
  { label: 'Nurture', value: 'nurture' },
  { label: 'Disqualified', value: 'disqualified' },
]

export default function LeadsPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const [tier, setTier] = useState('ALL')
  const [status, setStatus] = useState('all')
  const [search, setSearch] = useState('')
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set())
  const [emailLead, setEmailLead] = useState<Lead | null>(null)
  const [page, setPage] = useState(1)
  const [csvModalOpen, setCsvModalOpen] = useState(false)
  const [csvResult, setCsvResult] = useState<{ summary: string; updated: number; not_found: number } | null>(null)
  const [csvUploading, setCsvUploading] = useState(false)

  const { data, isLoading, refetch } = useQuery({
    queryKey: ['leads', { tier, status, search, page }],
    queryFn: () =>
      leadsApi.list({ tier, status, search: search || undefined, page, limit: 20 }),
  })

  const { data: statsData } = useQuery({
    queryKey: ['leads', 'stats'],
    queryFn: () => leadsApi.stats(),
  })

  const { data: batchData } = useQuery({
    queryKey: ['leads', 'batches'],
    queryFn: () => leadsApi.batches(),
  })

  const bulkMutation = useMutation({
    mutationFn: ({ action }: { action: string }) =>
      leadsApi.bulk(Array.from(selectedIds), action),
    onSuccess: (_, { action }) => {
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      setSelectedIds(new Set())
      toast.success(`${action.replace('_', ' ')} applied to ${selectedIds.size} leads`)
    },
    onError: () => toast.error('Bulk action failed'),
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<Lead> }) =>
      leadsApi.update(id, data),
    onSuccess: (_, { data }) => {
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      queryClient.invalidateQueries({ queryKey: ['leads', 'review-queue'] })
      if (data.status === 'disqualified') {
        toast.success('Lead disqualified and removed')
      } else if (data.status === 'interested') {
        toast.success('Marked as Interested ✓')
      } else {
        toast.success('Lead updated')
      }
    },
    onError: (e: any) => {
      if (e?.response?.status === 404) {
        // Lead was already deleted — refresh to sync UI
        queryClient.invalidateQueries({ queryKey: ['leads'] })
        toast.error('Lead no longer exists — list refreshed')
      } else {
        toast.error('Failed: ' + (e?.response?.data?.error ?? 'unknown error'))
      }
    },
  })

  const leads = data?.data.leads ?? []
  const total = data?.data.total ?? 0
  const stats = statsData?.data
  const batches: Batch[] = batchData?.data.batches ?? []

  const toggleSelect = (id: number) => {
    const next = new Set(selectedIds)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setSelectedIds(next)
  }

  const toggleSelectAll = () => {
    if (selectedIds.size === leads.length) {
      setSelectedIds(new Set())
    } else {
      setSelectedIds(new Set(leads.map((l) => l.id)))
    }
  }

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Lead Table"
        subtitle={`${total} leads · Sourced daily via Phantombuster`}
        actions={
          <div className="flex items-center gap-2">
            <button
              onClick={() => { setCsvResult(null); setCsvModalOpen(true) }}
              className="btn-secondary flex items-center gap-2 text-emerald-400 border-emerald-900/50 hover:bg-emerald-900/20"
            >
              <Upload className="w-4 h-4" />
              Import Clay CSV
            </button>
            <button onClick={() => refetch()} className="btn-ghost">
              <RefreshCw className="w-4 h-4" />
            </button>
          </div>
        }
      />

      <div className="flex-1 p-6 space-y-5">
        {/* Stats row */}
        {stats && (
          <div className="grid grid-cols-5 gap-4">
            {[
              { label: 'Total Leads', value: stats.total, color: 'text-white' },
              { label: 'Sourced Today', value: stats.sourced_today ?? 0, color: 'text-indigo-400' },
              { label: '🔴 HOT', value: stats.hot, color: 'text-red-400' },
              { label: '🟡 WARM', value: stats.warm, color: 'text-amber-400' },
              { label: 'Interested', value: stats.interested, color: 'text-green-400' },
            ].map(({ label, value, color }) => (
              <div key={label} className="card p-4">
                <p className="text-xs text-slate-500">{label}</p>
                <p className={`text-2xl font-bold mt-1 ${color}`}>{value}</p>
              </div>
            ))}
          </div>
        )}

        {/* Batch history */}
        {batches.length > 0 && (
          <div className="card p-4">
            <div className="flex items-center gap-2 mb-3">
              <CalendarDays className="w-4 h-4 text-slate-500" />
              <p className="text-xs font-medium text-slate-400 uppercase tracking-wider">Sourcing History</p>
            </div>
            <div className="flex gap-3 overflow-x-auto pb-1">
              {batches.slice(0, 10).map((b) => (
                <div key={b.sourced_date} className="flex-shrink-0 bg-surface-2 border border-border rounded-lg px-3 py-2 min-w-[110px]">
                  <p className="text-xs text-slate-500">{b.sourced_date || 'Unknown'}</p>
                  <p className="text-lg font-bold text-white mt-0.5">{b.total}</p>
                  <p className="text-xs text-slate-500 mt-0.5">
                    <span className="text-red-400">{b.hot} HOT</span>
                    {' · '}
                    <span className="text-amber-400">{b.warm} WARM</span>
                  </p>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Filters */}
        <div className="card p-4">
          <div className="flex items-center gap-3 flex-wrap">
            {/* Search */}
            <div className="relative flex-1 min-w-48">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
              <input
                className="input pl-9"
                placeholder="Search name, company, email..."
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value)
                  setPage(1)
                }}
              />
            </div>

            {/* Tier filter */}
            <div className="flex rounded-lg border border-border overflow-hidden">
              {TIERS.map(({ label, value }) => (
                <button
                  key={value}
                  onClick={() => { setTier(value); setPage(1) }}
                  className={`px-3 py-2 text-xs font-medium transition-colors whitespace-nowrap ${
                    tier === value
                      ? 'bg-indigo-600 text-white'
                      : 'text-slate-400 hover:text-slate-200 hover:bg-surface-2'
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>

            {/* Status filter */}
            <select
              value={status}
              onChange={(e) => { setStatus(e.target.value); setPage(1) }}
              className="input w-auto bg-surface-2"
            >
              {STATUSES.map(({ label, value }) => (
                <option key={value} value={value} className="bg-surface-2">
                  {label}
                </option>
              ))}
            </select>
          </div>
        </div>

        {/* Bulk actions bar */}
        {selectedIds.size > 0 && (
          <div className="flex items-center gap-3 px-4 py-3 bg-indigo-950/50 border border-indigo-500/30 rounded-xl">
            <span className="text-sm text-indigo-300 font-medium">
              {selectedIds.size} leads selected
            </span>
            <div className="flex gap-2 ml-auto">
              <button
                onClick={() => bulkMutation.mutate({ action: 'export' })}
                className="btn-secondary text-xs flex items-center gap-1.5"
              >
                <Download className="w-3.5 h-3.5" />
                Export CSV
              </button>
              <button
                onClick={() => bulkMutation.mutate({ action: 'push_hubspot' })}
                className="btn-secondary text-xs flex items-center gap-1.5"
              >
                <Rocket className="w-3.5 h-3.5" />
                Push to HubSpot
              </button>
              <button
                onClick={() => bulkMutation.mutate({ action: 'mark_interested' })}
                className="btn-secondary text-xs flex items-center gap-1.5 text-green-400 border-green-900/50 hover:bg-green-900/20"
              >
                <ThumbsUp className="w-3.5 h-3.5" />
                Mark Interested
              </button>
              <button
                onClick={() => bulkMutation.mutate({ action: 'disqualify' })}
                className="btn-danger text-xs flex items-center gap-1.5"
              >
                <XCircle className="w-3.5 h-3.5" />
                Disqualify
              </button>
            </div>
          </div>
        )}

        {/* Table */}
        <div className="card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead>
                <tr className="border-b border-border">
                  <th className="w-10 px-4 py-3">
                    <input
                      type="checkbox"
                      checked={leads.length > 0 && selectedIds.size === leads.length}
                      ref={(el) => {
                        if (el) el.indeterminate = selectedIds.size > 0 && selectedIds.size < leads.length
                      }}
                      onChange={toggleSelectAll}
                      className="rounded border-border bg-surface-2 accent-indigo-600"
                    />
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">
                    Lead
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">
                    Score
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">
                    Industry
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">
                    Status
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">
                    Open Roles
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/50">
                {isLoading &&
                  Array.from({ length: 8 }).map((_, i) => (
                    <tr key={i}>
                      {Array.from({ length: 7 }).map((_, j) => (
                        <td key={j} className="px-4 py-4">
                          <div className="shimmer h-4 rounded w-full" />
                        </td>
                      ))}
                    </tr>
                  ))}
                {!isLoading && leads.length === 0 && (
                  <tr>
                    <td colSpan={7} className="px-4 py-12 text-center text-slate-500">
                      No leads found. Adjust filters or wait for the next daily sourcing run.
                    </td>
                  </tr>
                )}
                {!isLoading &&
                  leads.map((lead) => (
                    <tr
                      key={lead.id}
                      className={`group hover:bg-surface-2/50 transition-colors ${
                        selectedIds.has(lead.id) ? 'bg-indigo-950/20' : ''
                      }`}
                    >
                      <td className="px-4 py-3.5">
                        <input
                          type="checkbox"
                          checked={selectedIds.has(lead.id)}
                          onChange={() => toggleSelect(lead.id)}
                          onClick={(e) => e.stopPropagation()}
                          className="rounded border-border bg-surface-2 accent-indigo-600"
                        />
                      </td>
                      <td
                        className="px-4 py-3.5 cursor-pointer"
                        onClick={() => navigate(`/leads/${lead.id}`)}
                      >
                        <div className="flex items-center gap-3">
                          <div className="w-9 h-9 rounded-full bg-gradient-to-br from-indigo-600 to-indigo-800 flex items-center justify-center text-xs font-bold text-white flex-shrink-0">
                            {lead.name.split(' ').map((n) => n[0]).join('').slice(0, 2)}
                          </div>
                          <div>
                            <p className="text-sm font-medium text-white group-hover:text-indigo-300 transition-colors">
                              {lead.name}
                            </p>
                            <p className="text-xs text-slate-500 mt-0.5">
                              {lead.title} · {lead.company}
                            </p>
                          </div>
                        </div>
                      </td>
                      <td className="px-4 py-3.5">
                        <ScoreBadge score={lead.score} tier={lead.tier as LeadTier} showPulse />
                      </td>
                      <td className="px-4 py-3.5">
                        <span className="text-xs text-slate-400">{lead.industry}</span>
                      </td>
                      <td className="px-4 py-3.5">
                        <LeadStatusBadge status={lead.status} />
                      </td>
                      <td className="px-4 py-3.5">
                        <div className="flex items-center gap-1.5">
                          <Briefcase className="w-3.5 h-3.5 text-slate-500" />
                          <span className={`text-sm font-medium ${lead.open_roles > 30 ? 'text-red-400' : lead.open_roles > 15 ? 'text-amber-400' : 'text-slate-400'}`}>
                            {lead.open_roles}
                          </span>
                        </div>
                      </td>
                      <td className="px-4 py-3.5">
                        <div className="flex items-center gap-1">
                          <button
                            onClick={(e) => { e.stopPropagation(); navigate(`/leads/${lead.id}`) }}
                            title="View Details"
                            className="p-1.5 rounded-lg hover:bg-surface text-slate-400 hover:text-slate-200 transition-colors"
                          >
                            <Eye className="w-3.5 h-3.5" />
                          </button>
                          <button
                            onClick={(e) => { e.stopPropagation(); setEmailLead(lead) }}
                            title="Generate Email"
                            className="p-1.5 rounded-lg hover:bg-surface text-slate-400 hover:text-indigo-400 transition-colors"
                          >
                            <Mail className="w-3.5 h-3.5" />
                          </button>
                          <button
                            onClick={(e) => {
                              e.stopPropagation()
                              updateMutation.mutate({ id: lead.id, data: { status: 'interested' } })
                            }}
                            title="Mark Interested"
                            className={`p-1.5 rounded-lg hover:bg-surface transition-colors ${lead.status === 'interested' ? 'text-green-400' : 'text-slate-400 hover:text-green-400'}`}
                          >
                            <ThumbsUp className="w-3.5 h-3.5" />
                          </button>
                          <button
                            onClick={(e) => {
                              e.stopPropagation()
                              if (confirm(`Disqualify ${lead.name}?`)) {
                                updateMutation.mutate({ id: lead.id, data: { status: 'disqualified' } })
                              }
                            }}
                            title="Disqualify"
                            className={`p-1.5 rounded-lg hover:bg-surface transition-colors ${lead.status === 'disqualified' ? 'text-red-400' : 'text-slate-400 hover:text-red-400'}`}
                          >
                            <XCircle className="w-3.5 h-3.5" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {total > 20 && (
            <div className="flex items-center justify-between px-4 py-3 border-t border-border">
              <p className="text-xs text-slate-500">
                Showing {(page - 1) * 20 + 1}–{Math.min(page * 20, total)} of {total} leads
              </p>
              <div className="flex gap-2">
                <button
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                  disabled={page === 1}
                  className="btn-secondary py-1 px-3 text-xs disabled:opacity-40"
                >
                  Previous
                </button>
                <button
                  onClick={() => setPage((p) => p + 1)}
                  disabled={page * 20 >= total}
                  className="btn-secondary py-1 px-3 text-xs disabled:opacity-40"
                >
                  Next
                </button>
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Email Generation Modal */}
      {emailLead && (
        <EmailGenerationModal
          lead={emailLead}
          isOpen={!!emailLead}
          onClose={() => setEmailLead(null)}
        />
      )}

      {/* Clay CSV Import Modal */}
      {csvModalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4">
          <div className="card p-6 w-full max-w-md space-y-5">
            <div className="flex items-center gap-3">
              <Upload className="w-5 h-5 text-emerald-400" />
              <h3 className="text-base font-semibold text-white">Import Clay CSV</h3>
            </div>

            {!csvResult ? (
              <>
                <p className="text-sm text-slate-400">
                  Download your enriched table from Clay and upload it here.
                  Leads are matched by <span className="text-slate-200 font-medium">lead_id</span> (or name + company as fallback).
                  Enrichment fields will be updated and leads re-scored automatically.
                </p>
                <div
                  className="border-2 border-dashed border-border rounded-xl p-8 text-center cursor-pointer hover:border-emerald-700/50 hover:bg-emerald-900/10 transition-colors"
                  onClick={() => document.getElementById('csv-file-input')?.click()}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={async (e) => {
                    e.preventDefault()
                    const file = e.dataTransfer.files[0]
                    if (!file) return
                    setCsvUploading(true)
                    try {
                      const res = await leadsApi.importCSV(file)
                      setCsvResult(res.data)
                      queryClient.invalidateQueries({ queryKey: ['leads'] })
                    } catch (err: any) {
                      toast.error(err?.response?.data?.error ?? 'Upload failed')
                    } finally {
                      setCsvUploading(false)
                    }
                  }}
                >
                  <input
                    id="csv-file-input"
                    type="file"
                    accept=".csv"
                    className="hidden"
                    onChange={async (e) => {
                      const file = e.target.files?.[0]
                      if (!file) return
                      setCsvUploading(true)
                      try {
                        const res = await leadsApi.importCSV(file)
                        setCsvResult(res.data)
                        queryClient.invalidateQueries({ queryKey: ['leads'] })
                      } catch (err: any) {
                        toast.error(err?.response?.data?.error ?? 'Upload failed')
                      } finally {
                        setCsvUploading(false)
                      }
                    }}
                  />
                  {csvUploading ? (
                    <div className="space-y-2">
                      <RefreshCw className="w-8 h-8 text-emerald-400 mx-auto animate-spin" />
                      <p className="text-sm text-slate-400">Importing...</p>
                    </div>
                  ) : (
                    <div className="space-y-2">
                      <Upload className="w-8 h-8 text-slate-500 mx-auto" />
                      <p className="text-sm text-slate-300">Drop CSV here or click to browse</p>
                      <p className="text-xs text-slate-500">Exported directly from Clay</p>
                    </div>
                  )}
                </div>
              </>
            ) : (
              <div className="space-y-4">
                <div className={`flex items-center gap-3 p-3 rounded-xl ${csvResult.updated > 0 ? 'bg-emerald-900/20 border border-emerald-700/30' : 'bg-surface-2 border border-border'}`}>
                  {csvResult.updated > 0
                    ? <CheckCircle className="w-5 h-5 text-emerald-400 flex-shrink-0" />
                    : <AlertCircle className="w-5 h-5 text-amber-400 flex-shrink-0" />
                  }
                  <p className="text-sm text-slate-200">{csvResult.summary}</p>
                </div>
                <div className="grid grid-cols-2 gap-3">
                  <div className="bg-surface-2 rounded-xl p-3 text-center">
                    <p className="text-2xl font-bold text-emerald-400">{csvResult.updated}</p>
                    <p className="text-xs text-slate-500 mt-0.5">Leads Updated</p>
                  </div>
                  <div className="bg-surface-2 rounded-xl p-3 text-center">
                    <p className={`text-2xl font-bold ${csvResult.not_found > 0 ? 'text-amber-400' : 'text-slate-400'}`}>{csvResult.not_found}</p>
                    <p className="text-xs text-slate-500 mt-0.5">Not Matched</p>
                  </div>
                </div>
                {csvResult.updated > 0 && (
                  <p className="text-xs text-slate-500 text-center">
                    Re-scoring {csvResult.updated} leads in background — scores will update shortly.
                  </p>
                )}
              </div>
            )}

            <div className="flex justify-end gap-2">
              {csvResult && (
                <button onClick={() => setCsvResult(null)} className="btn-ghost text-sm">
                  Import Another
                </button>
              )}
              <button onClick={() => { setCsvModalOpen(false); setCsvResult(null) }} className="btn-secondary text-sm">
                {csvResult ? 'Done' : 'Cancel'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
