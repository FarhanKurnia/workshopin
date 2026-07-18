import type { PaginationParams } from './api'

export type RegistrationStatus = 'registered' | 'cancelled'
export type AttendanceStatus = 'not_checked_in' | 'checked_in'

export interface Participant {
  uuid: string
  event_uuid: string
  user_uuid: string
  ticket_uuid: string
  participant_name: string
  participant_email: string
  participant_phone: string
  registration_status: RegistrationStatus
  attendance_status: AttendanceStatus
  created_at: string
  updated_at: string
}

export interface RegisterParticipantRequest {
  ticket_uuid: string
  participant_name: string
  participant_email: string
  participant_phone: string
}

export interface CheckinRequest {
  participant_uuid: string
}

export interface ParticipantListParams extends PaginationParams {}
