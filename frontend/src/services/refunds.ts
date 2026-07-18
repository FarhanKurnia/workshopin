import { apiGet, apiGetPaginated, apiPost, apiPut } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Refund, RefundRequest, RefundListParams } from '@/types/refund'

export async function listRefunds(params?: RefundListParams): Promise<PaginatedResult<Refund>> {
  return apiGetPaginated<Refund>(API_ROUTES.REFUNDS, params, true)
}

export async function createRefund(data: RefundRequest): Promise<Refund> {
  return apiPost<Refund>(API_ROUTES.REFUNDS, data, true)
}

export async function getRefund(uuid: string): Promise<Refund> {
  return apiGet<Refund>(API_ROUTES.REFUND_DETAIL(uuid), undefined, true)
}

export async function approveRefund(uuid: string): Promise<Refund> {
  return apiPut<Refund>(API_ROUTES.REFUND_APPROVE(uuid), undefined, true)
}

export async function rejectRefund(uuid: string): Promise<Refund> {
  return apiPut<Refund>(API_ROUTES.REFUND_REJECT(uuid), undefined, true)
}
