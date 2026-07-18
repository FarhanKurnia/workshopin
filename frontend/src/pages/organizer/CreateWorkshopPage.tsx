import { useState, useEffect } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import {
  ChevronRight,
  Clock,
  Upload,
  Minus,
  Plus,
  Bold,
  Italic,
  List,
  Link2,
  CheckCircle2,
  Ticket,
  Sparkles,
  Trash2,
  ImageIcon,
  Users,
} from 'lucide-react'
import { Button, Input, Modal, Select } from '@/components/ui'
import { ApiError } from '@/lib/api'
import * as eventService from '@/services/events'
import * as ticketService from '@/services/tickets'
import * as categoryService from '@/services/categories'
import * as facilityService from '@/services/facilities'
import type { Facility } from '@/types/facility'

type Step = 'basic' | 'logistics' | 'tickets' | 'review'

const steps: { key: Step; label: string }[] = [
  { key: 'basic', label: 'Basic Details' },
  { key: 'logistics', label: 'Logistics' },
  { key: 'tickets', label: 'Tickets & Extras' },
  { key: 'review', label: 'Review & Launch' },
]

const difficultyOptions = [
  { value: 'beginner', label: 'Beginner' },
  { value: 'intermediate', label: 'Intermediate' },
  { value: 'advanced', label: 'Advanced' },
]

interface TicketRow {
  name: string
  description: string
  price: string
  quantity: string
}

const emptyTicket: TicketRow = { name: '', description: '', price: '', quantity: '' }

