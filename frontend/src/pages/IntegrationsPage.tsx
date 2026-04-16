import { useQuery } from '@tanstack/react-query'
import { CheckCircle, XCircle, AlertCircle, ExternalLink } from 'lucide-react'
import api from '../api/client'

interface IntegrationStatus {
  connected: boolean
  key_prefix?: string
  webhook?: boolean
}

interface StatusResponse {
  phantombuster: IntegrationStatus
  signal_hire: IntegrationStatus
  clay: IntegrationStatus
  instantly: IntegrationStatus
  hubspot: IntegrationStatus
  calendly: IntegrationStatus
  slack: IntegrationStatus
}

const integrationMeta: Record<
  string,
  { label: string; description: string; setupUrl: string; required: boolean }
> = {
  phantombuster: {
    label: 'Phantombuster',
    description: 'LinkedIn Sales Navigator scraping — sources leads daily at 8AM IST',
    setupUrl: 'https://app.phantombuster.com',
    required: true,
  },
  signal_hire: {
    label: 'Signal Hire',
    description: 'Email enrichment by LinkedIn URL — runs on every new lead',
    setupUrl: 'https://www.signalhire.com',
    required: true,
  },
  clay: {
    label: 'Clay',
    description: 'Lead enrichment, AI scoring, and email generation via Claygent',
    setupUrl: 'https://app.clay.com',
    required: true,
  },
  instantly: {
    label: 'Instantly',
    description: 'Outbound email sending + reply tracking',
    setupUrl: 'https://app.instantly.ai',
    required: false,
  },
  hubspot: {
    label: 'HubSpot',
    description: 'CRM sync — creates deals when leads become interested',
    setupUrl: 'https://app.hubspot.com',
    required: false,
  },
  calendly: {
    label: 'Calendly',
    description: 'Demo booking — webhook fires when a lead books a meeting',
    setupUrl: 'https://calendly.com',
    required: false,
  },
  slack: {
    label: 'Slack',
    description: 'Real-time alerts — HOT replies, demo booked, daily sourcing summary',
    setupUrl: 'https://slack.com',
    required: false,
  },
}

const n8nWorkflows = [
  { id: 1, name: 'Lead Sourcing', file: 'workflow1_lead_sourcing.json', needs: 'Phantombuster agent ID (hardcoded: 7369249021927315)', status: 'ready' },
  { id: 3, name: 'Outreach Sequence', file: 'workflow3_outreach_sequence.json', needs: 'INSTANTLY_API_KEY + INSTANTLY_CAMPAIGN_ID', status: 'needs_key' },
  { id: 4, name: 'Reply Handler', file: 'workflow4_reply_handler.json', needs: 'Configure webhook in Instantly → Settings → Webhooks', status: 'needs_config' },
  { id: 5, name: 'Demo Booking', file: 'workflow5_demo_booking.json', needs: 'Configure webhook in Calendly → Integrations → Webhooks', status: 'needs_config' },
]

