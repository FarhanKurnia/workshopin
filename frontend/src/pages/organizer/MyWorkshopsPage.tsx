import { useState, useMemo, useEffect } from 'react'
import { Link } from 'react-router-dom'
import {
  Plus,
  Eye,
  Users,
  Pencil,
  Trash2,
  Upload,
  TrendingUp,
  Calendar,
  DollarSign,
  Search,
  Loader2,
} from 'lucide-react'
import { Button, StatusBadge, Select } from '@/components/ui'
import { ApiError } from '@/lib/api'
import * as eventService from '@/services/events'
import { eventToWorkshop, type Workshop } from '@/types'
import type { WorkshopStatus } from '@/types'

type TabFilter = 'all' | WorkshopStatus

const tabs: { label: string; value: TabFilter }[] = [
  { label: 'All', value: 'all' },
  { label: 'Upcoming', value: 'upcoming' },
  { label: 'Past', value: 'completed' },
  { label: 'Drafts', value: 'draft' },
]

const categoryOptions = [
  { value: 'all', label: 'All Categories' },
  { value: 'Pottery', label: 'Pottery' },
  { value: 'Cooking & Culinary', label: 'Cooking & Culinary' },
  { value: 'Photography', label: 'Photography' },
  { value: 'Painting & Drawing', label: 'Painting & Drawing' },
  { value: 'Crafts', label: 'Crafts' },
]

