import type { PaginationParams } from './api'

export type EventType = 'online' | 'offline' | 'hybrid'
export type EventVisibility = 'draft' | 'published' | 'cancelled' | 'completed'

export interface Event {
  uuid: string
  organizer_uuid?: string
  category_uuid?: string
  title: string
  slug?: string
  description: string
  event_type: EventType
  location?: string
  start_date: string
  end_date: string
  quota: number
  banner_url?: string
  visibility: EventVisibility
  category_name?: string
  organizer_name?: string
  facilities: string[]
  created_at: string
  updated_at?: string
}

export interface CreateEventRequest {
  title: string
  description: string
  category_uuid: string
  event_type: EventType
  location?: string
  start_date: string
  end_date: string
  quota: number
  banner_url?: string
  facility_uuids?: string[]
}

export interface UpdateEventRequest {
  title?: string
  description?: string
  category_uuid?: string
  event_type?: EventType
  location?: string
  start_date?: string
  end_date?: string
  quota?: number
  banner_url?: string
  visibility?: EventVisibility
  facility_uuids?: string[]
}

export interface EventFilters extends PaginationParams {
  category_uuid?: string
  event_type?: EventType
  visibility?: EventVisibility
  search?: string
}
