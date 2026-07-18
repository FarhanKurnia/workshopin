import { useState, useEffect } from 'react'
import { Link, Navigate } from 'react-router-dom'
import {
  Calendar,
  MapPin,
  Ticket,
  Navigation,
  Star,
  FileText,
  Clock,
  X,
  Copy,
  Download,
} from 'lucide-react'
import { Button, Modal } from '@/components/ui'
import * as userService from '@/services/users'
import { eventToWorkshop, type Workshop } from '@/types'
import { useAuth } from '@/contexts/AuthContext'
import { generateTicketPdf } from '@/utils/ticket-pdf'

type Tab = 'upcoming' | 'past'

export default function MyWorkshopsPage() {
  const { isAuthenticated, isLoading, user } = useAuth()
  const [activeTab, setActiveTab] = useState<Tab>('upcoming')
  const [myWorkshops, setMyWorkshops] = useState<Workshop[]>([])
  const [pastWorkshops, setPastWorkshops] = useState<Workshop[]>([])
  const [ticketWorkshop, setTicketWorkshop] = useState<Workshop | null>(null)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    userService.getMyEvents({ page: 1, page_size: 20 }).then((res) => {
      const all = res.items.map(eventToWorkshop)
      setMyWorkshops(all.filter((w) => w.status !== 'completed'))
      setPastWorkshops(all.filter((w) => w.status === 'completed'))
    }).catch(() => {})
  }, [])

  if (isLoading) {
    return (
      <div className="min-h-screen bg-surface-0 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  if (!isAuthenticated) return <Navigate to="/login" replace />

  const workshops = activeTab === 'upcoming' ? myWorkshops : pastWorkshops

  function openTicket(ws: Workshop) {
    setTicketWorkshop(ws)
    setCopied(false)
  }

  function closeTicket() {
    setTicketWorkshop(null)
    setCopied(false)
  }

  function copyBookingCode() {
    if (ticketWorkshop) {
      navigator.clipboard.writeText(ticketWorkshop.uuid)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    }
  }

  function downloadTicketPdf() {
    if (!ticketWorkshop) return
    generateTicketPdf({
      title: ticketWorkshop.title,
      date: ticketWorkshop.date,
      startTime: ticketWorkshop.startTime,
      endTime: ticketWorkshop.endTime,
      location: ticketWorkshop.location,
      attendeeName: user?.name ?? 'Attendee',
      organizerName: ticketWorkshop.organizerName,
      bookingCode: ticketWorkshop.uuid.slice(0, 8).toUpperCase(),
    })
  }

  return (
    <div className="min-h-screen bg-surface-50">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10">
        {/* Page Header */}
        <div className="mb-6">
          <h1 className="text-xl sm:text-2xl font-bold text-text-primary">My Workshops</h1>
          <p className="text-sm text-text-secondary mt-0.5">
            Manage your workshop registrations and certificates.
          </p>
        </div>

        {/* Tabs */}
        <div className="flex items-center gap-1 mb-6 border-b border-border-light">
          {(['upcoming', 'past'] as Tab[]).map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors capitalize ${
                activeTab === tab
                  ? 'border-primary-500 text-primary-600'
                  : 'border-transparent text-text-tertiary hover:text-text-secondary'
              }`}
            >
              {tab}
            </button>
          ))}
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Workshop Cards */}
          <div className="lg:col-span-2 space-y-4">
            {workshops.map((ws) => (
              <div
                key={ws.uuid}
                className="bg-white rounded-xl border border-border-light overflow-hidden"
              >
                {/* Image */}
                {ws.image && (
                  <div className="relative">
                    <img
                      src={ws.image}
                      alt={ws.title}
                      className="w-full h-48 sm:h-56 object-cover"
                    />
                    <div className="absolute top-3 left-3 flex items-center gap-2">
                      <span
                        className={`inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold text-white ${
                          ws.status === 'confirmed'
                            ? 'bg-primary-500'
                            : ws.status === 'completed'
                            ? 'bg-surface-500'
                            : 'bg-warning-500'
                        }`}
                      >
                        {ws.status === 'confirmed' ? 'CONFIRMED' : ws.status === 'completed' ? 'COMPLETED' : ws.status.toUpperCase()}
                      </span>
                      {ws.featured && (
                        <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold text-white bg-amber-600">
                          <Star className="w-3 h-3 mr-1" />
                          Featured
                        </span>
                      )}
                    </div>
                  </div>
                )}

                {/* Content */}
                <div className="p-5">
                  <h3 className="text-lg font-bold text-text-primary mb-2">{ws.title}</h3>
                  <div className="space-y-1.5 mb-4">
                    <div className="flex items-center gap-2 text-sm text-text-secondary">
                      <Calendar className="w-4 h-4 text-text-tertiary" />
                      {ws.date} &bull; {ws.time}
                    </div>
                    <div className="flex items-center gap-2 text-sm text-text-secondary">
                      <MapPin className="w-4 h-4 text-text-tertiary" />
                      {ws.location}
                    </div>
                  </div>

                  <div className="flex items-center gap-3">
                    {ws.status === 'completed' ? (
                      <Link to={`/certificates`}>
                        <Button variant="secondary" size="sm">
                          <FileText className="w-4 h-4" />
                          View Certificate
                        </Button>
                      </Link>
                    ) : (
                      <>
                        <Button size="sm" onClick={() => openTicket(ws)}>
                          <Ticket className="w-4 h-4" />
                          View Ticket
                        </Button>
                        <Button variant="ghost" size="sm">
                          <Navigation className="w-4 h-4" />
                          Directions
                        </Button>
                      </>
                    )}
                  </div>
                </div>
              </div>
            ))}

            {workshops.length === 0 && (
              <div className="bg-white rounded-xl border border-border-light p-10 text-center">
                <p className="text-sm text-text-secondary">No {activeTab} workshops found.</p>
              </div>
            )}
          </div>

          {/* Sidebar */}
          <div className="space-y-5">
            {workshops.map((ws) => (
              <div key={`host-${ws.uuid}`} className="bg-white rounded-xl border border-border-light p-5">
                <p className="text-xs font-semibold text-text-tertiary uppercase tracking-wide mb-3">
                  Your Host
                </p>
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-full bg-primary-100 flex items-center justify-center shrink-0">
                    <span className="text-sm font-bold text-primary-600">
                      {ws.organizerName.charAt(0).toUpperCase()}
                    </span>
                  </div>
                  <div>
                    <p className="text-sm font-semibold text-text-primary">{ws.organizerName}</p>
                    <p className="text-xs text-text-secondary">{ws.organizerTitle}</p>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Ticket Modal */}
      <Modal
        open={!!ticketWorkshop}
        onClose={closeTicket}
        className="max-w-md"
      >
        {ticketWorkshop && (
          <div className="relative">
            <button
              onClick={closeTicket}
              className="absolute -top-1 -right-1 w-8 h-8 rounded-full bg-surface-100 flex items-center justify-center text-text-tertiary hover:text-text-primary hover:bg-surface-200 transition-colors z-10"
            >
              <X className="w-4 h-4" />
            </button>

            <div className="text-center mb-5">
              <div className="w-12 h-12 rounded-full bg-primary-100 flex items-center justify-center mx-auto mb-3">
                <Ticket className="w-6 h-6 text-primary-600" />
              </div>
              <h3 className="text-lg font-bold text-text-primary">Your Ticket</h3>
              <p className="text-xs text-text-tertiary mt-1">Show this at the entrance</p>
            </div>

            {/* Ticket Card */}
            <div className="rounded-xl border border-border-light overflow-hidden">
              {/* Banner */}
              {ticketWorkshop.image && (
                <img
                  src={ticketWorkshop.image}
                  alt={ticketWorkshop.title}
                  className="w-full h-36 object-cover"
                />
              )}

              {/* Details */}
              <div className="p-4 space-y-3">
                <h4 className="font-bold text-text-primary text-base leading-snug">
                  {ticketWorkshop.title}
                </h4>

                <div className="space-y-2 text-sm">
                  <div className="flex items-center gap-2 text-text-secondary">
                    <Calendar className="w-4 h-4 text-text-tertiary shrink-0" />
                    <span>{ticketWorkshop.date}</span>
                  </div>
                  <div className="flex items-center gap-2 text-text-secondary">
                    <Clock className="w-4 h-4 text-text-tertiary shrink-0" />
                    <span>{ticketWorkshop.startTime} – {ticketWorkshop.endTime}</span>
                  </div>
                  <div className="flex items-center gap-2 text-text-secondary">
                    <MapPin className="w-4 h-4 text-text-tertiary shrink-0" />
                    <span>{ticketWorkshop.location || 'Online'}</span>
                  </div>
                </div>

                {/* Dashed separator */}
                <div className="relative flex items-center gap-2 py-3">
                  <div className="w-3 h-3 rounded-full bg-surface-50 -ml-6 shrink-0" />
                  <div className="flex-1 border-t-2 border-dashed border-border-light" />
                  <div className="w-3 h-3 rounded-full bg-surface-50 -mr-6 shrink-0" />
                </div>

                {/* Attendee info */}
                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <p className="text-[10px] font-semibold text-text-tertiary uppercase tracking-wide">Attendee</p>
                    <p className="text-sm font-medium text-text-primary">{user?.name}</p>
                  </div>
                  <div>
                    <p className="text-[10px] font-semibold text-text-tertiary uppercase tracking-wide">Type</p>
                    <p className="text-sm font-medium text-text-primary">Standard</p>
                  </div>
                  <div>
                    <p className="text-[10px] font-semibold text-text-tertiary uppercase tracking-wide">Status</p>
                    <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-semibold bg-success-50 text-success-700">
                      Confirmed
                    </span>
                  </div>
                  <div>
                    <p className="text-[10px] font-semibold text-text-tertiary uppercase tracking-wide">Organizer</p>
                    <p className="text-sm font-medium text-text-primary">{ticketWorkshop.organizerName}</p>
                  </div>
                </div>

                {/* Booking Code */}
                <div className="bg-surface-50 rounded-lg p-3 text-center">
                  <p className="text-[10px] font-semibold text-text-tertiary uppercase tracking-wide mb-1">
                    Booking Code
                  </p>
                  <p className="text-base font-mono font-bold text-text-primary tracking-wider">
                    {ticketWorkshop.uuid.slice(0, 8).toUpperCase()}
                  </p>
                </div>
              </div>
            </div>

            {/* Actions */}
            <div className="flex items-center gap-2 mt-4">
              <Button
                variant="secondary"
                className="flex-1"
                size="sm"
                onClick={copyBookingCode}
              >
                <Copy className="w-4 h-4" />
                {copied ? 'Copied!' : 'Copy Code'}
              </Button>
              <Button className="flex-1" size="sm" onClick={downloadTicketPdf}>
                <Download className="w-4 h-4" />
                Download PDF
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  )
}
