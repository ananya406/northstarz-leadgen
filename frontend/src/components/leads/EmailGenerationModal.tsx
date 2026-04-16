import { useState, useEffect } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Sparkles, RefreshCw, Edit3, Send, CheckCircle } from 'lucide-react'
import toast from 'react-hot-toast'
import Modal from '../common/Modal'
import { emailsApi } from '../../api'
import type { Lead, OutreachEmail } from '../../types'

interface EmailGenerationModalProps {
  lead: Lead
  isOpen: boolean
  onClose: () => void
}

type ModalState = 'generating' | 'preview' | 'editing' | 'sent'

export default function EmailGenerationModal({ lead, isOpen, onClose }: EmailGenerationModalProps) {
  const queryClient = useQueryClient()
  const [state, setState] = useState<ModalState>('generating')
  const [progress, setProgress] = useState(0)
  const [email, setEmail] = useState<OutreachEmail | null>(null)
  const [editedSubject, setEditedSubject] = useState('')
  const [editedBody, setEditedBody] = useState('')

  const generateMutation = useMutation({
    mutationFn: () => emailsApi.generate(lead.id),
    onSuccess: (res) => {
      setEmail(res.data)
      setEditedSubject(res.data.subject)
      setEditedBody(res.data.body)
      setState('preview')
    },
    onError: () => {
      toast.error('Failed to generate email')
      onClose()
    },
  })

  const sendMutation = useMutation({
    mutationFn: async (emailId: number) => {
      // If edited, save first
      if (state === 'editing' && email) {
        await emailsApi.update(emailId, { subject: editedSubject, body: editedBody })
        await emailsApi.approve(emailId)
      } else {
        await emailsApi.approve(emailId)
      }
      return emailsApi.send(emailId)
    },
    onSuccess: () => {
      setState('sent')
      queryClient.invalidateQueries({ queryKey: ['leads'] })
      queryClient.invalidateQueries({ queryKey: ['lead', lead.id] })
      setTimeout(() => {
        onClose()
        toast.success(`Email sent to ${lead.name}`)
      }, 1500)
    },
    onError: () => {
      toast.error('Failed to send email')
    },
  })

  // Animate progress bar during generation
  useEffect(() => {
    if (!isOpen) return
    setState('generating')
    setProgress(0)
    setEmail(null)

    const interval = setInterval(() => {
      setProgress((p) => {
        if (p >= 85) {
          clearInterval(interval)
          return 85
        }
        return p + Math.random() * 12
      })
    }, 300)

    // Actually call the API
    generateMutation.mutate()

    return () => clearInterval(interval)
  }, [isOpen])

  // Complete progress when email is ready
  useEffect(() => {
    if (state === 'preview') {
      setProgress(100)
    }
  }, [state])

  const handleRegenerate = () => {
    setState('generating')
    setProgress(0)
    setEmail(null)
    generateMutation.mutate()
  }

  const handleSend = () => {
    if (!email) return
    sendMutation.mutate(email.id)
  }

  const progressSteps = [
    { label: 'Pulling enrichment data', done: progress > 20 },
    { label: 'Analyzing 47 open roles signal', done: progress > 45 },
    { label: 'Generating personalized hook', done: progress > 65 },
    { label: 'Crafting email body', done: progress > 85 },
    { label: 'Optimizing for deliverability', done: progress >= 100 },
  ]

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="lg">
      {state === 'generating' && (
        <div className="space-y-6">
          {/* Header */}
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl bg-indigo-600/20 border border-indigo-500/30 flex items-center justify-center">
              <Sparkles className="w-5 h-5 text-indigo-400 animate-pulse" />
            </div>
            <div>
              <h3 className="font-semibold text-white">Generating Personalized Email</h3>
              <p className="text-sm text-slate-400">Clay AI is crafting a message for {lead.name}</p>
            </div>
          </div>

          {/* Progress bar */}
          <div className="space-y-2">
            <div className="flex justify-between text-xs text-slate-400">
              <span>Processing enrichment data</span>
              <span>{Math.round(progress)}%</span>
            </div>
            <div className="h-2 bg-surface-2 rounded-full overflow-hidden">
              <div
                className="h-full bg-gradient-to-r from-indigo-600 to-indigo-400 rounded-full transition-all duration-500"
                style={{ width: `${progress}%` }}
              />
            </div>
          </div>

          {/* Steps */}
          <div className="space-y-2.5">
            {progressSteps.map((step, i) => (
              <div key={i} className="flex items-center gap-2.5 text-sm">
                <div
                  className={`w-4 h-4 rounded-full flex items-center justify-center flex-shrink-0 transition-all duration-300 ${
                    step.done
                      ? 'bg-indigo-600 text-white'
                      : 'bg-surface-2 border border-border'
                  }`}
                >
                  {step.done && (
                    <svg className="w-2.5 h-2.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={3}>
                      <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
                    </svg>
                  )}
                </div>
                <span className={step.done ? 'text-slate-300' : 'text-slate-500'}>
                  {step.label}
                </span>
              </div>
            ))}
          </div>

          {/* Lead context */}
          <div className="bg-surface-2 rounded-xl p-4 border border-border text-sm space-y-1.5">
            <p className="text-slate-400">
              <span className="text-slate-200 font-medium">{lead.name}</span> · {lead.title} · {lead.company}
            </p>
            <p className="text-slate-400">
              Signal: <span className="text-amber-400 font-medium">{lead.open_roles} open roles</span> · Score{' '}
              <span className="text-indigo-400 font-medium">{lead.score}/100</span>
            </p>
          </div>
        </div>
      )}

      {(state === 'preview' || state === 'editing') && email && (
        <div className="space-y-5">
          {/* Header */}
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl bg-green-600/20 border border-green-500/30 flex items-center justify-center">
              <Sparkles className="w-5 h-5 text-green-400" />
            </div>
            <div>
              <h3 className="font-semibold text-white">Email Ready</h3>
              <p className="text-xs text-slate-500">
                Generated by Clay AI · {editedBody.split(' ').length} words · Personalized for {lead.company}
              </p>
            </div>
          </div>

          {/* Email preview / edit */}
          <div className="bg-[#0d0d14] border border-border rounded-xl overflow-hidden">
            <div className="px-4 py-3 border-b border-border bg-surface-2">
              <p className="text-xs text-slate-500 mb-1">SUBJECT</p>
              {state === 'editing' ? (
                <input
                  className="input bg-transparent border-none p-0 text-sm font-medium"
                  value={editedSubject}
                  onChange={(e) => setEditedSubject(e.target.value)}
                />
              ) : (
                <p className="text-sm font-medium text-white">{email.subject}</p>
              )}
            </div>
            <div className="p-4">
              {state === 'editing' ? (
                <textarea
                  className="input bg-transparent border-none p-0 text-sm text-slate-300 leading-relaxed resize-none"
                  rows={10}
                  value={editedBody}
                  onChange={(e) => setEditedBody(e.target.value)}
                />
              ) : (
                <pre className="text-sm text-slate-300 leading-relaxed font-sans whitespace-pre-wrap">
                  {email.body}
                </pre>
              )}
            </div>
          </div>

          {/* Hook highlight */}
          {lead.suggested_hook && state === 'preview' && (
            <div className="bg-indigo-950/40 border border-indigo-500/20 rounded-xl p-3">
              <p className="text-xs text-indigo-400 font-medium mb-1">AI HOOK USED</p>
              <p className="text-xs text-slate-400">{lead.suggested_hook}</p>
            </div>
          )}

          {/* Actions */}
          <div className="flex gap-2.5">
            <button
              onClick={handleSend}
              disabled={sendMutation.isPending}
              className="flex-1 btn-primary flex items-center justify-center gap-2"
            >
              {sendMutation.isPending ? (
                <>
                  <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                  Sending...
                </>
              ) : (
                <>
                  <Send className="w-4 h-4" />
                  Approve & Send
                </>
              )}
            </button>
            <button
              onClick={handleRegenerate}
              className="btn-secondary flex items-center gap-2"
            >
              <RefreshCw className="w-4 h-4" />
              Regenerate
            </button>
            <button
              onClick={() => setState(state === 'editing' ? 'preview' : 'editing')}
              className="btn-secondary flex items-center gap-2"
            >
              <Edit3 className="w-4 h-4" />
              {state === 'editing' ? 'Preview' : 'Edit'}
            </button>
          </div>
        </div>
      )}

      {state === 'sent' && (
        <div className="flex flex-col items-center justify-center py-8 space-y-4">
          <div className="w-16 h-16 rounded-full bg-green-500/20 border border-green-500/30 flex items-center justify-center">
            <CheckCircle className="w-8 h-8 text-green-400" />
          </div>
          <div className="text-center">
            <h3 className="font-semibold text-white">Email Sent!</h3>
            <p className="text-sm text-slate-400 mt-1">
              Sent to {lead.email} via Instantly
            </p>
          </div>
        </div>
      )}
    </Modal>
  )
}
