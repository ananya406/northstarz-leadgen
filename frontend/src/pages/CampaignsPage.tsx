import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Rocket, Pause, Plus, Mail, Eye, MessageSquare, Calendar } from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import Modal from '../components/common/Modal'
import { campaignsApi } from '../api'
import type { Campaign } from '../types'

const statusConfig: Record<string, { bg: string; text: string; dot: string }> = {
  draft: { bg: 'bg-slate-700/40', text: 'text-slate-400', dot: 'bg-slate-500' },
  active: { bg: 'bg-green-500/10', text: 'text-green-400', dot: 'bg-green-500' },
  paused: { bg: 'bg-amber-500/10', text: 'text-amber-400', dot: 'bg-amber-500' },
  completed: { bg: 'bg-indigo-500/10', text: 'text-indigo-400', dot: 'bg-indigo-500' },
}

export default function CampaignsPage() {
  const queryClient = useQueryClient()
  const [createModalOpen, setCreateModalOpen] = useState(false)
  const [newCampaignName, setNewCampaignName] = useState('')

  const { data, isLoading } = useQuery({
    queryKey: ['campaigns'],
    queryFn: () => campaignsApi.list(),
  })

  const launchMutation = useMutation({
    mutationFn: (id: number) => campaignsApi.launch(id),
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      toast.success(res.data.message)
    },
    onError: () => toast.error('Failed to launch campaign'),
  })

  const pauseMutation = useMutation({
    mutationFn: (id: number) => campaignsApi.pause(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      toast.success('Campaign paused')
    },
  })

  const createMutation = useMutation({
    mutationFn: () => campaignsApi.create(newCampaignName, []),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['campaigns'] })
      setCreateModalOpen(false)
      setNewCampaignName('')
      toast.success('Campaign created')
    },
  })

  const campaigns = data?.data.campaigns ?? []

  const active = campaigns.filter((c) => c.status === 'active').length
  const draft = campaigns.filter((c) => c.status === 'draft').length

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Campaigns"
        subtitle={`${active} active · ${draft} draft`}
        actions={
          <button
            onClick={() => setCreateModalOpen(true)}
            className="btn-primary flex items-center gap-2"
          >
            <Plus className="w-4 h-4" />
            New Campaign
          </button>
        }
      />

      <div className="flex-1 p-6 space-y-5 overflow-y-auto">
        {/* Stats */}
        <div className="grid grid-cols-4 gap-4">
          {[
            { label: 'Active', value: active, color: 'text-green-400' },
            { label: 'Draft', value: draft, color: 'text-slate-400' },
            { label: 'Total Sent', value: campaigns.reduce((s, c) => s + c.sent_count, 0), color: 'text-blue-400' },
            { label: 'Demos Booked', value: campaigns.reduce((s, c) => s + c.booked_count, 0), color: 'text-emerald-400' },
          ].map(({ label, value, color }) => (
            <div key={label} className="card p-4">
              <p className="text-xs text-slate-500">{label}</p>
              <p className={`text-2xl font-bold mt-1 ${color}`}>{value}</p>
            </div>
          ))}
        </div>

        {/* Campaign cards */}
        <div className="space-y-4">
          {isLoading &&
            Array.from({ length: 3 }).map((_, i) => (
              <div key={i} className="shimmer h-32 rounded-xl" />
            ))}

          {!isLoading && campaigns.length === 0 && (
            <div className="card p-12 text-center text-slate-500">
              <Rocket className="w-10 h-10 mx-auto mb-3 text-slate-600" />
              <p className="text-sm">No campaigns yet.</p>
              <button
                onClick={() => setCreateModalOpen(true)}
                className="btn-primary mt-4"
              >
                Create your first campaign
              </button>
            </div>
          )}

          {!isLoading &&
            campaigns.map((campaign) => {
              const cfg = statusConfig[campaign.status] ?? statusConfig.draft
              const openRate =
                campaign.sent_count > 0
                  ? ((campaign.open_count / campaign.sent_count) * 100).toFixed(0)
                  : '0'
              const replyRate =
                campaign.sent_count > 0
                  ? ((campaign.reply_count / campaign.sent_count) * 100).toFixed(0)
                  : '0'

              return (
                <div key={campaign.id} className="card p-5 hover:border-border-2 transition-colors">
                  <div className="flex items-start justify-between mb-4">
                    <div className="flex-1">
                      <div className="flex items-center gap-3 mb-1">
                        <h3 className="text-base font-semibold text-white">{campaign.name}</h3>
                        <span
                          className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium ${cfg.bg} ${cfg.text}`}
                        >
                          <span className={`w-1.5 h-1.5 rounded-full ${cfg.dot} ${campaign.status === 'active' ? 'animate-pulse' : ''}`} />
                          {campaign.status.charAt(0).toUpperCase() + campaign.status.slice(1)}
                        </span>
                      </div>
                      <p className="text-xs text-slate-500">
                        Created by {campaign.created_by?.name} ·{' '}
                        {new Date(campaign.created_at).toLocaleDateString('en-IN', {
                          day: 'numeric',
                          month: 'short',
                          year: 'numeric',
                        })}
                      </p>
                    </div>

                    {/* Actions */}
                    <div className="flex gap-2">
                      {campaign.status === 'draft' && (
                        <button
                          onClick={() => launchMutation.mutate(campaign.id)}
                          disabled={launchMutation.isPending}
                          className="btn-primary flex items-center gap-2 text-xs"
                        >
                          <Rocket className="w-3.5 h-3.5" />
                          Launch
                        </button>
                      )}
                      {campaign.status === 'active' && (
                        <button
                          onClick={() => pauseMutation.mutate(campaign.id)}
                          className="btn-secondary flex items-center gap-2 text-xs"
                        >
                          <Pause className="w-3.5 h-3.5" />
                          Pause
                        </button>
                      )}
                      {campaign.status === 'paused' && (
                        <button
                          onClick={() => launchMutation.mutate(campaign.id)}
                          className="btn-primary flex items-center gap-2 text-xs"
                        >
                          <Rocket className="w-3.5 h-3.5" />
                          Resume
                        </button>
                      )}
                    </div>
                  </div>

                  {/* Metrics row */}
                  <div className="grid grid-cols-5 gap-3">
                    {[
                      { icon: Eye, label: 'Leads', value: campaign.lead_count, color: 'text-slate-300' },
                      { icon: Mail, label: 'Sent', value: campaign.sent_count, color: 'text-blue-400' },
                      {
                        icon: Eye,
                        label: 'Opens',
                        value: `${campaign.open_count} (${openRate}%)`,
                        color: 'text-amber-400',
                      },
                      {
                        icon: MessageSquare,
                        label: 'Replies',
                        value: `${campaign.reply_count} (${replyRate}%)`,
                        color: 'text-purple-400',
                      },
                      { icon: Calendar, label: 'Booked', value: campaign.booked_count, color: 'text-green-400' },
                    ].map(({ icon: Icon, label, value, color }) => (
                      <div key={label} className="bg-surface-2 rounded-xl p-3">
                        <div className="flex items-center gap-1.5 mb-1">
                          <Icon className="w-3 h-3 text-slate-500" />
                          <span className="text-xs text-slate-500">{label}</span>
                        </div>
                        <p className={`text-sm font-semibold ${color}`}>{value}</p>
                      </div>
                    ))}
                  </div>

                  {/* Progress bar for active campaigns */}
                  {campaign.status === 'active' && campaign.lead_count > 0 && (
                    <div className="mt-4 pt-4 border-t border-border">
                      <div className="flex justify-between text-xs text-slate-500 mb-1.5">
                        <span>Sequence Progress</span>
                        <span>{Math.round((campaign.sent_count / campaign.lead_count) * 100)}% sent</span>
                      </div>
                      <div className="h-1.5 bg-surface-2 rounded-full overflow-hidden">
                        <div
                          className="h-full bg-indigo-500 rounded-full"
                          style={{
                            width: `${Math.min(100, (campaign.sent_count / campaign.lead_count) * 100)}%`,
                          }}
                        />
                      </div>
                    </div>
                  )}
                </div>
              )
            })}
        </div>
      </div>

      {/* Create Campaign Modal */}
      <Modal
        isOpen={createModalOpen}
        onClose={() => setCreateModalOpen(false)}
        title="New Campaign"
        size="sm"
      >
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-400 mb-1.5">
              Campaign Name
            </label>
            <input
              className="input"
              placeholder="e.g. IT CHROs — Q2 2025 Wave 1"
              value={newCampaignName}
              onChange={(e) => setNewCampaignName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && newCampaignName.trim()) createMutation.mutate()
              }}
            />
          </div>
          <p className="text-xs text-slate-500">
            You'll add leads to this campaign after creation.
          </p>
          <div className="flex gap-2">
            <button
              onClick={() => createMutation.mutate()}
              disabled={!newCampaignName.trim() || createMutation.isPending}
              className="flex-1 btn-primary"
            >
              {createMutation.isPending ? 'Creating...' : 'Create Campaign'}
            </button>
            <button onClick={() => setCreateModalOpen(false)} className="btn-secondary">
              Cancel
            </button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
