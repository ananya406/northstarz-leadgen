import { useQuery } from '@tanstack/react-query'
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  LineChart,
  Line,
  CartesianGrid,
  FunnelChart,
  Funnel,
  LabelList,
} from 'recharts'
import { TrendingUp, Mail, MessageSquare, Calendar, Flame, Users, Inbox } from 'lucide-react'
import Header from '../components/layout/Header'
import { analyticsApi } from '../api'

const CustomTooltip = ({ active, payload, label }: any) => {
  if (active && payload?.length) {
    return (
      <div className="bg-surface-2 border border-border rounded-xl p-3 text-xs">
        <p className="text-slate-400 mb-2">{label}</p>
        {payload.map((p: any) => (
          <p key={p.dataKey} style={{ color: p.color }}>
            {p.dataKey}: {p.value}
          </p>
        ))}
      </div>
    )
  }
  return null
}

export default function AnalyticsPage() {
  const { data: funnelData } = useQuery({
    queryKey: ['analytics', 'funnel'],
    queryFn: () => analyticsApi.funnel(),
  })

  const { data: metricsData } = useQuery({
    queryKey: ['analytics', 'metrics'],
    queryFn: () => analyticsApi.metrics(),
  })

  const { data: timelineData } = useQuery({
    queryKey: ['analytics', 'timeline'],
    queryFn: () => analyticsApi.timeline(),
  })

  const stages = funnelData?.data.stages ?? []
  const metrics = metricsData?.data
  const timeline = timelineData?.data.timeline ?? []

  const metricCards = metrics
    ? [
        {
          label: 'Total Emails Sent',
          value: metrics.total_sent.toLocaleString(),
          icon: Mail,
          color: 'text-indigo-400',
          bg: 'bg-indigo-500/10',
        },
        {
          label: 'Open Rate',
          value: `${metrics.open_rate.toFixed(1)}%`,
          icon: TrendingUp,
          color: 'text-amber-400',
          bg: 'bg-amber-500/10',
        },
        {
          label: 'Reply Rate',
          value: `${metrics.reply_rate.toFixed(1)}%`,
          icon: MessageSquare,
          color: 'text-blue-400',
          bg: 'bg-blue-500/10',
        },
        {
          label: 'Demos Booked',
          value: metrics.demos_booked,
          icon: Calendar,
          color: 'text-green-400',
          bg: 'bg-green-500/10',
        },
        {
          label: 'HOT Leads',
          value: metrics.hot_leads,
          icon: Flame,
          color: 'text-red-400',
          bg: 'bg-red-500/10',
        },
        {
          label: 'Sourced Today',
          value: metrics.leads_sourced_today,
          icon: Users,
          color: 'text-purple-400',
          bg: 'bg-purple-500/10',
        },
        {
          label: 'Open Replies',
          value: metrics.open_replies,
          icon: Inbox,
          color: 'text-orange-400',
          bg: 'bg-orange-500/10',
        },
        {
          label: 'Booking Rate',
          value: `${metrics.booking_rate.toFixed(1)}%`,
          icon: Calendar,
          color: 'text-emerald-400',
          bg: 'bg-emerald-500/10',
        },
      ]
    : []

  // Funnel bar data for recharts
  const funnelBarData = stages.map((s) => ({
    name: s.name,
    count: s.count,
    pct: s.percentage,
  }))

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Analytics"
        subtitle="Full funnel: sourced → enriched → scored → approved → replied → booked"
      />

      <div className="flex-1 p-6 space-y-6 overflow-y-auto">
        {/* Metrics grid */}
        <div className="grid grid-cols-4 gap-4">
          {metricCards.map(({ label, value, icon: Icon, color, bg }) => (
            <div key={label} className="card p-4 flex items-center gap-4">
              <div className={`w-10 h-10 rounded-xl ${bg} flex items-center justify-center flex-shrink-0`}>
                <Icon className={`w-5 h-5 ${color}`} />
              </div>
              <div>
                <p className="text-xs text-slate-500">{label}</p>
                <p className={`text-xl font-bold ${color} mt-0.5`}>{value}</p>
              </div>
            </div>
          ))}
        </div>

        {/* Funnel + Timeline row */}
        <div className="grid grid-cols-2 gap-5">
          {/* Conversion Funnel */}
          <div className="card p-5">
            <h3 className="text-sm font-semibold text-white mb-5">Conversion Funnel</h3>
            <div className="space-y-3">
              {stages.map((stage, i) => {
                const colors = [
                  'bg-indigo-500',
                  'bg-blue-500',
                  'bg-violet-500',
                  'bg-purple-500',
                  'bg-green-500',
                  'bg-emerald-500',
                ]
                return (
                  <div key={stage.name}>
                    <div className="flex items-center justify-between mb-1.5">
                      <span className="text-xs text-slate-400">{stage.name}</span>
                      <div className="flex items-center gap-3">
                        <span className="text-xs font-medium text-slate-300">
                          {stage.count.toLocaleString()}
                        </span>
                        <span className="text-xs text-slate-500 w-12 text-right">
                          {stage.percentage.toFixed(1)}%
                        </span>
                      </div>
                    </div>
                    <div className="h-2.5 bg-surface-2 rounded-full overflow-hidden">
                      <div
                        className={`h-full ${colors[i] ?? 'bg-indigo-500'} rounded-full transition-all duration-700`}
                        style={{ width: `${stage.percentage}%` }}
                      />
                    </div>
                  </div>
                )
              })}
            </div>
          </div>

          {/* Daily activity */}
          <div className="card p-5">
            <h3 className="text-sm font-semibold text-white mb-5">Daily Activity (8 days)</h3>
            <ResponsiveContainer width="100%" height={200}>
              <LineChart data={timeline} margin={{ top: 5, right: 10, left: -20, bottom: 5 }}>
                <CartesianGrid strokeDasharray="3 3" stroke="#2a2a3d" />
                <XAxis
                  dataKey="date"
                  tick={{ fill: '#64748b', fontSize: 11 }}
                  axisLine={false}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fill: '#64748b', fontSize: 11 }}
                  axisLine={false}
                  tickLine={false}
                />
                <Tooltip content={<CustomTooltip />} />
                <Line
                  type="monotone"
                  dataKey="sourced"
                  stroke="#6366f1"
                  strokeWidth={2}
                  dot={{ fill: '#6366f1', r: 3 }}
                  name="Sourced"
                />
                <Line
                  type="monotone"
                  dataKey="sent"
                  stroke="#3b82f6"
                  strokeWidth={2}
                  dot={{ fill: '#3b82f6', r: 3 }}
                  name="Sent"
                />
                <Line
                  type="monotone"
                  dataKey="replied"
                  stroke="#10b981"
                  strokeWidth={2}
                  dot={{ fill: '#10b981', r: 3 }}
                  name="Replied"
                />
              </LineChart>
            </ResponsiveContainer>
            <div className="flex gap-4 mt-3 justify-center">
              {[
                { color: '#6366f1', label: 'Sourced' },
                { color: '#3b82f6', label: 'Sent' },
                { color: '#10b981', label: 'Replied' },
              ].map(({ color, label }) => (
                <div key={label} className="flex items-center gap-1.5 text-xs text-slate-500">
                  <span className="w-2 h-2 rounded-full" style={{ background: color }} />
                  {label}
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Stage breakdown bars */}
        <div className="card p-5">
          <h3 className="text-sm font-semibold text-white mb-5">Stage Count Breakdown</h3>
          <ResponsiveContainer width="100%" height={200}>
            <BarChart data={funnelBarData} margin={{ top: 5, right: 10, left: -20, bottom: 5 }}>
              <CartesianGrid strokeDasharray="3 3" stroke="#2a2a3d" vertical={false} />
              <XAxis
                dataKey="name"
                tick={{ fill: '#64748b', fontSize: 11 }}
                axisLine={false}
                tickLine={false}
              />
              <YAxis
                tick={{ fill: '#64748b', fontSize: 11 }}
                axisLine={false}
                tickLine={false}
              />
              <Tooltip content={<CustomTooltip />} />
              <Bar dataKey="count" fill="#6366f1" radius={[4, 4, 0, 0]} name="Count" />
            </BarChart>
          </ResponsiveContainer>
        </div>

        {/* n8n Workflow Status */}
        <div className="card p-5">
          <h3 className="text-sm font-semibold text-white mb-4">n8n Workflow Status</h3>
          <div className="grid grid-cols-5 gap-3">
            {[
              { name: 'Lead Sourcing', schedule: 'Daily 8 AM IST', status: 'active', color: 'text-green-400', bg: 'bg-green-500/10' },
              { name: 'Enrichment + Scoring', schedule: 'Per lead trigger', status: 'active', color: 'text-green-400', bg: 'bg-green-500/10' },
              { name: 'Outreach Sequence', schedule: 'Campaign trigger', status: 'active', color: 'text-green-400', bg: 'bg-green-500/10' },
              { name: 'Reply Handler', schedule: 'Instantly webhook', status: 'active', color: 'text-green-400', bg: 'bg-green-500/10' },
              { name: 'Demo Booking', schedule: 'Calendly webhook', status: 'pending', color: 'text-amber-400', bg: 'bg-amber-500/10' },
            ].map(({ name, schedule, status, color, bg }) => (
              <div key={name} className="bg-surface-2 rounded-xl p-3 border border-border">
                <div className={`inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-xs font-medium mb-2 ${bg} ${color}`}>
                  <span className={`w-1.5 h-1.5 rounded-full ${status === 'active' ? 'bg-green-500 animate-pulse' : 'bg-amber-500'}`} />
                  {status}
                </div>
                <p className="text-xs font-medium text-slate-200">{name}</p>
                <p className="text-xs text-slate-500 mt-1">{schedule}</p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
