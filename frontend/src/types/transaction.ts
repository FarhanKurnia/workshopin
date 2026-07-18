import type { PaginationParams } from './api'

export type PaymentMethod = 'qris' | 'va' | 'ewallet' | 'credit_card'
export type PaymentStatus = 'pending' | 'paid' | 'failed' | 'expired' | 'refunded'

export interface Transaction {
  uuid: string
  participant_uuid: string
  payment_method: PaymentMethod
  payment_status: PaymentStatus
  amount: number
  gateway_reference?: string
  created_at: string
  updated_at: string
}

export interface CreateTransactionRequest {
  participant_uuid: string
  payment_method: PaymentMethod
}

export interface TransactionListParams extends PaginationParams {
  payment_status?: PaymentStatus
  payment_method?: PaymentMethod
  search?: string
}
