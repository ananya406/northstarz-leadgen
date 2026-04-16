import type { LeadStatus, ReplyClassification } from '../../types'

const statusConfig: Record<string, { bg: string; text: string; label: string }> = {
  new: { bg: 'bg-indigo-500/20', text: 'text-indigo-400', label: 'New' },
  contacted: { bg: 'bg-blue-500/20', text: 'text-blue-400', label: 'Contacted' },
  replied: { bg: 'bg-purple-500/20', text: 'text-purple-400', label: 'Replied' },
  interested: { bg: 'bg-green-500/20', text: 'text-green-400', label: 'Interested' },
  demo_booked: { bg: 'bg-emerald-500/20', text: 'text-emerald-400', label: 'Demo Booked' },
  disqualified: { bg: 'bg-red-900/30', text: 'text-red-500', label: 'Disqualified' },
  nurture: { bg: 'bg-orange-500/20', text: 'text-orange-400', label: 'Nurture' },
}

export function LeadStatusBadge({ status }: { status: LeadStatus }) {
  const cfg = statusConfig[status] ?? statusConfig.new
  return <span className={`badge ${cfg.bg} ${cfg.text}`}>{cfg.label}</span>
}

const classificationConfig: Record<ReplyClassification, { bg: string; text: string; icon: string }> = {
  INTERESTED: { bg: 'bg-green-500/20', text: 'text-green-400', icon: '🟢' },
  NOT_INTERESTED: { bg: 'bg-red-900/30', text: 'text-red-400', icon: '🔴' },
  OBJECTION: { bg: 'bg-amber-500/20', text: 'text-amber-400', icon: '🟡' },
  OOO: { bg: 'bg-slate-700/40', text: 'text-slate-400', icon: '🏖️' },
  WRONG_PERSON: { bg: 'bg-purple-500/20', text: 'text-purple-400', icon: '👤' },
  REQUEST_FOR_INFO: { bg: 'bg-blue-500/20', text: 'text-blue-400', icon: 'ℹ️' },
  UNSUBSCRIBE: { bg: 'bg-red-900/30', text: 'text-red-500', icon: '🚫' },
}

export function ClassificationBadge({ classification }: { classification: ReplyClassification }) {
  const cfg = classificationConfig[classification]
  return (
    <span className={`badge ${cfg.bg} ${cfg.text}`}>
      {cfg.icon} {classification.replace('_', ' ')}
    </span>
  )
}

const emailStatusConfig: Record<string, { bg: string; text: string; label: string }> = {
  draft: { bg: 'bg-slate-700/40', text: 'text-slate-400', label: 'Draft' },
  approved: { bg: 'bg-indigo-500/20', text: 'text-indigo-400', label: 'Approved' },
  sent: { bg: 'bg-blue-500/20', text: 'text-blue-400', label: 'Sent' },
  opened: { bg: 'bg-green-500/20', text: 'text-green-400', label: 'Opened' },
  clicked: { bg: 'bg-emerald-500/20', text: 'text-emerald-400', label: 'Clicked' },
}

export function EmailStatusBadge({ status }: { status: string }) {
  const cfg = emailStatusConfig[status] ?? emailStatusConfig.draft
  return <span className={`badge ${cfg.bg} ${cfg.text}`}>{cfg.label}</span>
}

const bookingStatusConfig: Record<string, { bg: string; text: string; label: string }> = {
  scheduled: { bg: 'bg-indigo-500/20', text: 'text-indigo-400', label: 'Scheduled' },
  completed: { bg: 'bg-green-500/20', text: 'text-green-400', label: 'Completed' },
  no_show: { bg: 'bg-red-900/30', text: 'text-red-400', label: 'No Show' },
  cancelled: { bg: 'bg-slate-700/40', text: 'text-slate-400', label: 'Cancelled' },
}

export function BookingStatusBadge({ status }: { status: string }) {
  const cfg = bookingStatusConfig[status] ?? bookingStatusConfig.scheduled
  return <span className={`badge ${cfg.bg} ${cfg.text}`}>{cfg.label}</span>
}
