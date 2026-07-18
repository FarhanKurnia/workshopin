import { apiGet, apiGetPaginated, apiPost, apiPut } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { SupportTicket, CreateSupportTicketRequest, UpdateSupportTicketRequest, SupportTicketListParams } from '@/types/support-ticket'

export async function listSupportTickets(params?: SupportTicketListParams): Promise<PaginatedResult<SupportTicket>> {
  return apiGetPaginated<SupportTicket>(API_ROUTES.SUPPORT_TICKETS, params, true)
}

export async function createSupportTicket(data: CreateSupportTicketRequest): Promise<SupportTicket> {
  return apiPost<SupportTicket>(API_ROUTES.SUPPORT_TICKETS, data, true)
}

export async function getSupportTicket(uuid: string): Promise<SupportTicket> {
  return apiGet<SupportTicket>(API_ROUTES.SUPPORT_TICKET_DETAIL(uuid), undefined, true)
}

export async function updateSupportTicket(uuid: string, data: UpdateSupportTicketRequest): Promise<SupportTicket> {
  return apiPut<SupportTicket>(API_ROUTES.SUPPORT_TICKET_DETAIL(uuid), data, true)
}
