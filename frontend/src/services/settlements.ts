import { apiGet, apiGetPaginated, apiPost } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Settlement, SettlementListParams } from '@/types/settlement'

export async function listSettlements(params?: SettlementListParams): Promise<PaginatedResult<Settlement>> {
  return apiGetPaginated<Settlement>(API_ROUTES.SETTLEMENTS, params, true)
}

export async function getSettlement(uuid: string): Promise<Settlement> {
  return apiGet<Settlement>(API_ROUTES.SETTLEMENT_DETAIL(uuid), undefined, true)
}

export async function processSettlement(uuid: string): Promise<Settlement> {
  return apiPost<Settlement>(API_ROUTES.SETTLEMENT_PROCESS(uuid), undefined, true)
}

export async function completeSettlement(uuid: string): Promise<Settlement> {
  return apiPost<Settlement>(API_ROUTES.SETTLEMENT_COMPLETE(uuid), undefined, true)
}

export async function holdSettlement(uuid: string): Promise<Settlement> {
  return apiPost<Settlement>(API_ROUTES.SETTLEMENT_HOLD(uuid), undefined, true)
}
