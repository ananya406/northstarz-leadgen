import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Send, CheckCheck, Zap, RefreshCw, User, Building2, Clock } from 'lucide-react'
import toast from 'react-hot-toast'
import Header from '../components/layout/Header'
import { ClassificationBadge } from '../components/common/StatusBadge'
import { repliesApi } from '../api'
import type { Reply, ReplyClassification } from '../types'

const classificationColors: Record<ReplyClassification, string> = {
  INTERESTED: 'text-green-400 bg-green-500/10 border-green-500/20',
  NOT_INTERESTED: 'text-red-400 bg-red-900/20 border-red-900/30',
  OBJECTION: 'text-amber-400 bg-amber-500/10 border-amber-500/20',
  OOO: 'text-slate-400 bg-slate-700/30 border-slate-600/30',
  WRONG_PERSON: 'text-purple-400 bg-purple-500/10 border-purple-500/20',
  REQUEST_FOR_INFO: 'text-blue-400 bg-blue-500/10 border-blue-500/20',
  UNSUBSCRIBE: 'text-red-500 bg-red-900/20 border-red-900/30',
}

export default function InboxPage() {
  const queryClient = useQueryClient()
  const [selectedReply, setSelectedReply] = useState<Reply | null>(null)
  const [filter, setFilter] = useState<string>('all')
  const [replyBody, setReplyBody] = useState('')
  const [isEditing, setIsEditing] = useState(false)

  const { data, isLoading, refetch } = useQuery({
    queryKey: ['replies', { filter }],
    queryFn: () =>
      repliesApi.list({
        classification: filter === 'all' ? undefined : filter,
      }),
    refetchInterval: 30_000,
  })

  const classifyMutation = useMutation({
    mutationFn: (id: number) => repliesApi.classify(id),
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['replies'] })
      setSelectedReply(res.data)
      toast.success('Reply classified by AI')
    },
  })

  const handleMutation = useMutation({
    mutationFn: (id: number) => repliesApi.handle(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['replies'] })
      if (selectedReply) setSelectedReply({ ...selectedReply, is_handled: true })
      toast.success('Marked as handled')
    },
  })

  const respondMutation = useMutation({
    mutationFn: ({ id, body }: { id: number; body: string }) =>
      repliesApi.respond(id, body),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['replies'] })
      if (selectedReply) setSelectedReply({ ...selectedReply, is_handled: true })
      toast.success('Reply sent successfully')
      setIsEditing(false)
      setReplyBody('')
    },
  })

  const replies = data?.data.replies ?? []
  const unhandledCount = data?.data.unhandled_count ?? 0

  const handleSelectReply = (reply: Reply) => {
    setSelectedReply(reply)
    setReplyBody(reply.suggested_reply || '')
    setIsEditing(false)
  }

  const filters = [
    { label: 'All', value: 'all' },
    { label: '🟢 Interested', value: 'INTERESTED' },
    { label: '🟡 Objection', value: 'OBJECTION' },
    { label: '🏖️ OOO', value: 'OOO' },
    { label: 'ℹ️ Info Request', value: 'REQUEST_FOR_INFO' },
  ]

  return (
    <div className="flex flex-col h-full">
      <Header
        title="Outreach Inbox"
        subtitle={`${unhandledCount} unhandled replies requiring attention`}
        actions={
          <button onClick={() => refetch()} className="btn-ghost">
            <RefreshCw className="w-4 h-4" />
          </button>
        }
      />

      <div className="flex-1 flex overflow-hidden p-6 gap-5">
        {/* LEFT — Reply List */}
        <div className="w-96 flex-shrink-0 flex flex-col card overflow-hidden">
          {/* Filter tabs */}
          <div className="flex overflow-x-auto border-b border-border px-3 py-2 gap-1 flex-shrink-0">
            {filters.map(({ label, value }) => (
              <button
                key={value}
                onClick={() => setFilter(value)}
                className={`px-3 py-1.5 rounded-lg text-xs font-medium whitespace-nowrap transition-colors ${
                  filter === value
                    ? 'bg-indigo-600 text-white'
                    : 'text-slate-400 hover:text-slate-200 hover:bg-surface-2'
                }`}
              >
                {label}
              </button>
            ))}
          </div>

          {/* Reply list */}
          <div className="flex-1 overflow-y-auto divide-y divide-border/50">
            {isLoading &&
              Array.from({ length: 5 }).map((_, i) => (
                <div key={i} className="p-4 space-y-2">
                  <div className="shimmer h-4 rounded w-3/4" />
                  <div className="shimmer h-3 rounded w-1/2" />
                </div>
              ))}

            {!isLoading && replies.length === 0 && (
              <div className="flex flex-col items-center justify-center h-full py-12 text-slate-500 text-sm">
                <CheckCheck className="w-10 h-10 mb-3 text-slate-600" />
                <p>No replies in this filter</p>
              </div>
            )}

            {!isLoading &&
              replies.map((reply) => (
                <button
                  key={reply.id}
                  onClick={() => handleSelectReply(reply)}
                  className={`w-full text-left p-4 hover:bg-surface-2 transition-colors ${
                    selectedReply?.id === reply.id ? 'bg-surface-2 border-l-2 border-indigo-500' : ''
                  }`}
                >
                  <div className="flex items-start justify-between gap-2 mb-1.5">
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-slate-200 truncate">
                        {reply.lead?.name}
                      </p>
                      <p className="text-xs text-slate-500 truncate">{reply.lead?.company}</p>
                    </div>
                    {!reply.is_handled && (
                      <span className="w-2 h-2 rounded-full bg-indigo-500 flex-shrink-0 mt-1.5" />
                    )}
                  </div>

                  {reply.classification && (
                    <ClassificationBadge
                      classification={reply.classification as ReplyClassification}
                    />
                  )}

                  {reply.confidence > 0 && (
                    <p className="text-xs text-slate-600 mt-1.5">
                      {Math.round(reply.confidence * 100)}% confidence
                    </p>
                  )}

                  <p className="text-xs text-slate-500 mt-1.5">
                    {new Date(reply.received_at).toLocaleDateString('en-IN', {
                      day: 'numeric',
                      month: 'short',
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </p>
                </button>
              ))}
          </div>
        </div>

        {/* RIGHT — Reply Detail */}
        <div className="flex-1 flex flex-col card overflow-hidden">
          {!selectedReply ? (
            <div className="flex flex-col items-center justify-center h-full text-slate-500">
              <Zap className="w-12 h-12 mb-3 text-slate-600" />
              <p className="text-sm">Select a reply to view details</p>
            </div>
          ) : (
            <>
              {/* Reply header */}
              <div className="px-6 py-4 border-b border-border flex-shrink-0">
                <div className="flex items-start justify-between">
                  <div>
                    <div className="flex items-center gap-2 mb-1">
                      <div className="w-8 h-8 rounded-full bg-gradient-to-br from-indigo-600 to-indigo-800 flex items-center justify-center text-xs font-bold text-white">
                        {selectedReply.lead?.name?.split(' ').map((n) => n[0]).join('').slice(0, 2)}
                      </div>
                      <div>
                        <p className="text-sm font-semibold text-white">{selectedReply.lead?.name}</p>
                        <p className="text-xs text-slate-500">
                          {selectedReply.lead?.title} · {selectedReply.lead?.company}
                        </p>
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    {!selectedReply.is_handled && (
                      <button
                        onClick={() => handleMutation.mutate(selectedReply.id)}
                        className="btn-secondary text-xs flex items-center gap-1.5"
                      >
                        <CheckCheck className="w-3.5 h-3.5" />
                        Mark Handled
                      </button>
                    )}
                    {selectedReply.is_handled && (
                      <span className="text-xs text-green-400 flex items-center gap-1">
                        <CheckCheck className="w-3.5 h-3.5" /> Handled
                      </span>
                    )}
                  </div>
                </div>
              </div>

              <div className="flex-1 overflow-y-auto p-6 space-y-5">
                {/* Reply body */}
                <div className="bg-surface-2 rounded-xl p-4 border border-border">
                  <p className="text-xs text-slate-500 mb-2">
                    Received{' '}
                    {new Date(selectedReply.received_at).toLocaleDateString('en-IN', {
                      weekday: 'short',
                      day: 'numeric',
                      month: 'short',
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </p>
                  <p className="text-sm text-slate-200 leading-relaxed whitespace-pre-wrap">
                    {selectedReply.body}
                  </p>
                </div>

                {/* AI Classification Card */}
                {selectedReply.classification ? (
                  <div
                    className={`rounded-xl border p-5 ${
                      classificationColors[selectedReply.classification as ReplyClassification]
                    }`}
                  >
                    <div className="flex items-center justify-between mb-3">
                      <div className="flex items-center gap-2">
                        <Zap className="w-4 h-4" />
                        <span className="text-sm font-semibold">
                          {selectedReply.classification.replace('_', ' ')}
                        </span>
                      </div>
                      <span className="text-xs font-medium opacity-80">
                        {Math.round(selectedReply.confidence * 100)}% confidence
                      </span>
                    </div>

                    <div className="space-y-2 text-xs opacity-90">
                      {selectedReply.sentiment && (
                        <p>
                          <span className="opacity-60">Sentiment:</span>{' '}
                          <span className="capitalize font-medium">{selectedReply.sentiment}</span>
                        </p>
                      )}
                      {selectedReply.key_insight && (
                        <p>
                          <span className="opacity-60">Key Insight:</span>{' '}
                          <span className="font-medium">"{selectedReply.key_insight}"</span>
                        </p>
                      )}
                      {selectedReply.suggested_action && (
                        <p>
                          <span className="opacity-60">Action:</span>{' '}
                          <span className="font-medium">{selectedReply.suggested_action}</span>
                        </p>
                      )}
                    </div>
                  </div>
                ) : (
                  <button
                    onClick={() => classifyMutation.mutate(selectedReply.id)}
                    disabled={classifyMutation.isPending}
                    className="w-full btn-primary flex items-center justify-center gap-2"
                  >
                    {classifyMutation.isPending ? (
                      <>
                        <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                        Classifying...
                      </>
                    ) : (
                      <>
                        <Zap className="w-4 h-4" />
                        Classify with AI
                      </>
                    )}
                  </button>
                )}

                {/* AI Suggested Reply */}
                {selectedReply.suggested_reply && !selectedReply.is_handled && (
                  <div className="space-y-3">
                    <div className="flex items-center justify-between">
                      <p className="text-xs text-slate-500 font-medium">AI SUGGESTED REPLY</p>
                      <button
                        onClick={() => setIsEditing(!isEditing)}
                        className="text-xs text-indigo-400 hover:text-indigo-300"
                      >
                        {isEditing ? 'Cancel edit' : 'Edit'}
                      </button>
                    </div>

                    {isEditing ? (
                      <textarea
                        className="input text-sm leading-relaxed resize-none"
                        rows={8}
                        value={replyBody}
                        onChange={(e) => setReplyBody(e.target.value)}
                      />
                    ) : (
                      <div className="bg-surface-2 border border-border rounded-xl p-4">
                        <pre className="text-sm text-slate-300 leading-relaxed font-sans whitespace-pre-wrap">
                          {replyBody}
                        </pre>
                      </div>
                    )}

                    <div className="flex gap-2">
                      <button
                        onClick={() =>
                          respondMutation.mutate({
                            id: selectedReply.id,
                            body: replyBody,
                          })
                        }
                        disabled={respondMutation.isPending}
                        className="flex-1 btn-primary flex items-center justify-center gap-2"
                      >
                        {respondMutation.isPending ? (
                          <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                        ) : (
                          <Send className="w-4 h-4" />
                        )}
                        {isEditing ? 'Edit & Send' : 'Send Reply'}
                      </button>
                    </div>
                  </div>
                )}
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  )
}
