import { useState, useRef, useEffect } from 'react'
import { Link, Navigate, Outlet, useLocation, useNavigate } from 'react-router-dom'
import {
  Menu,
  X,
  Bell,
  ChevronDown,
  Calendar,
  Compass,
  Award,
  User,
  LogOut,
} from 'lucide-react'
import { cn } from '@/utils/cn'
import { Avatar } from '@/components/ui'
import { useAuth } from '@/contexts/AuthContext'
import ScrollToTop from '@/components/ScrollToTop'

const userNavLinks = [
  { label: 'My Workshops', href: '/my-workshops', icon: Calendar },
  { label: 'Explore', href: '/explore', icon: Compass },
  { label: 'Certificates', href: '/certificates', icon: Award },
]

function PublicHeader() {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const location = useLocation()

  const isActive = (href: string) => {
    if (href === '/') return location.pathname === '/'
    return location.pathname.startsWith(href)
  }

  return (
    <header className="sticky top-0 z-40 bg-white/80 backdrop-blur-lg border-b border-border-light">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          <div className="flex items-center gap-8">
            <Link to="/" className="flex items-center gap-2">
              <div className="w-8 h-8 rounded-lg bg-primary-500 flex items-center justify-center">
                <span className="text-white font-bold text-sm">W</span>
              </div>
              <span className="text-xl font-bold text-text-primary">Workshopin</span>
            </Link>
            {/* <nav className="hidden md:flex items-center gap-6">
              {publicNavLinks.map((link) => (
                <Link
                  key={link.href}
                  to={link.href}
                  className={cn(
                    'text-sm font-medium transition-colors',
                    isActive(link.href)
                      ? 'text-primary-600'
                      : 'text-text-secondary hover:text-primary-600',
                  )}
                >
                  {link.label}
                </Link>
              ))}
            </nav> */}
          </div>

          <div className="hidden md:flex items-center gap-3">
            <Link
              to="/login"
              className="text-sm font-medium text-primary-600 border border-primary-200 hover:bg-primary-50 px-5 py-2.5 rounded-lg transition-colors"
            >
              Log In
            </Link>
            <Link
              to="/register"
              className="text-sm font-medium text-white bg-primary-500 hover:bg-primary-600 px-5 py-2.5 rounded-lg transition-colors"
            >
              Sign Up
            </Link>
          </div>

          <button
            className="md:hidden p-2 text-text-secondary"
            onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
          >
            {mobileMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
          </button>
        </div>
      </div>

      <div
        className={cn(
          'md:hidden border-t border-border-light bg-white overflow-hidden transition-all duration-300',
          mobileMenuOpen ? 'max-h-80 opacity-100' : 'max-h-0 opacity-0',
        )}
      >
        {/* <div className="px-4 py-3 space-y-2">
          {publicNavLinks.map((link) => (
            <Link
              key={link.href}
              to={link.href}
              onClick={() => setMobileMenuOpen(false)}
              className={cn(
                'block px-3 py-2 text-sm font-medium rounded-lg transition-colors',
                isActive(link.href)
                  ? 'text-primary-600 bg-primary-50'
                  : 'text-text-secondary hover:text-primary-600 hover:bg-primary-50',
              )}
            >
              {link.label}
            </Link>
          ))}
          <div className="pt-2 border-t border-border-light flex flex-col gap-2">
            <Link
              to="/login"
              className="text-sm font-medium text-primary-600 border border-primary-200 px-3 py-2.5 rounded-lg text-center"
            >
              Log In
            </Link>
            <Link
              to="/register"
              className="text-sm font-medium text-white bg-primary-500 hover:bg-primary-600 px-3 py-2.5 rounded-lg text-center"
            >
              Sign Up
            </Link>
          </div>
        </div> */}
      </div>
    </header>
  )
}

function UserHeader() {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const [avatarMenuOpen, setAvatarMenuOpen] = useState(false)
  const { user, logout } = useAuth()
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

  return (
    <header className="sticky top-0 z-40 bg-white/80 backdrop-blur-lg border-b border-border-light">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          <div className="flex items-center gap-8">
            <Link to="/" className="flex items-center gap-2">
              <div className="w-8 h-8 rounded-lg bg-primary-500 flex items-center justify-center">
                <span className="text-white font-bold text-sm">W</span>
              </div>
              <span className="text-xl font-bold text-text-primary">Workshopin</span>
            </Link>
            <nav className="hidden md:flex items-center gap-1">
              {userNavLinks.map((link) => {
                const Icon = link.icon
                return (
                  <Link
                    key={link.href}
                    to={link.href}
                    className={cn(
                      'flex items-center gap-1.5 px-3 py-2 rounded-lg text-sm font-medium transition-colors',
                      isActive(link.href)
                        ? 'text-primary-600 bg-primary-50'
                        : 'text-text-secondary hover:text-primary-600 hover:bg-primary-50',
                    )}
                  >
                    <Icon className="w-4 h-4" />
                    {link.label}
                  </Link>
                )
              })}
            </nav>
          </div>

          <div className="hidden md:flex items-center gap-3">
            <button className="relative p-2 text-text-secondary hover:text-primary-600 hover:bg-primary-50 rounded-lg transition-colors">
              <Bell className="w-5 h-5" />
              <span className="absolute top-1.5 right-1.5 w-2 h-2 bg-accent-500 rounded-full" />
            </button>
            <div ref={avatarRef} className="relative">
              <button
                onClick={() => setAvatarMenuOpen(!avatarMenuOpen)}
                className="flex items-center gap-2 pl-3 border-l border-border-light"
              >
                <Avatar src={user?.avatar} name={user?.name ?? 'User'} size="sm" />
                <span className="text-sm font-medium text-text-primary">{user?.name}</span>
                <ChevronDown className={cn('w-4 h-4 text-text-tertiary transition-transform', avatarMenuOpen && 'rotate-180')} />
              </button>
              {avatarMenuOpen && (
                <div className="absolute right-0 top-full mt-2 w-48 bg-white rounded-xl border border-border-light shadow-lg py-1 z-50">
                  <Link
                    to="/profile"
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

          <button
            className="md:hidden p-2 text-text-secondary"
            onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
          >
            {mobileMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
          </button>
        </div>
      </div>

      <div
        className={cn(
          'md:hidden border-t border-border-light bg-white overflow-hidden transition-all duration-300',
          mobileMenuOpen ? 'max-h-96 opacity-100' : 'max-h-0 opacity-0',
        )}
      >
        <div className="px-4 py-3 space-y-1">
          {userNavLinks.map((link) => {
            const Icon = link.icon
            return (
              <Link
                key={link.href}
                to={link.href}
                onClick={() => setMobileMenuOpen(false)}
                className={cn(
                  'flex items-center gap-2 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors',
                  isActive(link.href)
                    ? 'text-primary-600 bg-primary-50'
                    : 'text-text-secondary hover:text-primary-600 hover:bg-primary-50',
                )}
              >
                <Icon className="w-4 h-4" />
                {link.label}
              </Link>
            )
          })}
          <div className="pt-2 border-t border-border-light flex items-center gap-3 px-3 py-2">
            <Avatar src={user?.avatar} name={user?.name ?? 'User'} size="sm" />
            <div className="flex-1">
              <p className="text-sm font-medium text-text-primary">{user?.name}</p>
              <Link
                to="/profile"
                onClick={() => setMobileMenuOpen(false)}
                className="text-xs text-primary-600"
              >
                View Profile
              </Link>
            </div>
            <button
              onClick={() => { setMobileMenuOpen(false); logout(navigate) }}
              className="p-2 text-text-tertiary hover:text-danger-500 hover:bg-danger-50 rounded-lg transition-colors"
              title="Log Out"
            >
              <LogOut className="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>
    </header>
  )
}

function PublicFooter() {
  return (
    <footer className="bg-surface-50 border-t border-border-light">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-8">
          <div className="col-span-2 md:col-span-1">
            <div className="flex items-center gap-2 mb-4">
              <div className="w-8 h-8 rounded-lg bg-primary-500 flex items-center justify-center">
                <span className="text-white font-bold text-sm">W</span>
              </div>
              <span className="text-lg font-bold text-text-primary">Workshopin</span>
            </div>
            <p className="text-sm text-text-secondary leading-relaxed">
              Discover and join creative workshops in your community. Learn, create, and connect.
            </p>
          </div>
          <div>
            <h4 className="text-sm font-semibold text-text-primary mb-3">Platform</h4>
            <ul className="space-y-2">
              {['Explore Workshops', 'Become an Organizer', 'Pricing', 'FAQ'].map((item) => (
                <li key={item}>
                  <span className="text-sm text-text-secondary hover:text-primary-600 cursor-pointer transition-colors">
                    {item}
                  </span>
                </li>
              ))}
            </ul>
          </div>
          <div>
            <h4 className="text-sm font-semibold text-text-primary mb-3">Company</h4>
            <ul className="space-y-2">
              {['About Us', 'Careers', 'Blog', 'Contact'].map((item) => (
                <li key={item}>
                  <span className="text-sm text-text-secondary hover:text-primary-600 cursor-pointer transition-colors">
                    {item}
                  </span>
                </li>
              ))}
            </ul>
          </div>
          <div>
            <h4 className="text-sm font-semibold text-text-primary mb-3">Legal</h4>
            <ul className="space-y-2">
              {['Privacy Policy', 'Terms of Service', 'Cookie Policy', 'Refund Policy'].map((item) => (
                <li key={item}>
                  <span className="text-sm text-text-secondary hover:text-primary-600 cursor-pointer transition-colors">
                    {item}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        </div>
        <div className="mt-10 pt-6 border-t border-border-light flex flex-col sm:flex-row items-center justify-between gap-4">
          <p className="text-sm text-text-tertiary">
            &copy; {new Date().getFullYear()} Workshopin. All rights reserved.
          </p>
          <div className="flex items-center gap-4">
            {['Twitter', 'Instagram', 'LinkedIn'].map((social) => (
              <span key={social} className="text-sm text-text-tertiary hover:text-primary-600 cursor-pointer transition-colors">
                {social}
              </span>
            ))}
          </div>
        </div>
      </div>
    </footer>
  )
}

function UserFooter() {
  return (
    <footer className="bg-surface-50 border-t border-border-light">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <div className="w-6 h-6 rounded-md bg-primary-500 flex items-center justify-center">
              <span className="text-white font-bold text-[10px]">W</span>
            </div>
            <span className="text-sm font-semibold text-text-primary">Workshopin</span>
          </div>
          <p className="text-sm text-text-tertiary">
            Connecting people through hands-on learning experiences and creative growth.
          </p>
        </div>
      </div>
    </footer>
  )
}

export default function SharedLayout() {
  const { isAuthenticated, isLoading, user } = useAuth()
  const location = useLocation()

  if (isLoading) {
    return (
      <div className="min-h-screen bg-surface-0 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  const participantOnlyPaths = ['/profile', '/my-workshops', '/checkout', '/certificates', '/explore']
  if (isAuthenticated && user?.role === 'organizer' && participantOnlyPaths.some((p) => location.pathname.startsWith(p))) {
    return <Navigate to="/organizer/workshops" replace />
  }

  return (
    <div className="min-h-screen flex flex-col bg-surface-0">
      <ScrollToTop />
      {isAuthenticated ? <UserHeader /> : <PublicHeader />}
      <main className="flex-1">
        <Outlet />
      </main>
      {isAuthenticated ? <UserFooter /> : <PublicFooter />}
    </div>
  )
}
