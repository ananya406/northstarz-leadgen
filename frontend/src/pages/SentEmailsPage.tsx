import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Mail, RefreshCw, CheckCircle, Clock, Send, Edit2, AlertCircle } from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import { emailsApi } from '../api'
import api from '../api/client'
import type { OutreachEmail } from '../types'

const statusConfig: Record<string, { label: string; color: string; icon: string }> = {
  approved: { label: 'Approved — No Email', color: 'text-amber-400 bg-amber-900/20 border-amber-700/30', icon: '⚠️' },
  sent:     { label: 'Sent',                color: 'text-green-400 bg-green-900/20 border-green-700/30',  icon: '✈️' },
  opened:   { label: 'Opened',              color: 'text-indigo-400 bg-indigo-900/20 border-indigo-700/30', icon: '👁️' },
  clicked:  { label: 'Clicked',             color: 'text-blue-400 bg-blue-900/20 border-blue-700/30',     icon: '🖱️' },
}

function ResendModal({ email, onClose }: { email: OutreachEmail; onClose: () => void }) {
  const queryClient = useQueryClient()
  const [leadEmail, setLeadEmail] = useState(email.lead?.email ?? '')
  const [subject, setSubject] = useState(email.subject)
  const [body, setBody] = useState(email.body)

  const mutation = useMutation({
    mutationFn: () =>
      api.post(`/emails/${email.id}/resend`, {
        lead_email: leadEmail,
        subject,
        body,
      }),
    onSuccess: (res: any) => {
      toast.success(res.data?.message ?? 'Email queued for resend ✈️')
      queryClient.invalidateQueries({ queryKey: ['emails', 'sent'] })
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      onClose()
    },
    onError: (e: any) => toast.error(e?.response?.data?.error ?? 'Resend failed'),
  })

  const noEmail = !email.lead?.email

  return (
    <div className="fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center z-50" onClick={onClose}>
      <div
        className="bg-surface border border-border rounded-2xl p-6 w-full max-w-lg space-y-4 max-h-[90vh] overflow-y-auto"
        onClick={(e) => e.stopPropagation()}
      >
        <div>
          <h3 className="text-lg font-bold text-white">
            {noEmail ? 'Add Email & Send' : 'Edit & Resend'}
          </h3>
          <p className="text-sm text-slate-400 mt-1">
            {email.lead?.name} · {email.lead?.company}
          </p>
        </div>

        {noEmail && (
          <div className="flex items-start gap-2 p-3 bg-amber-950/30 border border-amber-700/30 rounded-lg">
            <AlertCircle className="w-4 h-4 text-amber-400 flex-shrink-0 mt-0.5" />
            <p className="text-xs text-amber-300">
              This lead has no email address. Add one below to send — it will be saved to the lead's profile.
            </p>
          </div>
        )}

        <div className="space-y-3">
          <div>
            <label className="text-xs text-slate-500 mb-1 block">
              Recipient Email {noEmail && <span className="text-amber-400">*</span>}
            </label>
            <input
              className="input w-full"
              type="email"
              placeholder="recipient@company.com"
              value={leadEmail}
              onChange={(e) => setLeadEmail(e.target.value)}
            />
          </div>

          <div>
            <label className="text-xs text-slate-500 mb-1 block">Subject</label>
            <input
              className="input w-full"
              value={subject}
              onChange={(e) => setSubject(e.target.value)}
            />
          </div>

          <div>
            <label className="text-xs text-slate-500 mb-1 block">Body</label>
            <textarea
              className="input w-full resize-none text-sm leading-relaxed"
              rows={8}
              value={body}
              onChange={(e) => setBody(e.target.value)}
            />
          </div>
        </div>

        <div className="flex gap-3 pt-2">
          <button onClick={onClose} className="flex-1 btn-secondary">Cancel</button>
          <button
            onClick={() => mutation.mutate()}
            disabled={!leadEmail || mutation.isPending}
            className="flex-1 btn-primary flex items-center justify-center gap-2"
          >
            {mutation.isPending ? (
              <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
            ) : (
              <Send className="w-4 h-4" />
            )}
            {noEmail ? 'Save & Send' : 'Resend'}
          </button>
        </div>
      </div>
    </div>
  )
}

