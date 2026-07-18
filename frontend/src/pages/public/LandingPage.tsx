import { Link, Navigate } from 'react-router-dom'
import {
  ArrowRight,
  Star,
  Users,
  Shield,
  Calendar,
  ClipboardList,
  MessageCircle,
  BadgeCheck,
  ChevronRight,
  Heart,
  Zap,
  Check,
  Globe,
} from 'lucide-react'
import { useState, useEffect } from 'react'
import { Button } from '@/components/ui'
import { useAuth } from '@/contexts/AuthContext'
import * as eventService from '@/services/events'
import { eventToWorkshop, type Workshop } from '@/types'

const landingCategories = [
  {
    id: '1',
    name: 'Pottery & Clay',
    subtitle: 'Hands-on workshops',
    image: 'https://images.unsplash.com/photo-1565193566173-7a0ee3dbe261?w=400&h=400&fit=crop',
    href: '/explore?category=pottery',
  },
  {
    id: '2',
    name: 'Baking',
    subtitle: 'Sweet skills',
    image: 'https://images.unsplash.com/photo-1556909114-f6e7ad7d3136?w=400&h=400&fit=crop',
    href: '/explore?category=cooking',
  },
  {
    id: '3',
    name: 'Art & Photography',
    subtitle: 'Creative expression',
    image: 'https://images.unsplash.com/photo-1460661419201-fd4cecdf8a8b?w=400&h=400&fit=crop',
    href: '/explore?category=painting',
  },
  {
    id: '4',
    name: 'Music & Dance',
    subtitle: 'Rhythm & movement',
    image: 'https://images.unsplash.com/photo-1507838153414-b4b713384a76?w=400&h=400&fit=crop',
    href: '/explore?category=music',
  },
]

const howItWorks = [
  {
    icon: Calendar,
    title: 'Schedule Your Event',
    description: 'Set dates, times, and locations with ease.',
  },
  {
    icon: ClipboardList,
    title: 'Register Participants',
    description: 'Collect RSVPs and manage waitlists.',
  },
  {
    icon: MessageCircle,
    title: 'Connect with Community',
    description: 'Engage with attendees before and after.',
  },
  {
    icon: BadgeCheck,
    title: 'Verify Attendance',
    description: 'Track attendance and get insights.',
  },
]

const testimonials = [
  {
    name: 'Jane Doe',
    title: 'Event Organizer',
    avatar: 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=80&h=80&fit=crop',
    text: 'Workshop made organizing events effortless — zero stress, maximum impact.',
  },
  {
    name: 'John Smith',
    title: 'Workshop Leader',
    avatar: 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=80&h=80&fit=crop',
    text: 'The payment system is a game-changer for my workshops.',
  },
  {
    name: 'Emily Lee',
    title: 'Community Manager',
    avatar: 'https://images.unsplash.com/photo-1438761681033-6461ffad8d80?w=80&h=80&fit=crop',
    text: 'Our community loves the easy registration process.',
  },
]

