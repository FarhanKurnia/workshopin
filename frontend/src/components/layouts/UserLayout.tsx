import { useState } from 'react'
import { Link, Outlet, useLocation } from 'react-router-dom'
import {
  Menu,
  X,
  Bell,
  ChevronDown,
  Calendar,
  Compass,
  Award,
} from 'lucide-react'
import { cn } from '@/utils/cn'
import { Avatar } from '@/components/ui'

const userNavLinks = [
  { label: 'My Workshops', href: '/my-workshops', icon: Calendar },
  { label: 'Explore', href: '/explore', icon: Compass },
  { label: 'Certificates', href: '/certificates', icon: Award },
]

export default function UserLayout() {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const location = useLocation()

  const isActive = (href: string) => location.pathname.startsWith(href)

  return (
    <div className="min-h-screen flex flex-col bg-surface-50">
      <header className="sticky top-0 z-40 bg-white/80 backdrop-blur-lg border-b border-border-light">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            {/* Left: Logo + Nav */}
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

            {/* Right: Notifications + Avatar */}
            <div className="hidden md:flex items-center gap-3">
              <button className="relative p-2 text-text-secondary hover:text-primary-600 hover:bg-primary-50 rounded-lg transition-colors">
                <Bell className="w-5 h-5" />
                <span className="absolute top-1.5 right-1.5 w-2 h-2 bg-accent-500 rounded-full" />
              </button>
              <button className="flex items-center gap-2 pl-3 border-l border-border-light">
                <Avatar
                  src="https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=80&h=80&fit=crop"
                  name="John Doe"
                  size="sm"
                />
                <span className="text-sm font-medium text-text-primary">John Doe</span>
                <ChevronDown className="w-4 h-4 text-text-tertiary" />
              </button>
            </div>

            <button
              className="md:hidden p-2 text-text-secondary"
              onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
            >
              {mobileMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
            </button>
          </div>
        </div>

        {/* Mobile Menu */}
        <div
          className={cn(
            'md:hidden border-t border-border-light bg-white overflow-hidden transition-all duration-300',
            mobileMenuOpen ? 'max-h-80 opacity-100' : 'max-h-0 opacity-0',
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
              <Avatar
                src="https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=80&h=80&fit=crop"
                name="John Doe"
                size="sm"
              />
              <div>
                <p className="text-sm font-medium text-text-primary">John Doe</p>
                <Link
                  to="/profile"
                  onClick={() => setMobileMenuOpen(false)}
                  className="text-xs text-primary-600"
                >
                  View Profile
                </Link>
              </div>
            </div>
          </div>
        </div>
      </header>

      <main className="flex-1">
        <Outlet />
      </main>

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
    </div>
  )
}
