import type { PaginationParams } from './api'

export type SettlementStatus = 'pending' | 'processing' | 'completed' | 'held'

export interface Settlement {
  uuid: string
  organizer_uuid?: string
  event_uuid?: string
  amount: number
  status: SettlementStatus
  settlement_status: SettlementStatus
  organizer_name?: string
  requested_at?: string
  settled_at?: string
  created_at: string
  updated_at: string
}

export interface SettlementListParams extends PaginationParams {
  status?: SettlementStatus
  organizer_uuid?: string
}