export default function CreateWorkshopPage() {
  const navigate = useNavigate()
  const [currentStep, setCurrentStep] = useState<Step>('basic')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [showSuccess, setShowSuccess] = useState(false)
  const [successTitle, setSuccessTitle] = useState('')
  const [isDraft, setIsDraft] = useState(false)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})

  // Basic
  const [title, setTitle] = useState('')
  const [categoryOptions, setCategoryOptions] = useState<{ value: string; label: string }[]>([])
  const [categoryUuid, setCategoryUuid] = useState('')
  const [difficulty, setDifficulty] = useState('beginner')
  const [shortDesc, setShortDesc] = useState('')
  const [fullDesc, setFullDesc] = useState('')

  // Logistics
  const [date, setDate] = useState('')
  const [startTime, setStartTime] = useState('')
  const [endTime, setEndTime] = useState('')
  const [eventType, setEventType] = useState<'offline' | 'online'>('offline')
  const [location, setLocation] = useState('')
  const [capacity, setCapacity] = useState(12)

  // Cover Image
  const [bannerFile, setBannerFile] = useState<File | null>(null)
  const [bannerPreview, setBannerPreview] = useState<string | null>(null)

  // Tickets
  const [tickets, setTickets] = useState<TicketRow[]>([{ ...emptyTicket }])

  // Facilities
  const [facilityOptions, setFacilityOptions] = useState<Facility[]>([])
  const [selectedFacilityUuids, setSelectedFacilityUuids] = useState<string[]>([])

  useEffect(() => {
    categoryService.listCategories({ page: 1, page_size: 50 }).then((res) => {
      setCategoryOptions(res.items.map((c) => ({ value: c.uuid, label: c.category_name })))
    }).catch(() => {})
    facilityService.listFacilities().then((res) => {
      setFacilityOptions(res.items)
    }).catch(() => {})
  }, [])

  const stepIndex = steps.findIndex((s) => s.key === currentStep)

  function validateBasic(): boolean {
    const errors: Record<string, string> = {}
    if (!title.trim()) errors['title'] = 'Workshop title is required'
    else if (title.trim().length < 3) errors['title'] = 'Title must be at least 3 characters'
    if (!categoryUuid) errors['category'] = 'Please select a category'
    if (!fullDesc.trim()) errors['fullDesc'] = 'Full description is required'
    else if (fullDesc.trim().length < 10) errors['fullDesc'] = 'Description must be at least 10 characters'
    setFieldErrors(errors)
    return Object.keys(errors).length === 0
  }

  function validateLogistics(): boolean {
    const errors: Record<string, string> = {}
    if (!date) errors['date'] = 'Date is required'
    if (!startTime) errors['startTime'] = 'Start time is required'
    if (!endTime) errors['endTime'] = 'End time is required'
    if (eventType === 'offline' && !location.trim()) errors['location'] = 'Location is required for in-person events'
    setFieldErrors(errors)
    return Object.keys(errors).length === 0
  }

  const MAX_FREE_CAPACITY = 50

  function isFree(price: string): boolean {
    return !price || parseFloat(price) === 0
  }

  function getFreeQtyUsed(excludeIndex?: number): number {
    return tickets.reduce((sum, t, i) => {
      if (i === excludeIndex || !isFree(t.price)) return sum
      return sum + (parseInt(t.quantity) || capacity)
    }, 0)
  }

  function getRemainingCapacity(excludeIndex?: number): number {
    const used = tickets.reduce((sum, t, i) => {
      if (i === excludeIndex) return sum
      return sum + (parseInt(t.quantity) || capacity)
    }, 0)
    return Math.max(0, capacity - used)
  }

  function getMaxQtyForTier(index: number, price: string): number {
    const remaining = getRemainingCapacity(index)
    if (isFree(price)) {
      const freeRemaining = MAX_FREE_CAPACITY - getFreeQtyUsed(index)
      return Math.min(remaining, Math.max(0, freeRemaining))
    }
    return remaining
  }

  function validateTickets(): boolean {
    const errors: Record<string, string> = {}
    let totalQty = 0

    tickets.forEach((t, i) => {
      if (!t.name.trim()) errors[`ticketName${i}`] = `Ticket tier ${i + 1}: name is required`
      if (!t.price && t.price !== '0') errors[`ticketPrice${i}`] = `Ticket tier ${i + 1}: price is required`

      const qtyNum = parseInt(t.quantity) || capacity
      totalQty += qtyNum

      if (isFree(t.price) && qtyNum > MAX_FREE_CAPACITY) {
        errors[`ticketQty${i}`] = `Free tickets are limited to ${MAX_FREE_CAPACITY} max`
      }
      const remaining = getRemainingCapacity(i)
      if (qtyNum > remaining) {
        errors[`ticketQty${i}`] = `Only ${remaining} spots remaining`
      }
    })

    // Check total free allocation
    const totalFree = getFreeQtyUsed()
    if (totalFree > MAX_FREE_CAPACITY) {
      errors['ticketTotal'] = `Total free tickets (${totalFree}) exceed the ${MAX_FREE_CAPACITY} limit`
    }

    if (totalQty > capacity) {
      errors['ticketTotal'] = `Total quantity (${totalQty}) exceeds capacity (${capacity}). Reduce quantities across tiers.`
    }

    setFieldErrors(errors)
    return Object.keys(errors).length === 0
  }

  function goNext(from: Step) {
    setError('')
    let valid = false
    if (from === 'basic') valid = validateBasic()
    else if (from === 'logistics') valid = validateLogistics()
    else if (from === 'tickets') valid = validateTickets()
    if (!valid) return

    setFieldErrors({})
    const idx = steps.findIndex((s) => s.key === from)
    if (idx < steps.length - 1) setCurrentStep(steps[idx + 1].key)
  }

  function clearFieldError(field: string) {
    setFieldErrors((prev) => {
      const next = { ...prev }
      delete next[field]
      return next
    })
  }

  function updateTicket(index: number, field: keyof TicketRow, value: string) {
    setTickets((prev) => {
      const next = prev.map((t, i) => {
        if (i !== index) return t
        const updated = { ...t, [field]: value }
        if (field === 'price') {
          const maxQty = getMaxQtyForTier(index, value)
          const currentQty = parseInt(updated.quantity) || capacity
          if (currentQty > maxQty) {
            updated.quantity = String(maxQty)
          }
        }
        if (field === 'quantity') {
          const num = parseInt(value) || 0
          const maxQty = getMaxQtyForTier(index, updated.price)
          if (num > maxQty) {
            updated.quantity = String(maxQty)
          }
        }
        return updated
      })
      return next
    })
    if (field === 'name') clearFieldError(`ticketName${index}`)
    if (field === 'price') {
      clearFieldError(`ticketPrice${index}`)
      clearFieldError('ticketTotal')
      // Warn if trying to set free but free quota is already used by other tiers
      if (isFree(value) && getFreeQtyUsed(index) >= MAX_FREE_CAPACITY) {
        setFieldErrors((prev) => ({
          ...prev,
          [`ticketPrice${index}`]: `Free ticket quota (${MAX_FREE_CAPACITY}) already used by other tiers`,
        }))
      }
    }
    if (field === 'quantity') {
      clearFieldError(`ticketQty${index}`)
      clearFieldError('ticketTotal')
    }
  }

  function clampTicketQuantities(newCapacity: number) {
    setTickets((prev) => {
      let allocated = 0
      return prev.map((t) => {
        const priceMax = (!t.price || parseFloat(t.price) === 0)
          ? Math.min(newCapacity, MAX_FREE_CAPACITY)
          : newCapacity
        const remaining = Math.max(0, newCapacity - allocated)
        const maxQty = Math.min(priceMax, remaining)
        const currentQty = parseInt(t.quantity) || newCapacity
        const clamped = Math.min(currentQty, maxQty)
        allocated += clamped
        return currentQty !== clamped ? { ...t, quantity: String(clamped) } : t
      })
    })
  }

  function addTicket() {
    const remaining = getRemainingCapacity()
    if (remaining <= 0) return
    setTickets((prev) => [...prev, { ...emptyTicket, quantity: String(remaining) }])
  }

  function removeTicket(index: number) {
    setTickets((prev) => prev.filter((_, i) => i !== index))
  }

  function toggleFacility(uuid: string) {
    setSelectedFacilityUuids((prev) =>
      prev.includes(uuid) ? prev.filter((id) => id !== uuid) : [...prev, uuid],
    )
  }

  const activeFacilities = facilityOptions.filter((f) => selectedFacilityUuids.includes(f.uuid))

  function handleFileSelect(file: File) {
    if (file.size > 2 * 1024 * 1024) {
      setError('Image must be under 2MB')
      return
    }
    if (!['image/png', 'image/jpeg', 'image/gif', 'image/webp'].includes(file.type)) {
      setError('Only PNG, JPG, GIF, and WebP images are allowed')
      return
    }
    setError('')
    setBannerFile(file)
    setBannerPreview(URL.createObjectURL(file))
  }

  function removeBanner() {
    setBannerFile(null)
    if (bannerPreview) URL.revokeObjectURL(bannerPreview)
    setBannerPreview(null)
  }

  async function handleCreate(publish: boolean) {
    setError('')
    setSubmitting(true)

    try {
      const event = await eventService.createEvent({
        title,
        description: fullDesc,
        category_uuid: categoryUuid,
        event_type: eventType,
        location: location || undefined,
        start_date: `${date}T${startTime}:00Z`,
        end_date: `${date}T${endTime}:00Z`,
        quota: capacity,
        facility_uuids: selectedFacilityUuids.length > 0 ? selectedFacilityUuids : undefined,
      }, bannerFile)

      // Create tickets
      for (const t of tickets) {
        if (t.name.trim()) {
          await ticketService.createTicket(event.uuid, {
            name: t.name.trim(),
            description: t.description.trim() || undefined,
            price: parseFloat(t.price) || 0,
            quantity: parseInt(t.quantity) || capacity,
            sales_start: `${date}T${startTime}:00Z`,
            sales_end: `${date}T${endTime}:00Z`,
          })
        }
      }

      if (publish) {
        try {
          await eventService.publishEvent(event.uuid)
        } catch (publishErr) {
          if (publishErr instanceof ApiError) {
            setError(publishErr.message || 'Failed to publish workshop.')
          } else {
            setError('Failed to publish workshop. Please try again.')
          }
          return
        }
      }

      setSuccessTitle(title)
      setIsDraft(!publish)
      setShowSuccess(true)
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message || 'Failed to create workshop. Please try again.')
      } else {
        setError('Failed to create workshop. Please try again.')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="max-w-3xl mx-auto">
      {/* Breadcrumb */}
      <div className="flex items-center gap-1.5 text-sm text-text-tertiary mb-4">
        <Link to="/organizer/workshops" className="hover:text-primary-600 transition-colors">
          Workshops
        </Link>
        <ChevronRight className="w-4 h-4" />
        <span className="text-text-primary">Create New</span>
      </div>

      {/* Page Header */}
      <div className="mb-8">
        <h1 className="text-xl sm:text-2xl font-bold text-text-primary mb-1">
          Host a New Workshop
        </h1>
        <p className="text-sm text-text-secondary">
          Share your expertise and build your community.
        </p>
      </div>

      {/* Step Indicator */}
      <div className="flex items-center gap-2 mb-8">
        {steps.map((step, i) => (
          <div key={step.key} className="flex items-center gap-2 flex-1">
            <button
              onClick={() => {
                if (i < stepIndex) setCurrentStep(step.key)
              }}
              className={`w-8 h-8 rounded-full flex items-center justify-center text-sm font-semibold transition-colors shrink-0 ${
                i <= stepIndex
                  ? 'bg-primary-500 text-white'
                  : 'bg-surface-100 text-text-tertiary'
              }`}
            >
              {i < stepIndex ? '✓' : i + 1}
            </button>
            <span
              className={`text-sm font-medium hidden sm:inline ${
                i <= stepIndex ? 'text-text-primary' : 'text-text-tertiary'
              }`}
            >
              {step.label}
            </span>
            {i < steps.length - 1 && (
              <div
                className={`flex-1 h-0.5 rounded-full ${
                  i < stepIndex ? 'bg-primary-500' : 'bg-surface-100'
                }`}
              />
            )}
          </div>
        ))}
      </div>

      {error && (
        <div className="mb-4 p-3 rounded-lg bg-danger-50 border border-danger-100 text-sm text-danger-600">
          {error}
        </div>
      )}

      {/* ========== Step: Basic Details ========== */}
      {currentStep === 'basic' && (
        <div className="space-y-6">
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <div className="flex items-center gap-2 mb-5">
              <ImageIcon className="w-5 h-5 text-primary-500" />
              <h2 className="text-base font-semibold text-text-primary">Workshop Identity</h2>
            </div>
            <div className="space-y-4">
              <Input
                label="Workshop Title"
                placeholder="e.g., Masterclass in Wheel-Thrown Pottery"
                value={title}
                onChange={(e) => { setTitle(e.target.value); clearFieldError('title') }}
                error={fieldErrors['title']}
              />
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <Select
                  label="Category"
                  options={categoryOptions}
                  value={categoryUuid}
                  onChange={(e) => { setCategoryUuid(e.target.value); clearFieldError('category') }}
                  placeholder="Select category"
                  error={fieldErrors['category']}
                />
                <Select
                  label="Difficulty Level"
                  options={difficultyOptions}
                  value={difficulty}
                  onChange={(e) => setDifficulty(e.target.value)}
                />
              </div>
              <Input
                label="Short Description"
                placeholder="A one-sentence hook for your workshop..."
                value={shortDesc}
                onChange={(e) => setShortDesc(e.target.value)}
              />
              <div>
                <label className="block text-sm font-medium text-text-primary mb-1.5">
                  Full Description
                </label>
                <div className={`border rounded-lg overflow-hidden focus-within:ring-2 focus-within:ring-primary-500/30 focus-within:border-primary-400 ${fieldErrors['fullDesc'] ? 'border-danger-300' : 'border-border-default'}`}>
                  <div className="flex items-center gap-1 px-3 py-2 border-b border-border-light bg-surface-50">
                    <button type="button" className="w-8 h-8 rounded flex items-center justify-center text-text-secondary hover:bg-surface-100">
                      <Bold className="w-4 h-4" />
                    </button>
                    <button type="button" className="w-8 h-8 rounded flex items-center justify-center text-text-secondary hover:bg-surface-100">
                      <Italic className="w-4 h-4" />
                    </button>
                    <button type="button" className="w-8 h-8 rounded flex items-center justify-center text-text-secondary hover:bg-surface-100">
                      <List className="w-4 h-4" />
                    </button>
                    <button type="button" className="w-8 h-8 rounded flex items-center justify-center text-text-secondary hover:bg-surface-100">
                      <Link2 className="w-4 h-4" />
                    </button>
                  </div>
                  <textarea
                    rows={5}
                    placeholder="Tell the full story of what participants will learn and experience..."
                    value={fullDesc}
                    onChange={(e) => { setFullDesc(e.target.value); clearFieldError('fullDesc') }}
                    className="w-full px-3.5 py-2.5 text-sm text-text-primary placeholder:text-text-tertiary resize-none focus:outline-none bg-white"
                  />
                </div>
                {fieldErrors['fullDesc'] && (
                  <p className="mt-1 text-xs text-danger-500">{fieldErrors['fullDesc']}</p>
                )}
              </div>
            </div>
          </div>

          <div className="flex items-center justify-between pt-2">
            <div />
            <Button onClick={() => goNext('basic')}>
              Next: Logistics
              <ChevronRight className="w-4 h-4" />
            </Button>
          </div>
        </div>
      )}

      {/* ========== Step: Logistics ========== */}
      {currentStep === 'logistics' && (
        <div className="space-y-6">
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <div className="flex items-center gap-2 mb-5">
              <Clock className="w-5 h-5 text-primary-500" />
              <h2 className="text-base font-semibold text-text-primary">Timing & Logistics</h2>
            </div>
            <div className="space-y-4">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <Input
                  label="Date"
                  type="date"
                  value={date}
                  onChange={(e) => { setDate(e.target.value); clearFieldError('date') }}
                  error={fieldErrors['date']}
                />
                <div className="grid grid-cols-2 gap-3">
                  <Input
                    label="Start Time"
                    type="time"
                    value={startTime}
                    onChange={(e) => { setStartTime(e.target.value); clearFieldError('startTime') }}
                    error={fieldErrors['startTime']}
                  />
                  <Input
                    label="End Time"
                    type="time"
                    value={endTime}
                    onChange={(e) => { setEndTime(e.target.value); clearFieldError('endTime') }}
                    error={fieldErrors['endTime']}
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-text-primary mb-2">
                  Workshop Type
                </label>
                <div className="flex items-center gap-3">
                  <button
                    type="button"
                    onClick={() => setEventType('offline')}
                    className={`flex-1 py-2.5 px-4 rounded-lg border-2 text-sm font-medium transition-colors ${
                      eventType === 'offline'
                        ? 'border-primary-500 bg-primary-50 text-primary-700'
                        : 'border-border-light text-text-secondary hover:border-primary-200'
                    }`}
                  >
                    In-Person
                  </button>
                  <button
                    type="button"
                    onClick={() => setEventType('online')}
                    className={`flex-1 py-2.5 px-4 rounded-lg border-2 text-sm font-medium transition-colors ${
                      eventType === 'online'
                        ? 'border-primary-500 bg-primary-50 text-primary-700'
                        : 'border-border-light text-text-secondary hover:border-primary-200'
                    }`}
                  >
                    Online
                  </button>
                </div>
              </div>

              <Input
                label="Location Address"
                placeholder="Start typing the venue address..."
                value={location}
                onChange={(e) => { setLocation(e.target.value); clearFieldError('location') }}
                error={fieldErrors['location']}
              />
            </div>
          </div>

          {/* Cover Image */}
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <div className="flex items-center gap-2 mb-5">
              <ImageIcon className="w-5 h-5 text-primary-500" />
              <h2 className="text-base font-semibold text-text-primary">Cover Image</h2>
            </div>
            {bannerPreview ? (
              <div className="relative rounded-xl overflow-hidden border border-border-light">
                <img
                  src={bannerPreview}
                  alt="Cover preview"
                  className="w-full h-56 sm:h-64 object-cover"
                />
                <div className="absolute inset-0 bg-black/40 opacity-0 hover:opacity-100 transition-opacity flex items-center justify-center gap-3">
                  <label className="cursor-pointer px-4 py-2 rounded-lg bg-white text-sm font-medium text-text-primary hover:bg-surface-50 transition-colors">
                    <input
                      type="file"
                      accept="image/png,image/jpeg,image/gif,image/webp"
                      className="hidden"
                      onChange={(e) => {
                        const file = e.target.files?.[0]
                        if (file) handleFileSelect(file)
                      }}
                    />
                    Replace
                  </label>
                  <button
                    type="button"
                    onClick={removeBanner}
                    className="px-4 py-2 rounded-lg bg-danger-500 text-sm font-medium text-white hover:bg-danger-600 transition-colors"
                  >
                    Remove
                  </button>
                </div>
                <button
                  type="button"
                  onClick={removeBanner}
                  className="absolute top-3 right-3 w-8 h-8 rounded-full bg-black/50 text-white flex items-center justify-center hover:bg-black/70 transition-colors"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            ) : (
              <label
                className="block border-2 border-dashed border-border-default rounded-xl p-8 text-center hover:border-primary-300 hover:bg-primary-50/30 transition-colors cursor-pointer"
                onDragOver={(e) => { e.preventDefault(); e.stopPropagation() }}
                onDrop={(e) => {
                  e.preventDefault()
                  e.stopPropagation()
                  const file = e.dataTransfer.files[0]
                  if (file) handleFileSelect(file)
                }}
              >
                <input
                  type="file"
                  accept="image/png,image/jpeg,image/gif,image/webp"
                  className="hidden"
                  onChange={(e) => {
                    const file = e.target.files?.[0]
                    if (file) handleFileSelect(file)
                  }}
                />
                <Upload className="w-8 h-8 text-text-tertiary mx-auto mb-3" />
                <p className="text-sm font-medium text-text-primary mb-1">
                  Click to upload or drag and drop
                </p>
                <p className="text-xs text-text-tertiary">
                  PNG, JPG, GIF, WebP up to 2MB (16:9 recommended)
                </p>
              </label>
            )}
          </div>

          <div className="flex items-center justify-between pt-2">
            <Button variant="ghost" onClick={() => { setFieldErrors({}); setCurrentStep('basic') }}>
              Back
            </Button>
            <Button onClick={() => goNext('logistics')}>
              Next: Tickets & Extras
              <ChevronRight className="w-4 h-4" />
            </Button>
          </div>
        </div>
      )}

      {/* ========== Step: Tickets & Extras ========== */}
      {currentStep === 'tickets' && (
        <div className="space-y-6">
          {/* Capacity */}
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <div className="flex items-center gap-2 mb-5">
              <Users className="w-5 h-5 text-primary-500" />
              <h2 className="text-base font-semibold text-text-primary">Total Capacity</h2>
            </div>
            <div className="flex items-center gap-4">
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => {
                    const next = Math.max(1, capacity - 1)
                    setCapacity(next)
                    clampTicketQuantities(next)
                  }}
                  className="w-10 h-10 rounded-lg border border-border-light flex items-center justify-center text-text-secondary hover:bg-surface-50 transition-colors"
                >
                  <Minus className="w-4 h-4" />
                </button>
                <input
                  type="number"
                  value={capacity}
                  onChange={(e) => {
                    const next = parseInt(e.target.value) || 1
                    setCapacity(next)
                    clampTicketQuantities(next)
                  }}
                  className="w-20 text-center rounded-lg border border-border-default py-2.5 text-sm text-text-primary focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-400"
                />
                <button
                  type="button"
                  onClick={() => setCapacity(capacity + 1)}
                  className="w-10 h-10 rounded-lg border border-border-light flex items-center justify-center text-text-secondary hover:bg-surface-50 transition-colors"
                >
                  <Plus className="w-4 h-4" />
                </button>
              </div>
              <p className="text-sm text-text-secondary">
                Total spots available across all ticket tiers
              </p>
            </div>
          </div>

          {/* Ticket Tiers */}
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <div className="flex items-center justify-between mb-5">
              <div className="flex items-center gap-2">
                <Ticket className="w-5 h-5 text-primary-500" />
                <h2 className="text-base font-semibold text-text-primary">Ticket Tiers</h2>
              </div>
              <Button
                variant="ghost"
                size="sm"
                onClick={addTicket}
                disabled={getRemainingCapacity() <= 0}
              >
                <Plus className="w-4 h-4" />
                Add Tier
              </Button>
            </div>

            <div className="space-y-4">
              {tickets.map((t, i) => (
                <div
                  key={i}
                  className="border border-border-light rounded-xl p-4 space-y-3 relative"
                >
                  {tickets.length > 1 && (
                    <button
                      type="button"
                      onClick={() => removeTicket(i)}
                      className="absolute top-3 right-3 p-1 text-text-tertiary hover:text-danger-500 hover:bg-danger-50 rounded-lg transition-colors"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  )}
                  <div className="flex items-center gap-2 mb-1">
                    <span className="text-xs font-semibold text-primary-600 bg-primary-50 px-2 py-0.5 rounded-full">
                      Tier {i + 1}
                    </span>
                  </div>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                    <Input
                      label="Ticket Name"
                      placeholder="e.g., Standard, Premium, VIP"
                      value={t.name}
                      onChange={(e) => updateTicket(i, 'name', e.target.value)}
                      error={fieldErrors[`ticketName${i}`]}
                    />
                    <div className="grid grid-cols-2 gap-3">
                      <div>
                        <label className="block text-sm font-medium text-text-primary mb-1.5">
                          Price (Rp)
                        </label>
                        <input
                          type="number"
                          min="0"
                          placeholder="0"
                          value={t.price}
                          onChange={(e) => updateTicket(i, 'price', e.target.value)}
                          className={`w-full rounded-lg border bg-white px-3.5 py-2.5 text-sm text-text-primary placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-400 ${fieldErrors[`ticketPrice${i}`] ? 'border-danger-300' : 'border-border-default'}`}
                        />
                        {(isFree(t.price)) && (() => {
                          const freeUsed = getFreeQtyUsed(i)
                          const freeRemaining = MAX_FREE_CAPACITY - freeUsed
                          return (
                            <p className={`mt-1 text-xs ${freeRemaining <= 0 ? 'text-danger-500' : 'text-text-tertiary'}`}>
                              {freeRemaining > 0
                                ? `Free tickets: ${freeRemaining} of ${MAX_FREE_CAPACITY} remaining`
                                : `Free ticket quota (${MAX_FREE_CAPACITY}) used by other tiers`}
                            </p>
                          )
                        })()}
                        {fieldErrors[`ticketPrice${i}`] && (
                          <p className="mt-1 text-xs text-danger-500">{fieldErrors[`ticketPrice${i}`]}</p>
                        )}
                      </div>
                      <div>
                        <label className="block text-sm font-medium text-text-primary mb-1.5">
                          Qty
                        </label>
                        <input
                          type="number"
                          min="1"
                          max={getMaxQtyForTier(i, t.price)}
                          placeholder={String(getMaxQtyForTier(i, t.price))}
                          value={t.quantity}
                          onChange={(e) => updateTicket(i, 'quantity', e.target.value)}
                          className={`w-full rounded-lg border bg-white px-3.5 py-2.5 text-sm text-text-primary placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-400 ${fieldErrors[`ticketQty${i}`] ? 'border-danger-300' : 'border-border-default'}`}
                        />
                        <p className="mt-1 text-xs text-text-tertiary">
                          Max: {getMaxQtyForTier(i, t.price)} ({getRemainingCapacity(i)} remaining)
                        </p>
                        {fieldErrors[`ticketQty${i}`] && (
                          <p className="mt-1 text-xs text-danger-500">{fieldErrors[`ticketQty${i}`]}</p>
                        )}
                      </div>
                    </div>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-text-primary mb-1.5">
                      Description <span className="text-text-tertiary font-normal">(optional)</span>
                    </label>
                    <input
                      placeholder="e.g., Full workshop access with all materials"
                      value={t.description}
                      onChange={(e) => updateTicket(i, 'description', e.target.value)}
                      className="w-full rounded-lg border border-border-default bg-white px-3.5 py-2.5 text-sm text-text-primary placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-400"
                    />
                  </div>
                </div>
              ))}
            </div>

            {/* Total allocation bar */}
            {(() => {
              const totalQty = tickets.reduce((sum, t) => sum + (parseInt(t.quantity) || capacity), 0)
              const pct = Math.min(100, Math.round((totalQty / capacity) * 100))
              const over = totalQty > capacity
              return (
                <div className={`mt-4 p-3 rounded-lg border ${over ? 'bg-danger-50 border-danger-200' : 'bg-surface-50 border-border-light'}`}>
                  <div className="flex items-center justify-between text-sm mb-2">
                    <span className={over ? 'text-danger-600 font-medium' : 'text-text-secondary'}>
                      Ticket allocation
                    </span>
                    <span className={over ? 'text-danger-600 font-semibold' : 'text-text-primary font-medium'}>
                      {totalQty} / {capacity}
                    </span>
                  </div>
                  <div className="w-full h-2 rounded-full bg-surface-200 overflow-hidden">
                    <div
                      className={`h-full rounded-full transition-all ${over ? 'bg-danger-500' : pct >= 90 ? 'bg-warning-500' : 'bg-primary-500'}`}
                      style={{ width: `${Math.min(100, pct)}%` }}
                    />
                  </div>
                  {fieldErrors['ticketTotal'] && (
                    <p className="mt-2 text-xs text-danger-500">{fieldErrors['ticketTotal']}</p>
                  )}
                </div>
              )
            })()}
          </div>

          {/* Facilities */}
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <div className="flex items-center gap-2 mb-5">
              <Sparkles className="w-5 h-5 text-primary-500" />
              <h2 className="text-base font-semibold text-text-primary">Facilities & What's Included</h2>
            </div>

            {facilityOptions.length === 0 ? (
              <p className="text-sm text-text-tertiary text-center py-4">No facilities available</p>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                {facilityOptions.map((f) => {
                  const checked = selectedFacilityUuids.includes(f.uuid)
                  return (
                    <label
                      key={f.uuid}
                      className={`flex items-center gap-3 p-3 rounded-lg border cursor-pointer transition-colors ${
                        checked
                          ? 'border-primary-300 bg-primary-50/50'
                          : 'border-border-light hover:border-primary-200'
                      }`}
                    >
                      <input
                        type="checkbox"
                        checked={checked}
                        onChange={() => toggleFacility(f.uuid)}
                        className="w-4 h-4 rounded border-border-default text-primary-500 focus:ring-primary-500"
                      />
                      <span className={`text-sm ${checked ? 'text-primary-700 font-medium' : 'text-text-secondary'}`}>
                        {f.facility_name}
                      </span>
                    </label>
                  )
                })}
              </div>
            )}
          </div>

          <div className="flex items-center justify-between pt-2">
            <Button variant="ghost" onClick={() => { setFieldErrors({}); setCurrentStep('logistics') }}>
              Back
            </Button>
            <Button onClick={() => goNext('tickets')}>
              Next: Review
              <ChevronRight className="w-4 h-4" />
            </Button>
          </div>
        </div>
      )}

      {/* ========== Step: Review ========== */}
      {currentStep === 'review' && (
        <div className="space-y-6">
          <div className="bg-white rounded-xl border border-border-light p-5 sm:p-6">
            <h2 className="text-base font-semibold text-text-primary mb-5">Review Your Workshop</h2>
            <div className="space-y-4">
              {/* Cover Image Preview */}
              {bannerPreview && (
                <div className="rounded-xl overflow-hidden border border-border-light">
                  <img src={bannerPreview} alt="Cover" className="w-full h-40 object-cover" />
                </div>
              )}
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Title</p>
                  <p className="text-sm font-medium text-text-primary">{title || '—'}</p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Category</p>
                  <p className="text-sm font-medium text-text-primary">
                    {categoryOptions.find((c) => c.value === categoryUuid)?.label || '—'}
                  </p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Difficulty</p>
                  <p className="text-sm font-medium text-text-primary capitalize">{difficulty}</p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Type</p>
                  <p className="text-sm font-medium text-text-primary">
                    {eventType === 'offline' ? 'In-Person' : 'Online'}
                  </p>
                </div>
              </div>
              <div className="border-t border-border-light pt-4 grid grid-cols-2 gap-4">
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Date</p>
                  <p className="text-sm font-medium text-text-primary">{date || '—'}</p>
                </div>
                <div>
                  <p className="text-xs text-text-tertiary mb-1">Time</p>
                  <p className="text-sm font-medium text-text-primary">
                    {startTime && endTime ? `${startTime} – ${endTime}` : '—'}
                  </p>
                </div>
                <div className="col-span-2">
                  <p className="text-xs text-text-tertiary mb-1">Location</p>
                  <p className="text-sm font-medium text-text-primary">{location || '—'}</p>
                </div>
              </div>

              {/* Tickets summary */}
              {tickets.length > 0 && (
                <div className="border-t border-border-light pt-4">
                  <div className="flex items-center justify-between mb-2">
                    <p className="text-xs text-text-tertiary">Tickets</p>
                    <p className="text-xs text-text-tertiary">
                      Capacity: <span className="font-medium text-text-primary">{capacity}</span>
                    </p>
                  </div>
                  <div className="space-y-2">
                    {tickets.map((t, i) => (
                      <div key={i} className="flex items-center justify-between text-sm">
                        <span className="font-medium text-text-primary">{t.name || `Tier ${i + 1}`}</span>
                        <div className="flex items-center gap-3 text-text-secondary">
                          <span>{t.quantity || capacity} qty</span>
                          <span className="font-semibold text-text-primary">
                            {parseInt(t.price) === 0 ? 'Free' : `Rp ${parseInt(t.price || '0').toLocaleString('id-ID')}`}
                          </span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* Facilities summary */}
              {activeFacilities.length > 0 && (
                <div className="border-t border-border-light pt-4">
                  <p className="text-xs text-text-tertiary mb-2">Facilities</p>
                  <div className="flex flex-wrap gap-2">
                    {activeFacilities.map((f) => (
                      <span
                        key={f.uuid}
                        className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium bg-primary-50 text-primary-700"
                      >
                        <Sparkles className="w-3 h-3" />
                        {f.facility_name}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {shortDesc && (
                <div className="border-t border-border-light pt-4">
                  <p className="text-xs text-text-tertiary mb-1">Short Description</p>
                  <p className="text-sm text-text-secondary">{shortDesc}</p>
                </div>
              )}
            </div>
          </div>

          <div className="flex items-center justify-between pt-2">
            <Button
              variant="secondary"
              disabled={submitting}
              onClick={() => handleCreate(false)}
            >
              Save as Draft
            </Button>
            <div className="flex items-center gap-2">
              <Button variant="ghost" onClick={() => { setFieldErrors({}); setCurrentStep('tickets') }}>
                Back
              </Button>
              <Button
                disabled={submitting}
                onClick={() => handleCreate(true)}
              >
                <Upload className="w-4 h-4" />
                {submitting ? 'Creating...' : 'Publish Workshop'}
              </Button>
            </div>
          </div>
        </div>
      )}

      {/* Success Modal */}
      <Modal
        open={showSuccess}
        onClose={() => {
          setShowSuccess(false)
          navigate('/organizer/workshops')
        }}
        footer={
          <>
            <Button
              variant="secondary"
              onClick={() => {
                setShowSuccess(false)
                navigate('/organizer/workshops')
              }}
            >
              Go to My Workshops
            </Button>
            <Button
              onClick={() => {
                setShowSuccess(false)
                navigate('/organizer/workshops')
              }}
            >
              View Workshop
            </Button>
          </>
        }
      >
        <div className="flex flex-col items-center text-center py-4">
          <div className="w-16 h-16 rounded-full bg-success-100 flex items-center justify-center mb-4">
            <CheckCircle2 className="w-8 h-8 text-success-600" />
          </div>
          <h3 className="text-lg font-semibold text-text-primary mb-1">
            {isDraft ? 'Workshop Saved as Draft' : 'Workshop Published!'}
          </h3>
          <p className="text-sm text-text-secondary mb-1">
            "{successTitle}"
          </p>
          <p className="text-sm text-text-tertiary">
            {isDraft
              ? 'Your workshop has been saved. You can publish it later from your dashboard.'
              : 'Your workshop is now live and visible to participants. Start spreading the word!'}
          </p>
        </div>
      </Modal>
    </div>
  )
}
