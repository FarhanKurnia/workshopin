import { apiGet } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Bank } from '@/types/bank'

export async function listBanks(): Promise<Bank[]> {
  return apiGet<Bank[]>(API_ROUTES.BANKS, undefined, false)
}