export default function LandingPage() {
  const { isAuthenticated, isLoading, user } = useAuth()
  const [featuredWorkshops, setFeaturedWorkshops] = useState<Workshop[]>([])

  useEffect(() => {
    eventService.listEvents({ visibility: 'published', page: 1, page_size: 3 }).then((res) => {
      setFeaturedWorkshops(res.items.map(eventToWorkshop))
    }).catch(() => {})
  }, [])

  if (isAuthenticated) {
    return <Navigate to={user?.role === 'organizer' ? '/organizer/workshops' : '/my-workshops'} replace />
  }

  if (isLoading) return null

  return (
    <div>
      {/* Hero Section */}
      <section className="relative overflow-hidden">
        <div className="absolute inset-0">
          <img
            src="https://images.unsplash.com/photo-1523580494863-6f3031224c94?w=1600&h=900&fit=crop"
            alt=""
            className="w-full h-full object-cover"
          />
          <div className="absolute inset-0 bg-gradient-to-b from-black/60 via-black/50 to-black/70" />
        </div>
        <div className="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-24 sm:py-32 lg:py-44">
          <div className="max-w-3xl mx-auto text-center">
            <h1 className="text-3xl sm:text-4xl lg:text-5xl font-extrabold text-white leading-tight tracking-tight">
              The operating system for community-led offline experiences
            </h1>
            <p className="mt-4 text-lg sm:text-xl text-white/70">
              Find your niche.
            </p>
            <div className="mt-8 flex flex-col sm:flex-row items-center justify-center gap-4">
              <Link to="/register">
                <Button size="lg">
                  Get Started
                  <ArrowRight className="w-4 h-4" />
                </Button>
              </Link>
              <Link to="/explore">
                <Button
                  variant="secondary"
                  size="lg"
                  className="bg-white/10 text-white border-white/30 hover:bg-white/20"
                >
                  Explore Events
                </Button>
              </Link>
            </div>
            <div className="mt-10 flex flex-wrap items-center justify-center gap-6 text-sm text-white/50">
              <span className="flex items-center gap-2">
                <Shield className="w-4 h-4" />
                Trusted by 10,000+ organizers
              </span>
              <span className="flex items-center gap-2">
                <Star className="w-4 h-4" />
                4.9 Average Rating
              </span>
              <span className="flex items-center gap-2">
                <Users className="w-4 h-4" />
                2,500+ Active Members
              </span>
            </div>
          </div>
        </div>
      </section>

      {/* Categories Section */}
      <section className="py-16 sm:py-20 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-end justify-between mb-10">
            <div>
              <h2 className="text-2xl sm:text-3xl font-bold text-text-primary">
                Explore by Category
              </h2>
              <p className="mt-2 text-text-secondary">
                Find workshops that match your interests
              </p>
            </div>
            <Link
              to="/explore"
              className="hidden sm:flex items-center gap-1 text-sm font-medium text-primary-600 hover:text-primary-700 transition-colors"
            >
              View all
              <ChevronRight className="w-4 h-4" />
            </Link>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
            {landingCategories.map((cat) => (
              <Link
                key={cat.id}
                to={cat.href}
                className="group bg-white rounded-xl border border-border-light overflow-hidden hover:shadow-lg hover:border-border-default transition-all duration-300"
              >
                <div className="aspect-square overflow-hidden">
                  <img
                    src={cat.image}
                    alt={cat.name}
                    className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                  />
                </div>
                <div className="p-4">
                  <h3 className="text-base font-bold text-text-primary group-hover:text-primary-600 transition-colors">
                    {cat.name}
                  </h3>
                  <p className="text-sm text-text-secondary mt-0.5">{cat.subtitle}</p>
                </div>
              </Link>
            ))}
          </div>
        </div>
      </section>

      {/* Featured Workshops */}
      <section className="py-16 sm:py-20 bg-surface-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-end justify-between mb-10">
            <div>
              <h2 className="text-2xl sm:text-3xl font-bold text-text-primary">
                Featured Workshops
              </h2>
              <p className="mt-2 text-text-secondary">
                Hand-picked sessions happening soon
              </p>
            </div>
            <Link
              to="/explore"
              className="hidden sm:flex items-center gap-1 text-sm font-medium text-primary-600 hover:text-primary-700 transition-colors"
            >
              View all
              <ChevronRight className="w-4 h-4" />
            </Link>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
            {featuredWorkshops.map((workshop) => (
              <div
                key={workshop.uuid}
                className="bg-white rounded-xl border border-border-light overflow-hidden hover:shadow-lg hover:border-border-default transition-all duration-300"
              >
                <div className="aspect-[4/3] overflow-hidden">
                  <img
                    src={workshop.images[0]}
                    alt={workshop.title}
                    className="w-full h-full object-cover"
                  />
                </div>
                <div className="p-5">
                  <h3 className="text-lg font-bold text-text-primary mb-1">
                    {workshop.title}
                  </h3>
                  <p className="text-sm text-text-secondary mb-4">
                    By {workshop.organizerName}
                  </p>
                  <div className="flex items-center justify-between">
                    <span className="text-xl font-bold text-primary-600">
                      {workshop.price === 0 ? 'Free' : `Rp ${workshop.price.toLocaleString('id-ID')}`}
                    </span>
                    <Link to={`/workshop/${workshop.uuid}`}>
                      <Button size="sm">
                        Book Now
                        <ArrowRight className="w-4 h-4" />
                      </Button>
                    </Link>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* How It Works */}
      <section className="py-16 sm:py-20 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-12">
            <h2 className="text-2xl sm:text-3xl font-bold text-text-primary">
              How It Works
            </h2>
            <p className="mt-2 text-text-secondary max-w-lg mx-auto">
              Four simple steps to run successful community events
            </p>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
            {howItWorks.map((item, i) => {
              const Icon = item.icon
              return (
                <div
                  key={i}
                  className="bg-surface-50 rounded-xl border border-border-light p-6 text-center hover:shadow-md transition-shadow"
                >
                  <div className="inline-flex items-center justify-center w-12 h-12 rounded-xl bg-primary-100 text-primary-600 mb-4">
                    <Icon className="w-6 h-6" />
                  </div>
                  <h3 className="text-base font-bold text-text-primary mb-2">
                    {item.title}
                  </h3>
                  <p className="text-sm text-text-secondary leading-relaxed">
                    {item.description}
                  </p>
                </div>
              )
            })}
          </div>
        </div>
      </section>

      {/* About Section */}
      <section className="py-16 sm:py-20 bg-surface-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 items-center">
            <div>
              <span className="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold bg-primary-100 text-primary-700 mb-4">
                About Workshopin
              </span>
              <h2 className="text-2xl sm:text-3xl font-bold text-text-primary mb-4">
                Built for communities that love to learn together
              </h2>
              <p className="text-text-secondary leading-relaxed mb-6">
                Workshopin is the easiest way to discover, host, and manage offline workshops
                and community events. Whether you&apos;re a potter, baker, musician, or runner
                &mdash; we give you the tools to bring people together and create memorable
                hands-on experiences.
              </p>
              <div className="space-y-4">
                {[
                  { icon: Heart, text: 'Community-first design built by organizers, for organizers' },
                  { icon: Zap, text: 'Lightning-fast event creation and registration flows' },
                  { icon: Globe, text: 'Supporting workshops across 50+ cities in Indonesia' },
                ].map((item, i) => {
                  const Icon = item.icon
                  return (
                    <div key={i} className="flex items-start gap-3">
                      <div className="shrink-0 w-8 h-8 rounded-lg bg-primary-100 flex items-center justify-center">
                        <Icon className="w-4 h-4 text-primary-600" />
                      </div>
                      <p className="text-sm text-text-secondary leading-relaxed pt-1">
                        {item.text}
                      </p>
                    </div>
                  )
                })}
              </div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="bg-white rounded-xl border border-border-light p-6 text-center">
                <p className="text-3xl font-bold text-primary-600">10K+</p>
                <p className="text-sm text-text-secondary mt-1">Events Hosted</p>
              </div>
              <div className="bg-white rounded-xl border border-border-light p-6 text-center">
                <p className="text-3xl font-bold text-primary-600">2.5K+</p>
                <p className="text-sm text-text-secondary mt-1">Active Organizers</p>
              </div>
              <div className="bg-white rounded-xl border border-border-light p-6 text-center">
                <p className="text-3xl font-bold text-primary-600">50+</p>
                <p className="text-sm text-text-secondary mt-1">Cities Covered</p>
              </div>
              <div className="bg-white rounded-xl border border-border-light p-6 text-center">
                <p className="text-3xl font-bold text-primary-600">4.9</p>
                <p className="text-sm text-text-secondary mt-1">Average Rating</p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Pricing Section */}
      <section className="py-16 sm:py-20 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-12">
            <span className="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold bg-primary-100 text-primary-700 mb-4">
              Simple Pricing
            </span>
            <h2 className="text-2xl sm:text-3xl font-bold text-text-primary mb-2">
              No hidden fees, no surprises
            </h2>
            <p className="text-text-secondary max-w-lg mx-auto">
              Start hosting for free. Only pay when you sell tickets.
            </p>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6 max-w-3xl mx-auto">
            {/* Free Plan */}
            <div className="bg-white rounded-2xl border border-border-light p-8 hover:shadow-lg transition-shadow">
              <div className="mb-6">
                <h3 className="text-lg font-bold text-text-primary mb-1">Free</h3>
                <p className="text-sm text-text-secondary">For free events, forever</p>
              </div>
              <div className="mb-6">
                <span className="text-4xl font-bold text-text-primary">Rp. 0</span>
                <span className="text-text-tertiary ml-1 text-sm">/month</span>
              </div>
              <p className="text-sm text-text-secondary mb-6">
                No fees, no limits. Perfect for community meetups and free workshops.
              </p>
              <ul className="space-y-3 mb-8">
                {[
                  'Once free events in a month',
                  'Limited 25 participants every month',
                  'Basic registration forms',
                  'No set up fees',
                  'No monthly subscription',
                ].map((feature) => (
                  <li key={feature} className="flex items-center gap-2 text-sm text-text-secondary">
                    <Check className="w-4 h-4 text-success-500 shrink-0" />
                    {feature}
                  </li>
                ))}
              </ul>
              <Link to="/register" className="block">
                <Button variant="secondary" className="w-full">
                  Get Started
                </Button>
              </Link>
            </div>

            {/* Paid Plan */}
            <div className="bg-white rounded-2xl border-2 border-primary-500 p-8 relative hover:shadow-lg transition-shadow">
              <span className="absolute -top-3 left-1/2 -translate-x-1/2 px-3 py-1 rounded-full text-xs font-semibold bg-primary-500 text-white">
                Most Popular
              </span>
              <div className="mb-6">
                <h3 className="text-lg font-bold text-text-primary mb-1">Paid Events</h3>
                <p className="text-sm text-text-secondary">For ticketed workshops</p>
              </div>
              <div className="mb-6">
                <span className="text-4xl font-bold text-text-primary">2%</span>
                <span className="text-text-tertiary ml-1 text-sm">per ticket sold</span>
              </div>
              <p className="text-sm text-text-secondary mb-6">
                No hidden fees. Payment processing not included. Start earning from your expertise.
              </p>
              <ul className="space-y-3 mb-8">
                {[
                  'Everything in Free',
                  'Paid ticket management',
                  'Secure payment processing',
                  'Settlement dashboard',
                  'Priority support',
                  'Attendance verification',
                ].map((feature) => (
                  <li key={feature} className="flex items-center gap-2 text-sm text-text-secondary">
                    <Check className="w-4 h-4 text-primary-500 shrink-0" />
                    {feature}
                  </li>
                ))}
              </ul>
              <Link to="/register" className="block">
                <Button className="w-full">
                  Start Free Trial
                  <ArrowRight className="w-4 h-4" />
                </Button>
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className="py-16 sm:py-20 bg-gradient-to-r from-primary-600 to-primary-700">
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
          <h2 className="text-3xl sm:text-4xl font-bold text-white mb-4">
            Ready to host your next experience?
          </h2>
          <p className="text-lg text-white/70 mb-8 max-w-2xl mx-auto">
            Join thousands of organizers who trust Workshopin to manage their community events.
          </p>
          <Link to="/register">
            <Button
              variant="secondary"
              size="lg"
              className="shadow-lg"
            >
              Start Free Trial
              <ArrowRight className="w-4 h-4" />
            </Button>
          </Link>
        </div>
      </section>

      {/* Testimonials */}
      <section className="py-16 sm:py-20 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center mb-12">
            <h2 className="text-2xl sm:text-3xl font-bold text-text-primary">
              What Our Community Says
            </h2>
            <p className="mt-2 text-text-secondary">
              Real stories from real workshop lovers
            </p>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            {testimonials.map((testimonial, i) => (
              <div
                key={i}
                className="bg-surface-50 rounded-xl p-6 border border-border-light"
              >
                <div className="flex gap-1 mb-4">
                  {Array.from({ length: 5 }).map((_, j) => (
                    <Star
                      key={j}
                      className="w-4 h-4 text-amber-400 fill-amber-400"
                    />
                  ))}
                </div>
                <p className="text-sm text-text-secondary leading-relaxed mb-5 italic">
                  &ldquo;{testimonial.text}&rdquo;
                </p>
                <div className="flex items-center gap-3">
                  <img
                    src={testimonial.avatar}
                    alt={testimonial.name}
                    className="w-10 h-10 rounded-full object-cover"
                  />
                  <div>
                    <p className="text-sm font-medium text-text-primary">
                      {testimonial.name}
                    </p>
                    <p className="text-xs text-text-tertiary">
                      {testimonial.title}
                    </p>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>
    </div>
  )
}
