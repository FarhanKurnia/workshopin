import { useState, useEffect } from 'react'
import { useParams, Link, Navigate, useSearchParams, useNavigate } from 'react-router-dom'
import {
  User,
  CreditCard,
  QrCode,
  Building2,
  Lock,
  CheckCircle2,
  ArrowRight,
  ChevronRight,
} from 'lucide-react'
import { Button, Input, Modal, Toggle } from '@/components/ui'
import { useAuth } from '@/contexts/AuthContext'
import * as eventService from '@/services/events'
import * as ticketService from '@/services/tickets'
import * as participantService from '@/services/participants'
import * as transactionService from '@/services/transactions'
import { eventToWorkshop, type Workshop } from '@/types'
import type { Ticket as ApiTicket } from '@/types/ticket'
import { ApiError } from '@/lib/api'

type PaymentMethod = 'qris' | 'va' | 'ewallet' | 'credit_card'

const paymentMethods: { key: PaymentMethod; label: string; desc: string; icon: React.ReactNode }[] = [
  { key: 'qris', label: 'QRIS', desc: 'Instant Payment', icon: <QrCode className="w-5 h-5" /> },
  { key: 'va', label: 'Bank Transfer', desc: 'VA Verification', icon: <Building2 className="w-5 h-5" /> },
  { key: 'credit_card', label: 'Credit Card', desc: 'Visa / Mastercard', icon: <CreditCard className="w-5 h-5" /> },
]