export default function IntegrationsPage() {
  const { data, isLoading, error } = useQuery({
    queryKey: ['integrations', 'status'],
    queryFn: () => api.get<StatusResponse>('/integrations/status'),
    refetchInterval: 30_000,
  })

  const status = data?.data

  const connected = Object.values(status || {}).filter((s) => s.connected).length
  const total = Object.keys(integrationMeta).length

  return (
    <div className="p-6 max-w-4xl mx-auto space-y-8">
      <div>
        <h1 className="text-xl font-bold text-white">Integrations</h1>
        <p className="text-slate-400 text-sm mt-1">
          {isLoading ? 'Checking...' : `${connected}/${total} connected`}
        </p>
      </div>

      {/* Integration Cards */}
      <div className="grid gap-4">
        {Object.entries(integrationMeta).map(([key, meta]) => {
          const s = status?.[key as keyof StatusResponse]
          const isConnected = s?.connected ?? false

          return (
            <div
              key={key}
              className={`bg-surface border rounded-xl p-4 flex items-start gap-4 ${
                isConnected ? 'border-border' : meta.required ? 'border-red-800/40' : 'border-border'
              }`}
            >
              <div className="mt-0.5 flex-shrink-0">
                {isLoading ? (
                  <AlertCircle className="w-5 h-5 text-slate-500" />
                ) : isConnected ? (
                  <CheckCircle className="w-5 h-5 text-emerald-400" />
                ) : (
                  <XCircle className={`w-5 h-5 ${meta.required ? 'text-red-400' : 'text-slate-500'}`} />
                )}
              </div>

              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2 flex-wrap">
                  <span className="font-medium text-white text-sm">{meta.label}</span>
                  {meta.required && !isConnected && (
                    <span className="text-xs bg-red-900/40 text-red-400 px-1.5 py-0.5 rounded font-medium">
                      Required
                    </span>
                  )}
                  {isConnected && s?.key_prefix && (
                    <span className="text-xs text-slate-500 font-mono">{s.key_prefix}</span>
                  )}
                </div>
                <p className="text-xs text-slate-400 mt-0.5">{meta.description}</p>

                {!isConnected && (
                  <p className="text-xs text-slate-500 mt-1.5">
                    Add key to{' '}
                    <span className="font-mono text-slate-400">backend/.env</span>
                    {' → '}
                    <span className="font-mono text-slate-400">
                      {key.toUpperCase().replace(/-/g, '_')}_API_KEY
                    </span>
                    {' then restart backend'}
                  </p>
                )}
              </div>

              <a
                href={meta.setupUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="flex-shrink-0 text-slate-500 hover:text-slate-300 transition-colors"
                title={`Open ${meta.label}`}
              >
                <ExternalLink className="w-4 h-4" />
              </a>
            </div>
          )
        })}
      </div>

      {error && (
        <p className="text-red-400 text-sm">Could not load integration status — is the backend running?</p>
      )}

      {/* n8n Workflows */}
      <div>
        <h2 className="text-base font-semibold text-white mb-3">n8n Workflows</h2>
        <p className="text-slate-400 text-xs mb-4">
          Import each JSON from <span className="font-mono text-slate-300">northstarz-leadgen/n8n/</span> into your local n8n instance at{' '}
          <a href="http://localhost:5678" target="_blank" rel="noopener noreferrer" className="text-indigo-400 hover:underline">
            localhost:5678
          </a>
        </p>
        <div className="divide-y divide-border border border-border rounded-xl overflow-hidden">
          {n8nWorkflows.map((wf) => (
            <div key={wf.id} className="flex items-start gap-3 p-3.5 bg-surface">
              <div className="w-6 h-6 rounded-full bg-indigo-600/20 flex items-center justify-center flex-shrink-0 mt-0.5">
                <span className="text-xs font-bold text-indigo-400">{wf.id}</span>
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2">
                  <span className="text-sm font-medium text-slate-200">{wf.name}</span>
                  <span
                    className={`text-xs px-1.5 py-0.5 rounded font-medium ${
                      wf.status === 'ready'
                        ? 'bg-emerald-900/40 text-emerald-400'
                        : wf.status === 'needs_key'
                        ? 'bg-amber-900/40 text-amber-400'
                        : 'bg-slate-800 text-slate-400'
                    }`}
                  >
                    {wf.status === 'ready' ? 'Ready to import' : wf.status === 'needs_key' ? 'Needs API key' : 'Needs config'}
                  </span>
                </div>
                <p className="text-xs text-slate-500 mt-0.5">{wf.file}</p>
                <p className="text-xs text-slate-400 mt-0.5">{wf.needs}</p>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* What to do next */}
      <div className="bg-indigo-950/30 border border-indigo-800/30 rounded-xl p-4">
        <p className="text-sm font-semibold text-indigo-300 mb-2">What to do next</p>
        <ol className="space-y-1.5 text-xs text-slate-400 list-decimal list-inside">
          <li>Run <span className="font-mono text-slate-300">npx n8n</span> in a terminal to start n8n at localhost:5678</li>
          <li>Import all 4 workflow JSONs from the <span className="font-mono text-slate-300">n8n/</span> folder</li>
          <li>In n8n Settings → Environment Variables: set <span className="font-mono text-slate-300">SLACK_WEBHOOK_URL</span>, <span className="font-mono text-slate-300">INSTANTLY_API_KEY</span>, <span className="font-mono text-slate-300">INSTANTLY_CAMPAIGN_ID</span></li>
          <li>Activate all 4 workflows</li>
          <li>Get Instantly API key → add to <span className="font-mono text-slate-300">backend/.env</span> → restart backend</li>
          <li>Get Slack webhook → add to both <span className="font-mono text-slate-300">backend/.env</span> and n8n env vars</li>
          <li>Clay table: follow <span className="font-mono text-slate-300">CLAY_SETUP_GUIDE.md</span> — add automation to POST to <span className="font-mono text-slate-300">localhost:8080/webhooks/clay</span> when score ≥ 70</li>
        </ol>
      </div>
    </div>
  )
}