export default function SentEmailsPage() {
  const { data, isLoading, refetch } = useQuery({
    queryKey: ['emails', 'sent'],
    queryFn: () => emailsApi.listSent(),
    refetchInterval: 30_000,
  })

  const [resendEmail, setResendEmail] = useState<OutreachEmail | null>(null)

  const emails: OutreachEmail[] = data?.data.emails ?? []

  const sent = emails.filter(e => ['sent','opened','clicked'].includes(e.status))
  const needsEmail = emails.filter(e => e.status === 'approved' && !e.lead?.email)
  const opened = emails.filter(e => ['opened','clicked'].includes(e.status))

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Sent Emails"
        subtitle={`${emails.length} emails approved or sent`}
        actions={
          <button onClick={() => refetch()} className="btn-ghost">
            <RefreshCw className="w-4 h-4" />
          </button>
        }
      />

      <div className="flex-1 p-6 space-y-4">
        {/* Stats */}
        <div className="grid grid-cols-4 gap-4">
          {[
            { label: 'Total Approved', value: emails.length, icon: CheckCircle, color: 'text-white' },
            { label: 'Sent via Instantly', value: sent.length, icon: Send, color: 'text-green-400' },
            { label: 'Opened', value: opened.length, icon: Mail, color: 'text-indigo-400' },
            { label: 'Needs Email Address', value: needsEmail.length, icon: AlertCircle, color: 'text-amber-400' },
          ].map(({ label, value, icon: Icon, color }) => (
            <div key={label} className="card p-4">
              <div className="flex items-center gap-2 mb-1">
                <Icon className={`w-4 h-4 ${color}`} />
                <p className="text-xs text-slate-500">{label}</p>
              </div>
              <p className={`text-2xl font-bold ${color}`}>{value}</p>
            </div>
          ))}
        </div>

        {needsEmail.length > 0 && (
          <div className="flex items-start gap-3 p-4 bg-amber-950/30 border border-amber-700/30 rounded-xl">
            <AlertCircle className="w-5 h-5 text-amber-400 flex-shrink-0 mt-0.5" />
            <div>
              <p className="text-sm font-medium text-amber-300">{needsEmail.length} leads approved but no email address</p>
              <p className="text-xs text-amber-400/70 mt-1">
                Click "Edit & Send" on each to add an email address manually. Once Clay enriches these leads, emails will be added automatically.
              </p>
            </div>
          </div>
        )}

        {/* Table */}
        <div className="card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead>
                <tr className="border-b border-border">
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Lead</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Subject</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Status</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Sent At</th>
                  <th className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/50">
                {isLoading && Array.from({ length: 5 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 5 }).map((_, j) => (
                      <td key={j} className="px-4 py-4">
                        <div className="shimmer h-4 rounded w-full" />
                      </td>
                    ))}
                  </tr>
                ))}

                {!isLoading && emails.length === 0 && (
                  <tr>
                    <td colSpan={5} className="px-4 py-12 text-center text-slate-500">
                      No emails approved yet. Go to Review Queue to approve emails.
                    </td>
                  </tr>
                )}

                {!isLoading && emails.map((email) => {
                  const cfg = statusConfig[email.status] ?? statusConfig.approved
                  const hasEmail = !!email.lead?.email
                  return (
                    <tr key={email.id} className="hover:bg-surface-2/50 transition-colors">
                      <td className="px-4 py-3.5">
                        <div>
                          <p className="text-sm font-medium text-white">
                            {email.lead?.name ?? `Lead #${email.lead_id}`}
                          </p>
                          <p className={`text-xs mt-0.5 ${hasEmail ? 'text-slate-400' : 'text-amber-500'}`}>
                            {hasEmail ? email.lead!.email : 'No email address'}
                          </p>
                          <p className="text-xs text-slate-600">{email.lead?.company}</p>
                        </div>
                      </td>
                      <td className="px-4 py-3.5">
                        <p className="text-sm text-slate-300 max-w-xs truncate">{email.subject}</p>
                      </td>
                      <td className="px-4 py-3.5">
                        <span className={`inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium border ${cfg.color}`}>
                          {cfg.icon} {cfg.label}
                        </span>
                      </td>
                      <td className="px-4 py-3.5">
                        <span className="text-xs text-slate-400">
                          {email.sent_at
                            ? new Date(email.sent_at).toLocaleString('en-IN', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
                            : '—'}
                        </span>
                      </td>
                      <td className="px-4 py-3.5">
                        <button
                          onClick={() => setResendEmail(email)}
                          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border border-indigo-700/40 text-indigo-400 hover:bg-indigo-900/30 transition-colors"
                        >
                          {hasEmail ? (
                            <><Edit2 className="w-3 h-3" /> Edit & Resend</>
                          ) : (
                            <><AlertCircle className="w-3 h-3 text-amber-400" /> Add Email & Send</>
                          )}
                        </button>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      {resendEmail && (
        <ResendModal email={resendEmail} onClose={() => setResendEmail(null)} />
      )}
    </div>
  )
}
