import { apiGet, apiGetPaginated, apiPost, apiPut } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Organizer, OrganizerOnboardingRequest, OrganizerUpdateRequest, OrganizerListFilters } from '@/types/organizer'

export async function getOrganizerMe(): Promise<Organizer> {
  return apiGet<Organizer>(API_ROUTES.ORGANIZERS_ME, undefined, true)
}

export async function listOrganizers(filters?: OrganizerListFilters): Promise<PaginatedResult<Organizer>> {
  return apiGetPaginated<Organizer>(API_ROUTES.ORGANIZERS, filters, true)
}

export async function getOrganizer(uuid: string): Promise<Organizer> {
  return apiGet<Organizer>(API_ROUTES.ORGANIZER_DETAIL(uuid), undefined, true)
}

export async function onboardOrganizer(data: OrganizerOnboardingRequest): Promise<Organizer> {
  return apiPost<Organizer>(API_ROUTES.ORGANIZERS, data, true)
}

export async function updateOrganizer(uuid: string, data: OrganizerUpdateRequest): Promise<Organizer> {
  return apiPut<Organizer>(API_ROUTES.ORGANIZER_DETAIL(uuid), data, true)
}

export async function approveOrganizer(uuid: string): Promise<Organizer> {
  return apiPut<Organizer>(API_ROUTES.ORGANIZER_APPROVE(uuid), undefined, true)
}

export async function rejectOrganizer(uuid: string): Promise<Organizer> {
  return apiPut<Organizer>(API_ROUTES.ORGANIZER_REJECT(uuid), undefined, true)
}
