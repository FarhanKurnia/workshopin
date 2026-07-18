import { useState, useEffect } from 'react'
import { useParams, Link } from 'react-router-dom'
import {
  Calendar,
  Clock,
  MapPin,
  Share2,
  Pencil,
  Download,
  TrendingUp,
  ChevronRight,
} from 'lucide-react'
import { Button, Badge, Toggle, StatusBadge } from '@/components/ui'
import * as eventService from '@/services/events'
import * as participantService from '@/services/participants'
import { eventToWorkshop, type Workshop } from '@/types'
import type { Participant as ApiParticipant } from '@/types/participant'

type DetailTab = 'participants' | 'settlement' | 'info'

type UIParticipant = {
  id: string
  name: string
  email: string
  ticketType: 'early_bird' | 'standard' | 'premium'
  paymentStatus: 'received' | 'pending'
  attended: boolean
}

function apiParticipantToUI(p: ApiParticipant): UIParticipant {
  return {
    id: p.uuid,
    name: p.participant_name,
    email: p.participant_email,
    ticketType: 'standard',
    paymentStatus: p.registration_status === 'registered' ? 'received' : 'pending',
    attended: p.attendance_status === 'checked_in',
  }
}

export default function DetailWorkshopPage() {
  const { id } = useParams<{ id: string }>()
  const [activeTab, setActiveTab] = useState<DetailTab>('participants')
  const [workshop, setWorkshop] = useState<Workshop | null>(null)
  const [participants, setParticipants] = useState<UIParticipant[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!id) return
    setLoading(true)
    Promise.all([
      eventService.getEvent(id).then((event) => eventToWorkshop(event)),
      participantService.listEventParticipants(id).then((res) => res.items.map(apiParticipantToUI)),
    ])
      .then(([w, p]) => {
        setWorkshop(w)
        setParticipants(p)
      })
      .catch(() => {
        setWorkshop(null)
      })
      .finally(() => setLoading(false))
  }, [id])

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <p className="text-text-secondary">Loading...</p>
      </div>
    )
  }

  if (!workshop) {
    return (
      <div className="flex flex-col items-center justify-center min-h-[40vh]">
        <h2 className="text-lg font-bold text-text-primary mb-2">Workshop not found</h2>
        <Link to="/organizer/workshops">
          <Button variant="secondary" size="sm">Back to Workshops</Button>
        </Link>
      </div>
    )
  }

  const revenue = workshop.registeredCount * workshop.price
  const attendanceRate = Math.round((participants.filter((p) => p.attended).length / Math.max(participants.length, 1)) * 100)
  const pendingAmount = participants.filter((p) => p.paymentStatus === 'pending').length * workshop.price

  return (
    <div>
      {/* Breadcrumb */}
      <div className="flex items-center gap-1.5 text-sm text-text-tertiary mb-4">
        <Link to="/organizer/workshops" className="hover:text-primary-600 transition-colors">
          Workshops
        </Link>
        <ChevronRight className="w-4 h-4" />
        <span className="text-text-primary">Details</span>
      </div>

      {/* Workshop Header */}
      <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-4 mb-6">
        <div>
          <h1 className="text-xl sm:text-2xl font-bold text-text-primary mb-2">
            {workshop.title}
          </h1>
          <div className="flex flex-wrap items-center gap-3 text-sm text-text-secondary">
            <span className="flex items-center gap-1.5">
              <Calendar className="w-4 h-4" />
              {workshop.date || 'Not Scheduled'}
            </span>
            <span className="flex items-center gap-1.5">
              <Clock className="w-4 h-4" />
              {workshop.startTime && workshop.endTime
                ? `${workshop.startTime} — ${workshop.endTime}`
                : 'Not Scheduled'}
            </span>
            <span className="flex items-center gap-1.5">
              <MapPin className="w-4 h-4" />
              {workshop.location || 'Not Set'}
            </span>
          </div>
        </div>
        <div className="flex items-center gap-2 shrink-0">
          <Button variant="secondary" size="sm">
            <Share2 className="w-4 h-4" />
            Share Event
          </Button>
          <Link to={`/organizer/workshops/${workshop.id}/edit`}>
            <Button size="sm">
              <Pencil className="w-4 h-4" />
              Edit Workshop
            </Button>
          </Link>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-6">
        <div className="bg-white rounded-xl border border-border-light p-5">
          <p className="text-xs font-medium text-text-tertiary uppercase tracking-wide mb-2">
            Total Registered
          </p>
          <p className="text-2xl font-bold text-text-primary mb-2">
            {workshop.registeredCount} / {workshop.capacity}
          </p>
          <div className="w-full h-2 bg-surface-100 rounded-full overflow-hidden">
            <div
              className="h-full bg-primary-500 rounded-full transition-all"
              style={{ width: `${(workshop.registeredCount / workshop.capacity) * 100}%` }}
            />
          </div>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-5">
          <p className="text-xs font-medium text-text-tertiary uppercase tracking-wide mb-2">
            Attendance Rate
          </p>
          <div className="flex items-end gap-2">
            <p className="text-2xl font-bold text-text-primary">{attendanceRate}%</p>
            <span className="flex items-center gap-1 text-xs font-medium text-success-600 mb-1">
              <TrendingUp className="w-3 h-3" />
              +3% from last
            </span>
          </div>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-5">
          <p className="text-xs font-medium text-text-tertiary uppercase tracking-wide mb-2">
            Total Revenue
          </p>
          <p className="text-2xl font-bold text-text-primary">Rp {revenue.toLocaleString('id-ID')}</p>
          {pendingAmount > 0 && (
            <p className="text-xs text-text-secondary mt-1">
              Pending: Rp {pendingAmount.toLocaleString('id-ID')}
            </p>
          )}
        </div>
      </div>

      {/* Tabs */}
      <div className="bg-white rounded-xl border border-border-light overflow-hidden">
        <div className="flex border-b border-border-light">
          {(['participants', 'settlement', 'info'] as DetailTab[]).map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`px-5 py-3.5 text-sm font-medium capitalize transition-colors relative ${
                activeTab === tab
                  ? 'text-primary-600'
                  : 'text-text-secondary hover:text-text-primary'
              }`}
            >
              {tab === 'info' ? 'Workshop Info' : tab}
              {activeTab === tab && (
                <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-primary-500 rounded-full" />
              )}
            </button>
          ))}
        </div>

        <div className="p-5 sm:p-6">
          {/* Participants Tab */}
          {activeTab === 'participants' && (
            <div>
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 mb-5">
                <div className="flex items-center gap-2">
                  <h3 className="text-base font-semibold text-text-primary">
                    Registered Participants
                  </h3>
                  <Badge variant="primary" size="sm">{participants.length} Total</Badge>
                </div>
                <Button variant="secondary" size="sm">
                  <Download className="w-4 h-4" />
                  Export CSV
                </Button>
              </div>

              {/* Table */}
              <div className="overflow-x-auto -mx-5 sm:-mx-6">
                <table className="w-full min-w-[600px]">
                  <thead>
                    <tr className="border-b border-border-light">
                      <th className="text-left px-5 sm:px-6 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">
                        Name
                      </th>
                      <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">
                        Email
                      </th>
                      <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">
                        Ticket Type
                      </th>
                      <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">
                        Payment
                      </th>
                      <th className="text-left px-4 py-3 text-xs font-medium text-text-tertiary uppercase tracking-wide">
                        Attendance
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {participants.map((p) => (
                      <ParticipantRow key={p.id} participant={p} />
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* Settlement Tab */}
          {activeTab === 'settlement' && (
            <div className="space-y-4">
              <h3 className="text-base font-semibold text-text-primary">Settlement Details</h3>
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                <div className="bg-surface-50 rounded-xl p-4">
                  <p className="text-xs text-text-tertiary mb-1">Gross Revenue</p>
                  <p className="text-lg font-bold text-text-primary">Rp {revenue.toLocaleString('id-ID')}</p>
                </div>
                <div className="bg-surface-50 rounded-xl p-4">
                  <p className="text-xs text-text-tertiary mb-1">Platform Fee (10%)</p>
                  <p className="text-lg font-bold text-danger-500">-Rp {Math.round(revenue * 0.1).toLocaleString('id-ID')}</p>
                </div>
                <div className="bg-surface-50 rounded-xl p-4">
                  <p className="text-xs text-text-tertiary mb-1">Net Payout</p>
                  <p className="text-lg font-bold text-primary-600">Rp {Math.round(revenue * 0.9).toLocaleString('id-ID')}</p>
                </div>
              </div>
              <div className="flex items-center justify-between pt-4 border-t border-border-light">
                <StatusBadge status="pending" />
                <Link to={`/organizer/settlements/request/${workshop.id}`}>
                  <Button size="sm">Request Settlement</Button>
                </Link>
              </div>
            </div>
          )}

          {/* Workshop Info Tab */}
          {activeTab === 'info' && (
            <div className="space-y-5">
              <div>
                <h3 className="text-sm font-semibold text-text-tertiary uppercase tracking-wide mb-2">
                  Description
                </h3>
                <p className="text-sm text-text-secondary leading-relaxed">
                  {workshop.fullDescription}
                </p>
              </div>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Category</p>
                  <p className="text-sm font-medium text-text-primary">{workshop.category}</p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Difficulty</p>
                  <p className="text-sm font-medium text-text-primary capitalize">{workshop.difficultyLevel}</p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Price</p>
                  <p className="text-sm font-medium text-text-primary">Rp {workshop.price.toLocaleString('id-ID')}</p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Type</p>
                  <p className="text-sm font-medium text-text-primary capitalize">{workshop.workshopType}</p>
                </div>
              </div>
              <div>
                <h3 className="text-sm font-semibold text-text-tertiary uppercase tracking-wide mb-2">
                  Tags
                </h3>
                <div className="flex flex-wrap gap-2">
                  {workshop.tags.map((tag) => (
                    <span
                      key={tag}
                      className="px-2.5 py-1 rounded-full bg-surface-50 text-xs text-text-secondary border border-border-light"
                    >
                      #{tag}
                    </span>
                  ))}
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

function ParticipantRow({ participant }: { participant: UIParticipant }) {
  const [attended, setAttended] = useState(participant.attended)

  const initials = participant.name
    .split(' ')
    .map((n) => n[0])
    .join('')
    .toUpperCase()

  const colors = ['bg-primary-100 text-primary-700', 'bg-accent-100 text-accent-700', 'bg-warning-100 text-warning-700']
  const colorClass = colors[participant.name.length % colors.length]

  return (
    <tr className="border-b border-border-light last:border-0 hover:bg-surface-50/50 transition-colors">
      <td className="px-5 sm:px-6 py-3">
        <div className="flex items-center gap-3">
          <div className={`w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold ${colorClass}`}>
            {initials}
          </div>
          <span className="text-sm font-medium text-text-primary">{participant.name}</span>
        </div>
      </td>
      <td className="px-4 py-3 text-sm text-text-secondary">{participant.email}</td>
      <td className="px-4 py-3">
        <span className="text-xs font-medium text-text-secondary uppercase">
          {participant.ticketType.replace('_', ' ')}
        </span>
      </td>
      <td className="px-4 py-3">
        <StatusBadge status={participant.paymentStatus} size="sm" />
      </td>
      <td className="px-4 py-3">
        <Toggle checked={attended} onChange={setAttended} />
      </td>
    </tr>
  )
}
