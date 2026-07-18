import type { PaginationParams } from './api'

export type VerificationStatus = 'pending' | 'approved' | 'rejected'
export type FraudStatus = 'safe' | 'review' | 'blocked'

export interface OrganizerBankAccount {
  uuid: string
  bank_name: string
  bank_account_name: string
  bank_account_number: string
}

export interface Organizer {
  uuid: string
  user_uuid?: string
  organization_name: string
  description: string
  website_url?: string
  instagram_url?: string
  verification_status: VerificationStatus
  fraud_status: FraudStatus
  bank_accounts?: OrganizerBankAccount[]
  created_at: string
  updated_at: string
}

export interface OrganizerOnboardingRequest {
  organization_name: string
  description: string
  website_url?: string
  instagram_url?: string
  bank_uuid: string
  bank_account_number: string
  bank_account_name: string
}

export interface OrganizerUpdateRequest {
  organization_name?: string
  description?: string
  website_url?: string
  instagram_url?: string
}

export interface OrganizerListFilters extends PaginationParams {
  verification_status?: VerificationStatus
  fraud_status?: FraudStatus
  search?: string
}
