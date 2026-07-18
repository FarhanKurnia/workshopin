import { Outlet, Link } from 'react-router-dom'
import ScrollToTop from '@/components/ScrollToTop'

export default function AuthLayout() {
  return (
    <div className="min-h-screen flex">
      <ScrollToTop />
      <div className="hidden lg:flex lg:w-1/2 bg-primary-500 relative overflow-hidden">
        <div className="absolute inset-0 bg-gradient-to-br from-primary-600 to-primary-800" />
        <div className="relative z-10 flex flex-col justify-between p-12 w-full">
          <Link to="/" className="flex items-center gap-2">
            <div className="w-10 h-10 rounded-xl bg-white/20 backdrop-blur flex items-center justify-center">
              <span className="text-white font-bold text-lg">W</span>
            </div>
            <span className="text-2xl font-bold text-white">Workshopin</span>
          </Link>
          <div>
            <h2 className="text-4xl font-bold text-white mb-4">
              Unlock your creative potential
            </h2>
            <p className="text-lg text-white/80 leading-relaxed">
              Join thousands of creatives learning, sharing, and growing together through hands-on workshops.
            </p>
          </div>
          <div className="flex items-center gap-4">
            <div className="flex -space-x-3">
              {[0, 1, 2, 3].map((i) => (
                <div
                  key={i}
                  className="w-10 h-10 rounded-full border-2 border-white/30 bg-white/20 backdrop-blur"
                />
              ))}
            </div>
            <p className="text-sm text-white/70">
              Joined by <span className="text-white font-medium">2,500+</span> creators
            </p>
          </div>
        </div>
      </div>
      <div className="w-full lg:w-1/2 flex items-center justify-center p-8 bg-white">
        <div className="w-full max-w-md">
          <div className="lg:hidden mb-8">
            <Link to="/" className="flex items-center gap-2">
              <div className="w-8 h-8 rounded-lg bg-primary-500 flex items-center justify-center">
                <span className="text-white font-bold text-sm">W</span>
              </div>
              <span className="text-xl font-bold text-text-primary">Workshopin</span>
            </Link>
          </div>
          <Outlet />
        </div>
      </div>
    </div>
  )
}
