import type { PaginationParams } from './api'

export type RefundStatus = 'pending' | 'approved' | 'rejected' | 'processed'

export interface Refund {
  uuid: string
  transaction_uuid: string
  refund_reason: string
  refund_status: RefundStatus
  created_at: string
  updated_at: string
}

export interface RefundRequest {
  transaction_uuid: string
  refund_reason: string
}

export interface RefundListParams extends PaginationParams {
  refund_status?: RefundStatus
  transaction_uuid?: string
}
