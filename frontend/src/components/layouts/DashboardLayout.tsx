import { useState, useRef, useEffect } from 'react'
import { Link, Outlet, useLocation, useNavigate, Navigate } from 'react-router-dom'
import {
  Calendar,
  DollarSign,
  LogOut,
  Menu,
  X,
  Bell,
  ChevronDown,
  User,
} from 'lucide-react'
import { cn } from '@/utils/cn'
import { Avatar } from '@/components/ui'
import { useAuth } from '@/contexts/AuthContext'
import ScrollToTop from '@/components/ScrollToTop'

const sidebarItems = [
  { label: 'My Workshops', href: '/organizer/workshops', icon: Calendar },
  { label: 'Settlements', href: '/organizer/settlements', icon: DollarSign },
]

export default function DashboardLayout() {
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [avatarMenuOpen, setAvatarMenuOpen] = useState(false)
  const { user, isAuthenticated, isLoading, logout } = useAuth()
  const location = useLocation()
  const navigate = useNavigate()
  const avatarRef = useRef<HTMLDivElement>(null)

  const isActive = (href: string) => location.pathname.startsWith(href)

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (avatarRef.current && !avatarRef.current.contains(e.target as Node)) {
        setAvatarMenuOpen(false)
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [])

  if (isLoading) {
    return (
      <div className="min-h-screen bg-surface-50 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  if (user?.role !== 'organizer') {
    return <Navigate to="/my-workshops" replace />
  }

  return (
    <div className="min-h-screen bg-surface-50">
      <ScrollToTop />
      {/* Mobile overlay */}
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-30 bg-black/50 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      {/* Sidebar */}
      <aside
        className={cn(
          'fixed top-0 left-0 z-40 h-full w-64 bg-white border-r border-border-light transition-transform duration-300 lg:translate-x-0',
          sidebarOpen ? 'translate-x-0' : '-translate-x-full',
        )}
      >
        <div className="flex flex-col h-full">
          <div className="flex items-center justify-between px-6 h-16 border-b border-border-light">
            <Link to="/" className="flex items-center gap-2">
              <div className="w-8 h-8 rounded-lg bg-primary-500 flex items-center justify-center">
                <span className="text-white font-bold text-sm">W</span>
              </div>
              <div>
                <span className="text-sm font-bold text-text-primary block leading-tight">Workshopin</span>
                <span className="text-xs text-text-tertiary">Workshop Organizer</span>
              </div>
            </Link>
            <button
              className="lg:hidden p-1 text-text-tertiary hover:text-text-primary"
              onClick={() => setSidebarOpen(false)}
            >
              <X className="w-5 h-5" />
            </button>
          </div>

          <nav className="flex-1 px-3 py-4 space-y-1">
            {sidebarItems.map((item) => {
              const Icon = item.icon
              return (
                <Link
                  key={item.href}
                  to={item.href}
                  onClick={() => setSidebarOpen(false)}
                  className={cn(
                    'flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors',
                    isActive(item.href)
                      ? 'bg-primary-50 text-primary-700'
                      : 'text-text-secondary hover:bg-surface-100 hover:text-text-primary',
                  )}
                >
                  <Icon className="w-5 h-5" />
                  {item.label}
                </Link>
              )
            })}
          </nav>
        </div>
      </aside>

      {/* Main content */}
      <div className="lg:ml-64">
        <header className="sticky top-0 z-20 bg-white/80 backdrop-blur-lg border-b border-border-light h-16">
          <div className="flex items-center justify-between px-4 sm:px-6 h-full">
            <button
              className="lg:hidden p-2 text-text-secondary hover:text-text-primary hover:bg-surface-100 rounded-lg"
              onClick={() => setSidebarOpen(true)}
            >
              <Menu className="w-5 h-5" />
            </button>
            <div className="flex-1" />
            <div className="flex items-center gap-3">
              <button className="relative p-2 text-text-secondary hover:text-primary-600 hover:bg-primary-50 rounded-lg transition-colors">
                <Bell className="w-5 h-5" />
                <span className="absolute top-1.5 right-1.5 w-2 h-2 bg-accent-500 rounded-full" />
              </button>
              <div ref={avatarRef} className="relative">
                <button
                  onClick={() => setAvatarMenuOpen(!avatarMenuOpen)}
                  className="flex items-center gap-2 pl-3 border-l border-border-light"
                >
                  <Avatar
                    src={user?.avatar}
                    name={user?.name ?? 'Organizer'}
                    size="sm"
                  />
                  <span className="hidden sm:block text-sm font-medium text-text-primary">{user?.name}</span>
                  <ChevronDown className={cn('w-4 h-4 text-text-tertiary transition-transform', avatarMenuOpen && 'rotate-180')} />
                </button>
                {avatarMenuOpen && (
                  <div className="absolute right-0 top-full mt-2 w-48 bg-white rounded-xl border border-border-light shadow-lg py-1 z-50">
                    <Link
                      to="/organizer/profile"
                      onClick={() => setAvatarMenuOpen(false)}
                      className="flex items-center gap-2 px-4 py-2.5 text-sm text-text-secondary hover:text-primary-600 hover:bg-primary-50 transition-colors"
                    >
                      <User className="w-4 h-4" />
                      Profile
                    </Link>
                    <button
                      onClick={() => { setAvatarMenuOpen(false); logout(navigate) }}
                      className="w-full flex items-center gap-2 px-4 py-2.5 text-sm text-danger-500 hover:bg-danger-50 transition-colors text-left"
                    >
                      <LogOut className="w-4 h-4" />
                      Log Out
                    </button>
                  </div>
                )}
              </div>
            </div>
          </div>
        </header>
        <main className="p-4 sm:p-6 lg:p-8">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
