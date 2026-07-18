import { useState, useEffect } from 'react'
import { useParams, Link, useNavigate } from 'react-router-dom'
import {
  Calendar,
  Clock,
  MapPin,
  Users,
  Star,
  ChevronRight,
  Share2,
  Heart,
  Check,
  Globe,
  ExternalLink,
  Ticket,
  ArrowRight,
  Sparkles,
} from 'lucide-react'
import { Button, Badge } from '@/components/ui'
import { useAuth } from '@/contexts/AuthContext'
import * as eventService from '@/services/events'
import * as ticketService from '@/services/tickets'
import { eventToWorkshop, type Workshop } from '@/types'
import type { Ticket as ApiTicket } from '@/types/ticket'

export default function WorkshopDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [selectedTicket, setSelectedTicket] = useState<string | null>(null)
  const [isWishlisted, setIsWishlisted] = useState(false)
  const [workshop, setWorkshop] = useState<Workshop | null>(null)
  const [tickets, setTickets] = useState<ApiTicket[]>([])
  const [loading, setLoading] = useState(true)
  const { isAuthenticated } = useAuth()

  useEffect(() => {
    if (!id) return
    Promise.all([
      eventService.getEvent(id),
      ticketService.listEventTickets(id, { page: 1, page_size: 20 }),
    ])
      .then(([event, ticketsRes]) => {
        setWorkshop(eventToWorkshop(event))
        setTickets(ticketsRes.items)
        if (ticketsRes.items.length > 0) {
          setSelectedTicket(ticketsRes.items[0].uuid)
        }
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [id])

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  if (!workshop) {
    return (
      <div className="min-h-[60vh] flex flex-col items-center justify-center">
        <h2 className="text-xl font-bold text-text-primary mb-2">Workshop not found</h2>
        <p className="text-sm text-text-secondary mb-6">
          The workshop you're looking for doesn't exist or has been removed.
        </p>
        <Link to="/explore">
          <Button>Browse Workshops</Button>
        </Link>
      </div>
    )
  }

  const spotsLeft = workshop.capacity - workshop.registeredCount
  const relatedWorkshops: Workshop[] = []
  const selected = tickets.find((t) => t.uuid === selectedTicket)
  const selectedPrice = selected?.price ?? 0

  function handleBookNow() {
    if (!isAuthenticated) {
      navigate(`/login?redirect=/workshop/${id}`)
      return
    }
    navigate(`/checkout/${id}?ticket=${selectedTicket}`)
  }

  return (
    <div className="bg-surface-0">
      {/* Hero Image */}
      <section className="relative h-[300px] sm:h-[400px] lg:h-[480px]">
        {workshop.image ? (
          <img
            src={workshop.image}
            alt={workshop.title}
            className="w-full h-full object-cover"
          />
        ) : (
          <div className="w-full h-full bg-surface-200" />
        )}
        <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-black/30 to-transparent" />
        <div className="absolute inset-0 flex flex-col justify-end">
          <div className="max-w-7xl mx-auto w-full px-4 sm:px-6 lg:px-8 pb-8 sm:pb-10">
            <div className="flex items-center gap-2 mb-3">
              <Badge variant="primary" size="md">
                {workshop.category}
              </Badge>
              <Badge variant="default" size="md" className="capitalize">
                {workshop.difficultyLevel}
              </Badge>
              {spotsLeft <= 5 && spotsLeft > 0 && (
                <Badge variant="warning" size="md">
                  {spotsLeft} spots left
                </Badge>
              )}
            </div>
            <h1 className="text-2xl sm:text-3xl lg:text-4xl font-bold text-white mb-3 leading-tight max-w-3xl">
              {workshop.title}
            </h1>
            <div className="flex flex-wrap items-center gap-4 text-white/80 text-sm">
              <span className="flex items-center gap-1.5">
                <Calendar className="w-4 h-4" />
                {workshop.date}
              </span>
              <span className="flex items-center gap-1.5">
                <Clock className="w-4 h-4" />
                {workshop.startTime} – {workshop.endTime}
              </span>
              <span className="flex items-center gap-1.5">
                <MapPin className="w-4 h-4" />
                {workshop.location}
              </span>
            </div>
          </div>
        </div>

        {/* Floating actions */}
        <div className="absolute top-4 right-4 flex items-center gap-2">
          <button
            onClick={() => setIsWishlisted(!isWishlisted)}
            className="w-10 h-10 rounded-full bg-white/20 backdrop-blur-sm flex items-center justify-center text-white hover:bg-white/30 transition-colors"
          >
            <Heart className={`w-5 h-5 ${isWishlisted ? 'fill-red-400 text-red-400' : ''}`} />
          </button>
          <button className="w-10 h-10 rounded-full bg-white/20 backdrop-blur-sm flex items-center justify-center text-white hover:bg-white/30 transition-colors">
            <Share2 className="w-5 h-5" />
          </button>
        </div>
      </section>

      {/* Main Content */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
        <div className="flex flex-col lg:flex-row gap-8 lg:gap-10">
          {/* Left Column */}
          <div className="flex-1 min-w-0">
            {/* Organizer Card */}
            <div className="bg-white rounded-xl border border-border-light p-5 mb-8">
              <div className="flex items-center gap-4">
                <div className="w-14 h-14 rounded-full bg-primary-100 flex items-center justify-center ring-2 ring-primary-100 shrink-0">
                  <span className="text-lg font-bold text-primary-600">
                    {workshop.organizerName.charAt(0).toUpperCase()}
                  </span>
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-xs text-text-tertiary mb-0.5">Hosted by</p>
                  <h3 className="font-semibold text-text-primary">{workshop.organizerName}</h3>
                  <p className="text-sm text-text-secondary">Handmade crafts & creative workshops</p>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  <button className="w-8 h-8 rounded-full bg-surface-50 flex items-center justify-center text-text-tertiary hover:text-primary-600 hover:bg-primary-50 transition-colors">
                    <Globe className="w-4 h-4" />
                  </button>
                  <button className="w-8 h-8 rounded-full bg-surface-50 flex items-center justify-center text-text-tertiary hover:text-primary-600 hover:bg-primary-50 transition-colors">
                    <ExternalLink className="w-4 h-4" />
                  </button>
                </div>
              </div>
            </div>

            {/* About Section */}
            <div className="mb-10">
              <h2 className="text-xl font-bold text-text-primary mb-4">
                About the Workshop
              </h2>
              <p className="text-text-secondary leading-relaxed">
                {workshop.fullDescription}
              </p>
            </div>

            {/* What's Included / Facilities */}
            {workshop.tags.length > 0 && (
              <div className="mb-10">
                <h2 className="text-xl font-bold text-text-primary mb-5">
                  What&apos;s Included
                </h2>
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                  {workshop.tags.map((facility) => (
                    <div key={facility} className="bg-primary-50 rounded-xl p-5 text-center">
                      <div className="w-10 h-10 rounded-full bg-primary-100 flex items-center justify-center mx-auto mb-3">
                        <Sparkles className="w-5 h-5 text-primary-600" />
                      </div>
                      <p className="text-sm font-semibold text-text-primary">{facility}</p>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* When & Where */}
            <div className="mb-10">
              <h2 className="text-xl font-bold text-text-primary mb-5">
                When &amp; Where
              </h2>
              <div className="bg-white rounded-xl border border-border-light overflow-hidden">
                <div className="p-5">
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-6">
                    <div>
                      <div className="flex items-center gap-3 mb-4">
                        <div className="w-10 h-10 rounded-lg bg-primary-50 flex items-center justify-center">
                          <Calendar className="w-5 h-5 text-primary-600" />
                        </div>
                        <div>
                          <p className="text-sm font-semibold text-text-primary">Date</p>
                          <p className="text-sm text-text-secondary">{workshop.date}</p>
                        </div>
                      </div>
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-primary-50 flex items-center justify-center">
                          <Clock className="w-5 h-5 text-primary-600" />
                        </div>
                        <div>
                          <p className="text-sm font-semibold text-text-primary">Time</p>
                          <p className="text-sm text-text-secondary">
                            {workshop.startTime} – {workshop.endTime}
                          </p>
                        </div>
                      </div>
                    </div>
                    <div>
                      <div className="flex items-center gap-3 mb-4">
                        <div className="w-10 h-10 rounded-lg bg-primary-50 flex items-center justify-center">
                          <MapPin className="w-5 h-5 text-primary-600" />
                        </div>
                        <div>
                          <p className="text-sm font-semibold text-text-primary">Location</p>
                          <p className="text-sm text-text-secondary">{workshop.location}</p>
                        </div>
                      </div>
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-primary-50 flex items-center justify-center">
                          <Users className="w-5 h-5 text-primary-600" />
                        </div>
                        <div>
                          <p className="text-sm font-semibold text-text-primary">Capacity</p>
                          <p className="text-sm text-text-secondary">
                            {workshop.registeredCount}/{workshop.capacity} registered
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                {/* Map Placeholder */}
                <div className="h-48 bg-surface-100 flex items-center justify-center border-t border-border-light">
                  <div className="text-center">
                    <MapPin className="w-8 h-8 text-text-tertiary mx-auto mb-2" />
                    <p className="text-sm text-text-tertiary">Map view</p>
                    <p className="text-xs text-text-tertiary">{workshop.location}</p>
                  </div>
                </div>
              </div>
            </div>

            {/* Tags */}
            {workshop.tags.length > 0 && (
              <div className="mb-10">
                <h2 className="text-xl font-bold text-text-primary mb-4">Tags</h2>
                <div className="flex flex-wrap gap-2">
                  {workshop.tags.map((tag) => (
                    <span
                      key={tag}
                      className="px-3 py-1.5 rounded-full bg-surface-50 text-sm text-text-secondary border border-border-light"
                    >
                      #{tag}
                    </span>
                  ))}
                </div>
              </div>
            )}
          </div>

          {/* Right Sidebar — Pricing */}
          <div className="w-full lg:w-[380px] shrink-0">
            <div className="sticky top-20">
              <div className="bg-white rounded-xl border border-border-light shadow-sm overflow-hidden">
                {/* Header */}
                <div className="p-5 border-b border-border-light">
                  <div className="flex items-center justify-between mb-3">
                    <div className="flex items-center gap-1.5">
                      <Star className="w-4 h-4 text-amber-400 fill-amber-400" />
                      <span className="text-sm font-medium text-text-primary">{workshop.rating}</span>
                      <span className="text-xs text-text-tertiary">({workshop.reviewCount} reviews)</span>
                    </div>
                    <Badge variant={spotsLeft <= 5 ? 'warning' : 'success'} size="sm">
                      {spotsLeft} spots left
                    </Badge>
                  </div>
                  <p className="text-xs text-text-tertiary">
                    {workshop.workshopType === 'in-person' ? 'In-Person Event' : 'Online Event'}
                  </p>
                </div>

                {/* Ticket Tiers from API */}
                <div className="p-5 space-y-3">
                  {tickets.length === 0 && (
                    <p className="text-sm text-text-tertiary text-center py-4">No tickets available</p>
                  )}
                  {tickets.map((ticket) => {
                    const isSelected = selectedTicket === ticket.uuid
                    return (
                      <button
                        key={ticket.uuid}
                        onClick={() => setSelectedTicket(ticket.uuid)}
                        className={`w-full text-left rounded-xl border-2 p-4 transition-all ${
                          isSelected
                            ? 'border-primary-500 bg-primary-50/50'
                            : 'border-border-light hover:border-primary-200'
                        }`}
                      >
                        <div className="flex items-center justify-between mb-1">
                          <div className="flex items-center gap-2">
                            <div
                              className={`w-4 h-4 rounded-full border-2 flex items-center justify-center ${
                                isSelected ? 'border-primary-500' : 'border-border-default'
                              }`}
                            >
                              {isSelected && <div className="w-2 h-2 rounded-full bg-primary-500" />}
                            </div>
                            <span className="font-semibold text-sm text-text-primary">{ticket.name}</span>
                          </div>
                          <span className="text-lg font-bold text-text-primary">
                            {ticket.price === 0 ? 'Free' : `Rp ${ticket.price.toLocaleString('id-ID')}`}
                          </span>
                        </div>
                        {ticket.description && (
                          <p className="text-xs text-text-secondary ml-6">{ticket.description}</p>
                        )}
                      </button>
                    )
                  })}
                </div>

                {/* CTA */}
                <div className="p-5 border-t border-border-light space-y-3">
                  {isAuthenticated ? (
                    <>
                      <Button className="w-full" size="lg" onClick={handleBookNow}>
                        <Ticket className="w-4 h-4" />
                        {selectedPrice === 0 ? 'Register Now' : `Book Your Spot — Rp ${selectedPrice.toLocaleString('id-ID')}`}
                        <ArrowRight className="w-4 h-4" />
                      </Button>
                      <Button variant="secondary" className="w-full" size="md">
                        <Calendar className="w-4 h-4" />
                        Add to Calendar
                      </Button>
                    </>
                  ) : (
                    <>
                      <Button className="w-full" size="lg" onClick={handleBookNow}>
                        {selectedPrice === 0 ? 'Register Now' : `Book Your Spot — Rp ${selectedPrice.toLocaleString('id-ID')}`}
                        <ArrowRight className="w-4 h-4" />
                      </Button>
                      <Button variant="secondary" className="w-full" size="md">
                        <Calendar className="w-4 h-4" />
                        Add to Calendar
                      </Button>
                    </>
                  )}
                </div>

                {/* Trust signals */}
                <div className="px-5 pb-5">
                  <div className="flex items-center gap-4 text-xs text-text-tertiary">
                    <span className="flex items-center gap-1">
                      <Check className="w-3.5 h-3.5 text-success-500" />
                      Free cancellation
                    </span>
                    <span className="flex items-center gap-1">
                      <Check className="w-3.5 h-3.5 text-success-500" />
                      Secure payment
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Related Workshops */}
      {relatedWorkshops.length > 0 && (
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-12">
          <div className="flex items-end justify-between mb-6">
            <div>
              <h2 className="text-xl sm:text-2xl font-bold text-text-primary">You Might Also Like</h2>
              <p className="mt-1 text-sm text-text-secondary">Explore similar workshops</p>
            </div>
            <Link
              to="/explore"
              className="hidden sm:flex items-center gap-1 text-sm font-medium text-primary-600 hover:text-primary-700 transition-colors"
            >
              See All
              <ChevronRight className="w-4 h-4" />
            </Link>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
            {relatedWorkshops.map((w) => {
              const wSpotsLeft = w.capacity - w.registeredCount
              return (
                <Link
                  key={w.uuid}
                  to={`/workshop/${w.uuid}`}
                  className="group bg-white rounded-xl border border-border-light overflow-hidden hover:shadow-lg hover:border-border-default transition-all duration-300"
                >
                  <div className="aspect-[4/3] overflow-hidden relative">
                    {w.image ? (
                      <img
                        src={w.image}
                        alt={w.title}
                        className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                      />
                    ) : (
                      <div className="w-full h-full bg-surface-200" />
                    )}
                    {wSpotsLeft <= 3 && wSpotsLeft > 0 && (
                      <span className="absolute top-3 right-3 inline-flex items-center px-2 py-1 rounded-full text-xs font-semibold bg-danger-500 text-white">
                        {wSpotsLeft} spots left
                      </span>
                    )}
                  </div>
                  <div className="p-4">
                    <h3 className="font-semibold text-text-primary group-hover:text-primary-600 transition-colors line-clamp-2 mb-2">
                      {w.title}
                    </h3>
                    <div className="flex items-center gap-3 text-xs text-text-tertiary mb-3">
                      <span className="flex items-center gap-1">
                        <Calendar className="w-3.5 h-3.5" />
                        {w.date}
                      </span>
                      <span className="flex items-center gap-1">
                        <MapPin className="w-3.5 h-3.5" />
                        {w.location.split(',')[0]}
                      </span>
                    </div>
                    <div className="flex items-center justify-between pt-3 border-t border-border-light">
                      <div className="flex items-center gap-1">
                        <Star className="w-4 h-4 text-amber-400 fill-amber-400" />
                        <span className="text-sm font-medium text-text-primary">{w.rating}</span>
                        <span className="text-xs text-text-tertiary">({w.reviewCount})</span>
                      </div>
                      <span className="text-sm font-bold text-primary-600">Rp {w.price.toLocaleString('id-ID')}</span>
                    </div>
                  </div>
                </Link>
              )
            })}
          </div>
        </section>
      )}
    </div>
  )
}
