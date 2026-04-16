import { NavLink, useNavigate } from 'react-router-dom'
import {
  Users,
  Inbox,
  BarChart3,
  Calendar,
  Megaphone,
  LogOut,
  Star,
  ChevronRight,
  Plug,
  ClipboardCheck,
  Send,
} from 'lucide-react'
import { useAuthStore } from '../../store/authStore'
import { useQuery } from '@tanstack/react-query'
import { repliesApi, leadsApi } from '../../api'

const navItems = [
  { to: '/leads', icon: Users, label: 'Leads' },
  { to: '/review', icon: ClipboardCheck, label: 'Review Queue' },
  { to: '/sent', icon: Send, label: 'Sent Emails' },
  { to: '/inbox', icon: Inbox, label: 'Inbox' },
  { to: '/campaigns', icon: Megaphone, label: 'Campaigns' },
  { to: '/bookings', icon: Calendar, label: 'Bookings' },
  { to: '/analytics', icon: BarChart3, label: 'Analytics' },
  { to: '/integrations', icon: Plug, label: 'Integrations' },
]

export default function Sidebar() {
  const { user, logout } = useAuthStore()
  const navigate = useNavigate()

  const { data: replyData } = useQuery({
    queryKey: ['replies', 'unhandled'],
    queryFn: () => repliesApi.list({ handled: 'false' }),
    refetchInterval: 30_000,
  })

  const { data: statsData } = useQuery({
    queryKey: ['leads', 'stats'],
    queryFn: () => leadsApi.stats(),
    refetchInterval: 60_000,
  })

  const { data: reviewData } = useQuery({
    queryKey: ['leads', 'review-queue'],
    queryFn: () => leadsApi.reviewQueue(),
    refetchInterval: 60_000,
  })

  const unhandledCount = replyData?.data.unhandled_count ?? 0
  const hotCount = statsData?.data.hot ?? 0
  const reviewCount = reviewData?.data.count ?? 0

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <aside className="w-64 bg-[#0a0a12] border-r border-border flex flex-col h-screen sticky top-0">
      {/* Logo */}
      <div className="p-6 border-b border-border">
        <div className="flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-lg bg-indigo-600 flex items-center justify-center">
            <Star className="w-4 h-4 text-white fill-white" />
          </div>
          <div>
            <p className="font-bold text-white text-sm leading-none">Northstarz.ai</p>
            <p className="text-xs text-slate-500 mt-0.5">Lead Generation</p>
          </div>
        </div>
      </div>

      {/* Quick stats */}
      <div className="px-4 py-3 border-b border-border">
        <div className="flex gap-2">
          <div className="flex-1 bg-surface rounded-lg p-2.5 text-center">
            <p className="text-xs text-slate-500">HOT</p>
            <p className="text-lg font-bold text-red-400">{hotCount}</p>
          </div>
          <div className="flex-1 bg-surface rounded-lg p-2.5 text-center">
            <p className="text-xs text-slate-500">Replies</p>
            <p className="text-lg font-bold text-indigo-400">{unhandledCount}</p>
          </div>
        </div>
      </div>

      {/* Nav */}
      <nav className="flex-1 px-3 py-4 space-y-1 overflow-y-auto">
        {navItems.map(({ to, icon: Icon, label }) => (
          <NavLink
            key={to}
            to={to}
            className={({ isActive }) =>
              `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all ${
                isActive
                  ? 'bg-indigo-600/20 text-indigo-300 border border-indigo-500/30'
                  : 'text-slate-400 hover:text-slate-200 hover:bg-surface'
              }`
            }
          >
            {({ isActive }) => (
              <>
                <Icon className="w-4 h-4 flex-shrink-0" />
                <span className="flex-1">{label}</span>
                {label === 'Inbox' && unhandledCount > 0 && (
                  <span className="bg-red-500 text-white text-xs font-bold px-1.5 py-0.5 rounded-full min-w-[18px] text-center">
                    {unhandledCount}
                  </span>
                )}
                {label === 'Review Queue' && reviewCount > 0 && (
                  <span className="bg-amber-500 text-black text-xs font-bold px-1.5 py-0.5 rounded-full min-w-[18px] text-center">
                    {reviewCount}
                  </span>
                )}
                {isActive && <ChevronRight className="w-3 h-3 opacity-50" />}
              </>
            )}
          </NavLink>
        ))}
      </nav>

      {/* User info */}
      <div className="p-4 border-t border-border">
        <div className="flex items-center gap-3 mb-3">
          <div className="w-8 h-8 rounded-full bg-indigo-600 flex items-center justify-center text-xs font-bold text-white">
            {user?.initials}
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium text-slate-200 truncate">{user?.name}</p>
            <p className="text-xs text-slate-500 capitalize">{user?.role}</p>
          </div>
        </div>
        <button
          onClick={handleLogout}
          className="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-sm text-slate-400 hover:text-red-400 hover:bg-red-900/20 transition-colors"
        >
          <LogOut className="w-4 h-4" />
          Sign out
        </button>
      </div>
    </aside>
  )
}
