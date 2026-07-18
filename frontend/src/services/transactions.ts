import { apiGet, apiGetPaginated, apiPost } from '@/lib/api'
import type { PaginatedResult } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type { Transaction, CreateTransactionRequest, TransactionListParams } from '@/types/transaction'

export async function createPayment(data: CreateTransactionRequest): Promise<Transaction> {
  return apiPost<Transaction>(API_ROUTES.PAYMENTS_CREATE, data, true)
}

export async function listTransactions(params?: TransactionListParams): Promise<PaginatedResult<Transaction>> {
  return apiGetPaginated<Transaction>(API_ROUTES.TRANSACTIONS, params, true)
}

export async function getTransaction(uuid: string): Promise<Transaction> {
  return apiGet<Transaction>(API_ROUTES.TRANSACTION_DETAIL(uuid), undefined, true)
}
