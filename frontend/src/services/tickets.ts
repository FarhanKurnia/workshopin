import { apiGet, apiGetPaginated, apiPost, apiPut } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { PaginationParams } from '@/types/api'
import type { Ticket, CreateTicketRequest, UpdateTicketRequest } from '@/types/ticket'

export async function listEventTickets(eventUuid: string, params?: PaginationParams): Promise<PaginatedResult<Ticket>> {
  return apiGetPaginated<Ticket>(API_ROUTES.EVENT_TICKETS(eventUuid), params, false)
}

export async function createTicket(eventUuid: string, data: CreateTicketRequest): Promise<Ticket> {
  return apiPost<Ticket>(API_ROUTES.EVENT_TICKETS(eventUuid), data, true)
}

export async function getTicket(uuid: string): Promise<Ticket> {
  return apiGet<Ticket>(API_ROUTES.TICKET_DETAIL(uuid), undefined, false)
}

export async function updateTicket(uuid: string, data: UpdateTicketRequest): Promise<Ticket> {
  return apiPut<Ticket>(API_ROUTES.TICKET_DETAIL(uuid), data, true)
}
