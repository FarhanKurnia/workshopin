import { apiGet, apiGetPaginated, apiPut, BASE_URL } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Event, CreateEventRequest, UpdateEventRequest, EventFilters } from '@/types/event'

export async function listEvents(filters?: EventFilters): Promise<PaginatedResult<Event>> {
  return apiGetPaginated<Event>(API_ROUTES.EVENTS, filters, false)
}

export async function listMyEvents(filters?: EventFilters): Promise<PaginatedResult<Event>> {
  return apiGetPaginated<Event>(API_ROUTES.EVENTS, filters, true)
}

export async function getEvent(uuid: string): Promise<Event> {
  return apiGet<Event>(API_ROUTES.EVENT_DETAIL(uuid), undefined, false)
}

export async function createEvent(data: CreateEventRequest, bannerFile?: File | null): Promise<Event> {
  const formData = new FormData()
  formData.append('title', data.title)
  formData.append('description', data.description)
  formData.append('category_uuid', data.category_uuid)
  formData.append('event_type', data.event_type)
  formData.append('start_date', data.start_date)
  formData.append('end_date', data.end_date)
  formData.append('quota', String(data.quota))

  if (data.location) formData.append('location', data.location)
  if (data.facility_uuids && data.facility_uuids.length > 0) {
    data.facility_uuids.forEach((uuid) => formData.append('facility_uuids', uuid))
  }
  if (bannerFile) formData.append('banner', bannerFile)

  const headers: Record<string, string> = {}
  const token = localStorage.getItem('workshopin_access_token')
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(`${BASE_URL}${API_ROUTES.EVENTS}`, {
    method: 'POST',
    headers,
    body: formData,
  })

  const json = await res.json()
  if (!res.ok || json.success === false) {
    const err = new Error(json.message || 'Request failed') as Error & { status: number; errors?: Record<string, string> }
    err.status = res.status
    err.errors = json.errors
    throw err
  }

  return json.data as Event
}

export async function uploadBanner(uuid: string, file: File): Promise<Event> {
  const formData = new FormData()
  formData.append('banner', file)

  const headers: Record<string, string> = {}
  const token = localStorage.getItem('workshopin_access_token')
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(`${BASE_URL}${API_ROUTES.EVENT_UPLOAD_BANNER(uuid)}`, {
    method: 'POST',
    headers,
    body: formData,
  })

  const json = await res.json()
  if (!res.ok || json.success === false) {
    const err = new Error(json.message || 'Request failed') as Error & { status: number; errors?: Record<string, string> }
    err.status = res.status
    err.errors = json.errors
    throw err
  }

  return json.data as Event
}

export async function updateEvent(uuid: string, data: UpdateEventRequest): Promise<Event> {
  return apiPut<Event>(API_ROUTES.EVENT_DETAIL(uuid), data, true)
}

export async function publishEvent(uuid: string): Promise<Event> {
  return apiPut<Event>(API_ROUTES.EVENT_PUBLISH(uuid), undefined, true)
}

export async function cancelEvent(uuid: string): Promise<Event> {
  return apiPut<Event>(API_ROUTES.EVENT_CANCEL(uuid), undefined, true)
}

export async function completeEvent(uuid: string): Promise<Event> {
  return apiPut<Event>(API_ROUTES.EVENT_COMPLETE(uuid), undefined, true)
}
