import { apiGet, apiGetPaginated, apiPut } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { User, UserUpdateRequest } from '@/types/user'
import type { Event } from '@/types/event'

export async function getMe(): Promise<User> {
  return apiGet<User>(API_ROUTES.USERS_ME, undefined, true)
}

export async function updateMe(data: UserUpdateRequest): Promise<User> {
  return apiPut<User>(API_ROUTES.USERS_ME, data, true)
}

export async function getMyEvents(params?: Record<string, string | number | boolean | undefined>): Promise<PaginatedResult<Event>> {
  return apiGetPaginated<Event>(API_ROUTES.USERS_ME_EVENTS, params, true)
}
