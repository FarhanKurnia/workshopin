import { apiGet, apiGetPaginated, apiPost, apiPut } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { PaginationParams } from '@/types/api'
import type { Participant, RegisterParticipantRequest, CheckinRequest, ParticipantListParams } from '@/types/participant'

export async function registerForEvent(eventUuid: string, data: RegisterParticipantRequest): Promise<Participant> {
  return apiPost<Participant>(API_ROUTES.EVENT_REGISTER(eventUuid), data, true)
}

export async function listEventParticipants(eventUuid: string, params?: ParticipantListParams): Promise<PaginatedResult<Participant>> {
  return apiGetPaginated<Participant>(API_ROUTES.EVENT_PARTICIPANTS(eventUuid), params, true)
}

export async function getParticipant(uuid: string): Promise<Participant> {
  return apiGet<Participant>(API_ROUTES.PARTICIPANT_DETAIL(uuid), undefined, true)
}

export async function cancelRegistration(uuid: string): Promise<Participant> {
  return apiPut<Participant>(API_ROUTES.PARTICIPANT_CANCEL(uuid), undefined, true)
}

export async function checkinParticipant(eventUuid: string, data: CheckinRequest): Promise<Participant> {
  return apiPost<Participant>(API_ROUTES.EVENT_CHECKIN(eventUuid), data, true)
}

export async function listCheckins(eventUuid: string, params?: PaginationParams): Promise<PaginatedResult<Participant>> {
  return apiGetPaginated<Participant>(API_ROUTES.EVENT_CHECKINS(eventUuid), params, true)
}