function WorkshopCardRow({
  workshop,
  onPublish,
  publishingId,
}: {
  workshop: Workshop
  onPublish: (uuid: string) => void
  publishingId: string | null
}) {
  const revenue = workshop.registeredCount * workshop.price
  const isDraft = workshop.status === 'draft'
  const isPublishing = publishingId === workshop.uuid

  return (
    <div className="bg-white rounded-xl border border-border-light p-4 sm:p-5 hover:shadow-md hover:border-border-default transition-all duration-200">
      <div className="flex flex-col sm:flex-row gap-4">
        {/* Thumbnail */}
        <div className="w-full sm:w-28 h-32 sm:h-24 rounded-lg overflow-hidden shrink-0 bg-surface-100">
          {workshop.image ? (
            <img
              src={workshop.image}
              alt={workshop.title}
              className="w-full h-full object-cover"
            />
          ) : (
            <div className="w-full h-full flex items-center justify-center text-text-tertiary">
              <Calendar className="w-6 h-6" />
            </div>
          )}
        </div>

        {/* Info + Actions */}
        <div className="flex-1 min-w-0 flex flex-col gap-3">
          {/* Top: badges + title + meta */}
          <div className="flex-1">
            <div className="flex flex-wrap items-center gap-2 mb-2">
              <span className="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-semibold uppercase bg-primary-50 text-primary-700">
                {workshop.category}
              </span>
              <StatusBadge status={workshop.status} size="sm" />
            </div>
            <h3 className="font-semibold text-text-primary text-sm sm:text-base line-clamp-1 mb-1.5">
              {workshop.title}
            </h3>
            <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-text-secondary">
              <span className="flex items-center gap-1">
                <Calendar className="w-3.5 h-3.5" />
                {isDraft ? 'Not Scheduled' : workshop.date}
              </span>
              <span className="flex items-center gap-1">
                <Users className="w-3.5 h-3.5" />
                {workshop.registeredCount}/{workshop.capacity} Registered
              </span>
            </div>
          </div>

          {/* Bottom: revenue + actions */}
          <div className="flex items-center justify-between gap-2 pt-2 border-t border-border-light sm:border-t-0 sm:pt-0">
            <div>
              <p className="text-[10px] font-medium text-text-tertiary uppercase tracking-wide">Revenue</p>
              <p className="text-base sm:text-lg font-bold text-text-primary">
                Rp {revenue.toLocaleString('id-ID')}
              </p>
            </div>
            <div className="flex items-center gap-1">
              <Link
                to={`/organizer/workshops/${workshop.uuid}`}
                className="w-8 h-8 rounded-lg flex items-center justify-center text-text-tertiary hover:text-primary-600 hover:bg-primary-50 transition-colors"
                title="View"
              >
                <Eye className="w-4 h-4" />
              </Link>
              <Link
                to={`/organizer/workshops/${workshop.uuid}/edit`}
                className="w-8 h-8 rounded-lg flex items-center justify-center text-text-tertiary hover:text-primary-600 hover:bg-primary-50 transition-colors"
                title="Edit"
              >
                <Pencil className="w-4 h-4" />
              </Link>
              <button
                className="w-8 h-8 rounded-lg flex items-center justify-center text-text-tertiary hover:text-danger-600 hover:bg-danger-50 transition-colors"
                title="Delete"
              >
                <Trash2 className="w-4 h-4" />
              </button>
              {isDraft && (
                <Button
                  size="sm"
                  className="ml-1"
                  disabled={isPublishing}
                  onClick={() => onPublish(workshop.uuid)}
                >
                  <Upload className="w-3.5 h-3.5" />
                  {isPublishing ? 'Publishing...' : 'Publish'}
                </Button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

export default function MyWorkshopsPage() {
  const [activeTab, setActiveTab] = useState<TabFilter>('all')
  const [categoryFilter, setCategoryFilter] = useState('all')
  const [search, setSearch] = useState('')
  const [organizerWorkshops, setOrganizerWorkshops] = useState<Workshop[]>([])
  const [publishingId, setPublishingId] = useState<string | null>(null)
  const [publishError, setPublishError] = useState('')
  const [loading, setLoading] = useState(true)

  function loadWorkshops() {
    setLoading(true)
    eventService.listMyEvents({ page: 1, page_size: 50 }).then(res => {
      setOrganizerWorkshops(res.items.map(eventToWorkshop))
    }).catch(() => {}).finally(() => setLoading(false))
  }

  useEffect(() => {
    loadWorkshops()
  }, [])

  async function handlePublish(uuid: string) {
    setPublishError('')
    setPublishingId(uuid)
    try {
      await eventService.publishEvent(uuid)
      loadWorkshops()
    } catch (err) {
      if (err instanceof ApiError) {
        setPublishError(err.message || 'Failed to publish workshop.')
      } else {
        setPublishError('Failed to publish workshop. Please try again.')
      }
    } finally {
      setPublishingId(null)
    }
  }

  const filtered = useMemo(() => {
    let result = [...organizerWorkshops]

    if (activeTab !== 'all') {
      result = result.filter((w) => w.status === activeTab)
    }

    if (categoryFilter !== 'all') {
      result = result.filter((w) => w.category === categoryFilter)
    }

    if (search) {
      const q = search.toLowerCase()
      result = result.filter(
        (w) =>
          w.title.toLowerCase().includes(q) ||
          w.category.toLowerCase().includes(q)
      )
    }

    return result
  }, [activeTab, categoryFilter, search, organizerWorkshops])

  const totalRevenue = organizerWorkshops.reduce((sum, w) => sum + w.registeredCount * w.price, 0)
  const totalParticipants = organizerWorkshops.reduce((sum, w) => sum + w.registeredCount, 0)

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[50vh]">
        <Loader2 className="w-8 h-8 text-primary-500 animate-spin" />
      </div>
    )
  }

  return (
    <div>
      {/* Page Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-xl sm:text-2xl font-bold text-text-primary">Workshops</h1>
          <p className="text-sm text-text-secondary mt-0.5">
            Manage your workshops and track performance
          </p>
        </div>
        <Link to="/organizer/workshops/create">
          <Button>
            <Plus className="w-4 h-4" />
            Create Workshop
          </Button>
        </Link>
      </div>

      {/* Stats Row */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4 mb-6">
        <div className="bg-white rounded-xl border border-border-light p-3 sm:p-4">
          <div className="flex items-center gap-2 sm:gap-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-primary-50 flex items-center justify-center">
              <Calendar className="w-4 h-4 sm:w-5 sm:h-5 text-primary-500" />
            </div>
            <div className="min-w-0">
              <p className="text-lg sm:text-2xl font-bold text-text-primary">{organizerWorkshops.length}</p>
              <p className="text-[10px] sm:text-xs text-text-secondary">Total Workshops</p>
            </div>
          </div>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-3 sm:p-4">
          <div className="flex items-center gap-2 sm:gap-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-success-50 flex items-center justify-center">
              <DollarSign className="w-4 h-4 sm:w-5 sm:h-5 text-success-500" />
            </div>
            <div className="min-w-0">
              <p className="text-sm sm:text-2xl font-bold text-text-primary truncate">Rp {totalRevenue.toLocaleString('id-ID')}</p>
              <p className="text-[10px] sm:text-xs text-text-secondary">Total Revenue</p>
            </div>
          </div>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-3 sm:p-4">
          <div className="flex items-center gap-2 sm:gap-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-accent-50 flex items-center justify-center">
              <Users className="w-4 h-4 sm:w-5 sm:h-5 text-accent-500" />
            </div>
            <div className="min-w-0">
              <p className="text-lg sm:text-2xl font-bold text-text-primary">{totalParticipants}</p>
              <p className="text-[10px] sm:text-xs text-text-secondary">Participants</p>
            </div>
          </div>
        </div>
        <div className="bg-white rounded-xl border border-border-light p-3 sm:p-4">
          <div className="flex items-center gap-2 sm:gap-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-lg bg-warning-50 flex items-center justify-center">
              <TrendingUp className="w-4 h-4 sm:w-5 sm:h-5 text-warning-500" />
            </div>
            <div className="min-w-0">
              <p className="text-lg sm:text-2xl font-bold text-text-primary">
                {organizerWorkshops.filter((w) => w.status === 'upcoming').length}
              </p>
              <p className="text-[10px] sm:text-xs text-text-secondary">Upcoming</p>
            </div>
          </div>
        </div>
      </div>

      {/* Tabs & Filters */}
      <div className="bg-white rounded-t-xl border border-border-light border-b-0">
        <div className="flex flex-col gap-3 p-3 sm:px-5 sm:py-4">
          {/* Tabs row */}
          <div className="flex items-center gap-1 overflow-x-auto scrollbar-hide">
            {tabs.map((tab) => (
              <button
                key={tab.value}
                onClick={() => setActiveTab(tab.value)}
                className={`shrink-0 px-3 py-2 rounded-lg text-xs sm:text-sm font-medium transition-colors ${
                  activeTab === tab.value
                    ? 'bg-primary-50 text-primary-700'
                    : 'text-text-secondary hover:bg-surface-50'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>

          {/* Filters row */}
          <div className="flex items-center gap-2 overflow-x-auto scrollbar-hide">
            <div className="relative shrink-0">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary" />
              <input
                type="text"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Search..."
                className="pl-9 pr-3 py-2 rounded-lg border border-border-light text-sm bg-surface-50 focus:outline-none focus:border-primary-400 focus:ring-2 focus:ring-primary-100 transition-all w-36 sm:w-48"
              />
            </div>
            <Select
              options={categoryOptions}
              value={categoryFilter}
              onChange={(e) => setCategoryFilter(e.target.value)}
              className="!py-2 !text-xs sm:!text-sm !w-auto min-w-[120px] sm:min-w-[140px]"
            />
          </div>
        </div>
      </div>

      {/* Workshop List */}
      <div className="space-y-3">
        {publishError && (
          <div className="p-3 rounded-lg bg-danger-50 border border-danger-100 text-sm text-danger-600">
            {publishError}
          </div>
        )}
        {filtered.length > 0 ? (
          filtered.map((workshop) => (
            <WorkshopCardRow
              key={workshop.uuid}
              workshop={workshop}
              onPublish={handlePublish}
              publishingId={publishingId}
            />
          ))
        ) : (
          <div className="bg-white rounded-xl border border-border-light p-8 sm:p-12 text-center">
            <Calendar className="w-10 h-10 sm:w-12 sm:h-12 text-text-tertiary mx-auto mb-3" />
            <h3 className="text-base font-semibold text-text-primary mb-1">No workshops found</h3>
            <p className="text-sm text-text-secondary mb-4">
              {organizerWorkshops.length === 0
                ? 'Create your first workshop to get started'
                : 'Try adjusting your filters'}
            </p>
            <Link to="/organizer/workshops/create">
              <Button size="sm">
                <Plus className="w-4 h-4" />
                Create Workshop
              </Button>
            </Link>
          </div>
        )}
      </div>
    </div>
  )
}
