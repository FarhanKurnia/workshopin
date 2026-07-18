import { apiGetPaginated } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Facility } from '@/types/facility'

export async function listFacilities(): Promise<PaginatedResult<Facility>> {
  return apiGetPaginated<Facility>(API_ROUTES.FACILITIES, { page: 1, page_size: 50 }, false)
}
