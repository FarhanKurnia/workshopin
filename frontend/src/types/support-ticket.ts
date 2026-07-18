import type { PaginationParams } from './api'

export type SupportTicketCategory = 'platform_issue' | 'payment_issue' | 'organizer_issue'
export type SupportTicketStatus = 'open' | 'in_progress' | 'resolved' | 'closed'

export interface SupportTicket {
  uuid: string
  user_uuid: string
  category: SupportTicketCategory
  subject: string
  message: string
  status: SupportTicketStatus
  created_at: string
  updated_at: string
}

export interface CreateSupportTicketRequest {
  category: SupportTicketCategory
  subject: string
  message: string
}

export interface UpdateSupportTicketRequest {
  status: SupportTicketStatus
}

export interface SupportTicketListParams extends PaginationParams {
  category?: SupportTicketCategory
  status?: SupportTicketStatus
}
