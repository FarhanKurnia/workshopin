export interface Ticket {
  uuid: string
  event_uuid: string
  name: string
  description?: string
  price: number
  quantity: number
  sales_start: string
  sales_end: string
  created_at: string
  updated_at: string
}

export interface CreateTicketRequest {
  name: string
  description?: string
  price: number
  quantity: number
  sales_start: string
  sales_end: string
}

export interface UpdateTicketRequest {
  name?: string
  description?: string
  price?: number
  quantity?: number
  sales_start?: string
  sales_end?: string
}