export default function CheckoutPage() {
  const { id } = useParams<{ id: string }>()
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const ticketUuid = searchParams.get('ticket')
  const { isAuthenticated, isLoading: authLoading, user } = useAuth()

  const [workshop, setWorkshop] = useState<Workshop | null>(null)
  const [ticket, setTicket] = useState<ApiTicket | null>(null)
  const [loading, setLoading] = useState(true)

  const [fullName, setFullName] = useState(user?.name ?? '')
  const [email, setEmail] = useState(user?.email ?? '')
  const [phone, setPhone] = useState('')
  const [useProfile, setUseProfile] = useState(!!user?.name)
  const [selectedPayment, setSelectedPayment] = useState<PaymentMethod>('qris')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [showSuccess, setShowSuccess] = useState(false)

  useEffect(() => {
    if (!id) return
    Promise.all([
      eventService.getEvent(id),
      ticketUuid
        ? ticketService.listEventTickets(id, { page: 1, page_size: 20 })
        : Promise.resolve({ items: [] as ApiTicket[] }),
    ])
      .then(([event, ticketsRes]) => {
        setWorkshop(eventToWorkshop(event))
        const found = ticketsRes.items.find((t) => t.uuid === ticketUuid)
        setTicket(found ?? null)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [id, ticketUuid])

  useEffect(() => {
    if (useProfile && user) {
      setFullName(user.name)
      setEmail(user.email)
    }
  }, [useProfile, user])

  const price = ticket?.price ?? 0
  const serviceFee = 0
  const total = price + serviceFee

  if (authLoading) {
    return (
      <div className="min-h-screen bg-surface-0 flex items-center justify-center">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  if (!isAuthenticated) return <Navigate to="/login" replace />

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <div className="w-8 h-8 border-4 border-primary-200 border-t-primary-500 rounded-full animate-spin" />
      </div>
    )
  }

  async function handleCheckout() {
    if (!id || !ticketUuid) {
      setError('Missing ticket information')
      return
    }
    if (!fullName.trim()) {
      setError('Please enter your full name')
      return
    }
    if (!email.trim()) {
      setError('Please enter your email')
      return
    }

    setError('')
    setSubmitting(true)

    try {
      const participant = await participantService.registerForEvent(id, {
        ticket_uuid: ticketUuid,
        participant_name: fullName,
        participant_email: email,
        participant_phone: phone,
      })

      if (price > 0) {
        await transactionService.createPayment({
          participant_uuid: participant.uuid,
          payment_method: selectedPayment,
        })
      }

      setShowSuccess(true)
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message || 'Checkout failed. Please try again.')
      } else {
        setError('Checkout failed. Please try again.')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-screen bg-surface-50">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10">
        {/* Breadcrumb */}
        <div className="flex items-center gap-1.5 text-sm text-text-tertiary mb-6">
          <Link to={`/workshop/${id}`} className="hover:text-primary-600 transition-colors">
            Workshop
          </Link>
          <ChevronRight className="w-4 h-4" />
          <span className="text-text-primary">Checkout</span>
        </div>

        {error && (
          <div className="mb-4 p-3 rounded-lg bg-danger-50 border border-danger-100 text-sm text-danger-600">
            {error}
          </div>
        )}

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 lg:gap-8">
          {/* Left Column */}
          <div className="lg:col-span-2 space-y-6">
            {/* Participant Information */}
            <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
              <div className="flex items-center justify-between mb-5">
                <div className="flex items-center gap-2">
                  <User className="w-5 h-5 text-primary-500" />
                  <h2 className="text-base font-semibold text-text-primary">Participant Information</h2>
                </div>
                <Toggle checked={useProfile} onChange={setUseProfile} label="Use profile information" />
              </div>

              <div className="space-y-4">
                <Input
                  label="Full Name"
                  placeholder="John Doe"
                  value={fullName}
                  onChange={(e) => setFullName(e.target.value)}
                  required
                />
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <Input
                    label="Email Address"
                    type="email"
                    placeholder="john@example.com"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    required
                  />
                  <Input
                    label="Phone Number"
                    placeholder="+62 812-3456-7890"
                    value={phone}
                    onChange={(e) => setPhone(e.target.value)}
                  />
                </div>
              </div>

              <p className="text-xs text-text-tertiary mt-4">
                Your identity data is encrypted and used only for attendance verification.
              </p>
            </div>

            {/* Payment Method — only show if ticket has a price */}
            {price > 0 && (
              <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
                <div className="flex items-center gap-2 mb-5">
                  <CreditCard className="w-5 h-5 text-primary-500" />
                  <h2 className="text-base font-semibold text-text-primary">Payment Method</h2>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                  {paymentMethods.map((method) => (
                    <button
                      key={method.key}
                      type="button"
                      onClick={() => setSelectedPayment(method.key)}
                      className={`flex items-center gap-3 p-4 rounded-xl border-2 transition-colors ${
                        selectedPayment === method.key
                          ? 'border-primary-500 bg-primary-50/50'
                          : 'border-border-light hover:border-primary-200'
                      }`}
                    >
                      <div
                        className={`w-10 h-10 rounded-lg flex items-center justify-center ${
                          selectedPayment === method.key
                            ? 'bg-primary-100 text-primary-600'
                            : 'bg-surface-50 text-text-secondary'
                        }`}
                      >
                        {method.icon}
                      </div>
                      <div className="text-left">
                        <p className="text-sm font-semibold text-text-primary">{method.label}</p>
                        <p className="text-xs text-text-tertiary">{method.desc}</p>
                      </div>
                    </button>
                  ))}
                </div>
              </div>
            )}
          </div>

          {/* Right Column — Order Summary */}
          <div className="lg:col-span-1">
            <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6 sticky top-24">
              <h2 className="text-base font-semibold text-text-primary mb-5">Order Summary</h2>

              {/* Workshop Info */}
              {workshop && (
                <div className="flex gap-3 mb-5">
                  {workshop.image ? (
                    <img
                      src={workshop.image}
                      alt={workshop.title}
                      className="w-16 h-16 rounded-lg object-cover shrink-0"
                    />
                  ) : (
                    <div className="w-16 h-16 rounded-lg bg-surface-100 shrink-0" />
                  )}
                  <div className="min-w-0">
                    <p className="text-sm font-semibold text-text-primary line-clamp-2">{workshop.title}</p>
                    <p className="text-xs text-text-secondary mt-1">{workshop.date} • {workshop.startTime}</p>
                  </div>
                </div>
              )}

              {/* Ticket Info */}
              {ticket && (
                <div className="flex items-center justify-between py-3 border-t border-border-light">
                  <p className="text-sm text-text-secondary">{ticket.name}</p>
                  <p className="text-sm font-semibold text-text-primary">
                    {ticket.price === 0 ? 'Free' : `Rp ${ticket.price.toLocaleString('id-ID')}`}
                  </p>
                </div>
              )}

              {/* Pricing */}
              <div className="space-y-3 py-4 border-t border-b border-border-light">
                <div className="flex items-center justify-between">
                  <p className="text-sm text-text-secondary">Ticket Price</p>
                  <p className="text-sm font-semibold text-text-primary">
                    {price === 0 ? 'Free' : `Rp ${price.toLocaleString('id-ID')}`}
                  </p>
                </div>
                <div className="flex items-center justify-between">
                  <p className="text-sm text-text-secondary">Service Fee</p>
                  <p className="text-sm text-text-secondary">{serviceFee === 0 ? 'Free' : `Rp ${serviceFee.toLocaleString('id-ID')}`}</p>
                </div>
                {price > 0 && (
                  <div className="flex items-center justify-between pt-2 border-t border-border-light">
                    <p className="text-sm font-semibold text-text-primary">Total</p>
                    <p className="text-lg font-bold text-primary-600">Rp {total.toLocaleString('id-ID')}</p>
                  </div>
                )}
              </div>

              {/* CTA */}
              <div className="mt-5">
                <Button
                  className="w-full"
                  size="lg"
                  disabled={submitting}
                  onClick={handleCheckout}
                >
                  {submitting
                    ? 'Processing...'
                    : price === 0
                      ? 'Confirm Registration'
                      : `Complete Payment — Rp ${total.toLocaleString('id-ID')}`}
                  {!submitting && <ArrowRight className="w-4 h-4" />}
                </Button>
              </div>

              <div className="flex items-center justify-center gap-1.5 mt-3 text-xs text-text-tertiary">
                <Lock className="w-3.5 h-3.5" />
                Secure encrypted checkout
              </div>

              {/* Satisfaction Guarantee */}
              <div className="mt-5 p-3 rounded-lg bg-success-50/60 border border-success-100">
                <div className="flex items-center gap-2">
                  <CheckCircle2 className="w-5 h-5 text-success-500 shrink-0" />
                  <div>
                    <p className="text-sm font-semibold text-success-700">100% Satisfaction Guarantee</p>
                    <p className="text-xs text-success-600 mt-0.5">Full refund if the workshop is cancelled</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Success Modal */}
      <Modal
        open={showSuccess}
        onClose={() => {
          setShowSuccess(false)
          navigate('/my-workshops')
        }}
        footer={
          <Button
            onClick={() => {
              setShowSuccess(false)
              navigate('/my-workshops')
            }}
          >
            Go to My Workshops
          </Button>
        }
      >
        <div className="flex flex-col items-center text-center py-4">
          <div className="w-16 h-16 rounded-full bg-success-100 flex items-center justify-center mb-4">
            <CheckCircle2 className="w-8 h-8 text-success-600" />
          </div>
          <h3 className="text-lg font-semibold text-text-primary mb-1">
            {price === 0 ? 'Registration Confirmed!' : 'Payment Successful!'}
          </h3>
          <p className="text-sm text-text-secondary mb-1">
            "{workshop?.title}"
          </p>
          <p className="text-sm text-text-tertiary">
            {price === 0
              ? 'You\'re all set! Check your email for the confirmation details.'
              : 'Your payment has been processed. Check your email for the receipt and ticket details.'}
          </p>
        </div>
      </Modal>
    </div>
  )
}
