import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Calendar, ExternalLink, FileText, ChevronDown } from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import ScoreBadge from '../components/common/ScoreBadge'
import { BookingStatusBadge } from '../components/common/StatusBadge'
import Modal from '../components/common/Modal'
import { bookingsApi } from '../api'
import type { Booking, LeadTier } from '../types'

export default function BookingsPage() {
  const queryClient = useQueryClient()
  const [statusFilter, setStatusFilter] = useState('all')
  const [prepModal, setPrepModal] = useState<Booking | null>(null)

  const { data, isLoading } = useQuery({
    queryKey: ['bookings', { status: statusFilter }],
    queryFn: () => bookingsApi.list({ status: statusFilter === 'all' ? undefined : statusFilter }),
  })

  const updateStatusMutation = useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) =>
      bookingsApi.updateStatus(id, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bookings'] })
      toast.success('Booking status updated')
    },
  })

  const bookings = data?.data.bookings ?? []

  const upcoming = bookings.filter((b) => b.status === 'scheduled').length
  const completed = bookings.filter((b) => b.status === 'completed').length

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Demo Bookings"
        subtitle={`${upcoming} upcoming · ${completed} completed`}
      />

      <div className="flex-1 p-6 space-y-5 overflow-y-auto">
        {/* Stats */}
        <div className="grid grid-cols-4 gap-4">
          {[
            { label: 'Upcoming', value: upcoming, color: 'text-indigo-400' },
            { label: 'Completed', value: completed, color: 'text-green-400' },
            { label: 'No Shows', value: bookings.filter((b) => b.status === 'no_show').length, color: 'text-red-400' },
            { label: 'Total', value: bookings.length, color: 'text-white' },
          ].map(({ label, value, color }) => (
            <div key={label} className="card p-4">
              <p className="text-xs text-slate-500">{label}</p>
              <p className={`text-2xl font-bold mt-1 ${color}`}>{value}</p>
            </div>
          ))}
        </div>

        {/* Filter */}
        <div className="flex gap-2">
          {['all', 'scheduled', 'completed', 'no_show', 'cancelled'].map((s) => (
            <button
              key={s}
              onClick={() => setStatusFilter(s)}
              className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
                statusFilter === s
                  ? 'bg-indigo-600 text-white'
                  : 'text-slate-400 hover:text-slate-200 border border-border hover:border-border-2'
              }`}
            >
              {s === 'all' ? 'All' : s.replace('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase())}
            </button>
          ))}
        </div>

        {/* Bookings table */}
        <div className="card overflow-hidden">
          <table className="w-full">
            <thead>
              <tr className="border-b border-border">
                {['Lead', 'Company', 'Meeting Time', 'SDR', 'Status', 'HubSpot', 'Actions'].map((h) => (
                  <th
                    key={h}
                    className="px-4 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider"
                  >
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-border/50">
              {isLoading &&
                Array.from({ length: 3 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 7 }).map((_, j) => (
                      <td key={j} className="px-4 py-4">
                        <div className="shimmer h-4 rounded w-full" />
                      </td>
                    ))}
                  </tr>
                ))}

              {!isLoading && bookings.length === 0 && (
                <tr>
                  <td colSpan={7} className="px-4 py-12 text-center text-slate-500">
                    No bookings found.
                  </td>
                </tr>
              )}

              {!isLoading &&
                bookings.map((booking) => {
                  const meetingDate = new Date(booking.meeting_time)
                  const isUpcoming = booking.status === 'scheduled' && meetingDate > new Date()
                  const isPast = meetingDate < new Date()

                  return (
                    <tr key={booking.id} className="hover:bg-surface-2/50 transition-colors">
                      <td className="px-4 py-4">
                        <div className="flex items-center gap-3">
                          <div className="w-8 h-8 rounded-full bg-gradient-to-br from-indigo-600 to-indigo-800 flex items-center justify-center text-xs font-bold text-white flex-shrink-0">
                            {booking.lead?.name?.split(' ').map((n) => n[0]).join('').slice(0, 2)}
                          </div>
                          <div>
                            <p className="text-sm font-medium text-white">{booking.lead?.name}</p>
                            <p className="text-xs text-slate-500">{booking.lead?.title}</p>
                          </div>
                        </div>
                      </td>
                      <td className="px-4 py-4">
                        <p className="text-sm text-slate-300">{booking.lead?.company}</p>
                        {booking.lead && (
                          <div className="mt-1">
                            <ScoreBadge
                              score={booking.lead.score}
                              tier={booking.lead.tier as LeadTier}
                              size="sm"
                            />
                          </div>
                        )}
                      </td>
                      <td className="px-4 py-4">
                        <div className="flex items-center gap-2">
                          <Calendar
                            className={`w-4 h-4 ${isUpcoming ? 'text-indigo-400' : 'text-slate-500'}`}
                          />
                          <div>
                            <p className={`text-sm font-medium ${isUpcoming ? 'text-indigo-300' : 'text-slate-300'}`}>
                              {meetingDate.toLocaleDateString('en-IN', {
                                weekday: 'short',
                                day: 'numeric',
                                month: 'short',
                              })}
                            </p>
                            <p className="text-xs text-slate-500">
                              {meetingDate.toLocaleTimeString('en-IN', {
                                hour: '2-digit',
                                minute: '2-digit',
                              })}
                            </p>
                          </div>
                        </div>
                      </td>
                      <td className="px-4 py-4">
                        {booking.sdr_user ? (
                          <div className="flex items-center gap-2">
                            <div className="w-6 h-6 rounded-full bg-indigo-600 flex items-center justify-center text-xs font-bold text-white">
                              {booking.sdr_user.initials}
                            </div>
                            <span className="text-xs text-slate-400">{booking.sdr_user.name}</span>
                          </div>
                        ) : (
                          <span className="text-xs text-slate-600">Unassigned</span>
                        )}
                      </td>
                      <td className="px-4 py-4">
                        <BookingStatusBadge status={booking.status} />
                      </td>
                      <td className="px-4 py-4">
                        {booking.hubspot_deal_id ? (
                          <span className="text-xs text-indigo-400 font-mono">
                            {booking.hubspot_deal_id}
                          </span>
                        ) : (
                          <span className="text-xs text-slate-600">—</span>
                        )}
                      </td>
                      <td className="px-4 py-4">
                        <div className="flex items-center gap-1.5">
                          {booking.meeting_prep && (
                            <button
                              onClick={() => setPrepModal(booking)}
                              title="Meeting Prep"
                              className="p-1.5 rounded-lg hover:bg-surface text-slate-400 hover:text-amber-400 transition-colors"
                            >
                              <FileText className="w-3.5 h-3.5" />
                            </button>
                          )}
                          {booking.calendly_url && (
                            <a
                              href={booking.calendly_url}
                              target="_blank"
                              rel="noopener noreferrer"
                              title="Join Meeting"
                              className="p-1.5 rounded-lg hover:bg-surface text-slate-400 hover:text-indigo-400 transition-colors"
                            >
                              <ExternalLink className="w-3.5 h-3.5" />
                            </a>
                          )}
                          {booking.status === 'scheduled' && (
                            <div className="relative group">
                              <button className="p-1.5 rounded-lg hover:bg-surface text-slate-400 hover:text-slate-200 transition-colors">
                                <ChevronDown className="w-3.5 h-3.5" />
                              </button>
                              <div className="absolute right-0 top-full mt-1 bg-surface-2 border border-border rounded-xl shadow-xl z-10 hidden group-hover:block min-w-32">
                                {['completed', 'no_show', 'cancelled'].map((s) => (
                                  <button
                                    key={s}
                                    onClick={() => updateStatusMutation.mutate({ id: booking.id, status: s })}
                                    className="w-full text-left px-3 py-2 text-xs text-slate-400 hover:text-slate-200 hover:bg-surface transition-colors first:rounded-t-xl last:rounded-b-xl capitalize"
                                  >
                                    Mark {s.replace('_', ' ')}
                                  </button>
                                ))}
                              </div>
                            </div>
                          )}
                        </div>
                      </td>
                    </tr>
                  )
                })}
            </tbody>
          </table>
        </div>
      </div>

      {/* Meeting Prep Modal */}
      <Modal
        isOpen={!!prepModal}
        onClose={() => setPrepModal(null)}
        title={`Meeting Prep — ${prepModal?.lead?.name} · ${prepModal?.lead?.company}`}
        size="md"
      >
        {prepModal && (
          <div className="space-y-4">
            <div className="bg-surface-2 border border-border rounded-xl p-4">
              <p className="text-xs text-slate-500 mb-2">AI-GENERATED PREP BRIEF</p>
              <p className="text-sm text-slate-300 leading-relaxed whitespace-pre-wrap">
                {prepModal.meeting_prep}
              </p>
            </div>
            <div className="flex items-center justify-between text-xs text-slate-500">
              <span>Meeting: {new Date(prepModal.meeting_time).toLocaleString('en-IN')}</span>
              {prepModal.hubspot_deal_id && (
                <span>HubSpot: {prepModal.hubspot_deal_id}</span>
              )}
            </div>
          </div>
        )}
      </Modal>
    </div>
  )
}
