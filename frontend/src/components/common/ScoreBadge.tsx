import type { LeadTier } from '../../types'

interface ScoreBadgeProps {
  score: number
  tier: LeadTier
  size?: 'sm' | 'md' | 'lg'
  showPulse?: boolean
}

export default function ScoreBadge({ score, tier, size = 'md', showPulse = false }: ScoreBadgeProps) {
  const config = ({
    HOT: {
      bg: 'bg-red-500/20',
      text: 'text-red-400',
      border: 'border-red-500/40',
      dot: 'bg-red-500',
      label: 'HOT',
    },
    WARM: {
      bg: 'bg-amber-500/20',
      text: 'text-amber-400',
      border: 'border-amber-500/40',
      dot: 'bg-amber-500',
      label: 'WARM',
    },
    COLD: {
      bg: 'bg-slate-700/40',
      text: 'text-slate-400',
      border: 'border-slate-600/40',
      dot: 'bg-slate-500',
      label: 'COLD',
    },
  } as Record<string, { bg: string; text: string; border: string; dot: string; label: string }>)[tier] ?? {
    bg: 'bg-slate-700/40',
    text: 'text-slate-500',
    border: 'border-slate-600/40',
    dot: 'bg-slate-600',
    label: 'NEW',
  }

  const sizes = {
    sm: 'text-xs px-2 py-0.5 gap-1',
    md: 'text-xs px-2.5 py-1 gap-1.5',
    lg: 'text-sm px-3 py-1.5 gap-2',
  }

  return (
    <span
      className={`inline-flex items-center rounded-full border font-semibold ${config.bg} ${config.text} ${config.border} ${sizes[size]} ${showPulse && tier === 'HOT' ? 'hot-pulse' : ''}`}
    >
      <span className={`w-1.5 h-1.5 rounded-full ${config.dot} ${showPulse && tier === 'HOT' ? 'animate-pulse' : ''}`} />
      {score} · {config.label}
    </span>
  )
}

// Standalone tier badge (no score number)
export function TierBadge({ tier }: { tier: LeadTier }) {
  const config = ({
    HOT: { bg: 'bg-red-500/20', text: 'text-red-400', border: 'border-red-500/40' },
    WARM: { bg: 'bg-amber-500/20', text: 'text-amber-400', border: 'border-amber-500/40' },
    COLD: { bg: 'bg-slate-700/40', text: 'text-slate-400', border: 'border-slate-600/40' },
  } as Record<string, { bg: string; text: string; border: string }>)[tier] ?? { bg: 'bg-slate-700/40', text: 'text-slate-500', border: 'border-slate-600/40' }

  return (
    <span className={`badge border ${config.bg} ${config.text} ${config.border}`}>
      {tier}
    </span>
  )
}
