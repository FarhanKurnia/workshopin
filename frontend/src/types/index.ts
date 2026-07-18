// ==========================================
// UI-facing types (used by pages/components)
// These use "Workshop" terminology for the UI
// ==========================================

export interface User {
  id: string
  name: string
  email: string
  phone: string
  avatar: string
  role: 'participant' | 'organizer' | 'admin'
  createdAt: string
}

export interface BankAccount {
  id: string
  bankName: string
  accountNumber: string
  accountHolder: string
  isDefault: boolean
}

export interface OrganizerProfile extends User {
  bio: string
  specialties: string[]
  totalWorkshops: number
  totalParticipants: number
  totalRevenue: number
  bankAccounts: BankAccount[]
  role: 'organizer'
}

export type WorkshopStatus = 'upcoming' | 'ongoing' | 'completed' | 'cancelled' | 'draft' | 'confirmed'
export type WorkshopType = 'in-person' | 'online'
export type DifficultyLevel = 'beginner' | 'intermediate' | 'advanced'

export interface Workshop {
  id: string
  uuid?: string
  title: string
  shortDescription: string
  fullDescription: string
  category: string
  difficultyLevel: DifficultyLevel
  date: string
  startTime: string
  endTime: string
  location: string
  workshopType: WorkshopType
  capacity: number
  registeredCount: number
  price: number
  images: string[]
  organizerId: string
  organizerName: string
  organizerAvatar: string
  status: WorkshopStatus
  tags: string[]
  rating: number
  reviewCount: number
  // UI convenience fields
  image?: string
  time?: string
  featured?: boolean
  organizerTitle?: string
  nextStep?: { title: string; description: string; link: string }
}

export interface Category {
  id: string
  name: string
  slug: string
  icon: string
  workshopCount: number
}

export type PaymentMethod = 'qris' | 'bank_transfer' | 'credit_card'
export type TransactionStatus = 'pending' | 'completed' | 'failed' | 'refunded'

export interface Transaction {
  id: string
  userId: string
  workshopId: string
  workshopTitle: string
  amount: number
  serviceFee: number
  totalAmount: number
  paymentMethod: PaymentMethod
  status: TransactionStatus
  createdAt: string
}

export interface Certificate {
  id: string
  userId: string
  workshopId: string
  workshopTitle: string
  completedAt: string
  issuer: string
  certificateUrl: string
}

export type SettlementStatus = 'pending' | 'processing' | 'completed' | 'failed'

export interface Settlement {
  id: string
  organizerId: string
  workshopId: string
  workshopTitle: string
  grossRevenue: number
  platformFee: number
  netPayout: number
  status: SettlementStatus
  requestedAt: string
  completedAt: string | null
}

export type TicketType = 'early_bird' | 'standard' | 'premium'
export type PaymentStatus = 'received' | 'pending'

export interface Participant {
  id: string
  name: string
  email: string
  ticketType: TicketType
  paymentStatus: PaymentStatus
  attended: boolean
}

export interface WorkshopFilters {
  category?: string
  status?: WorkshopStatus
  search?: string
  dateRange?: string
  difficulty?: DifficultyLevel
}

// ==========================================
// API-facing types (backend contract)
// ==========================================

export type {
  ApiResponse,
  ApiErrorResponse,
  PaginatedData,
  PaginationParams,
  PaginationMeta,
} from './api'

export type {
  UserRole,
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  RegisterResponse,
  RefreshRequest,
  RefreshResponse,
  AuthUser,
} from './auth'

export type {
  User as ApiUser,
  UserUpdateRequest,
} from './user'

export type {
  VerificationStatus,
  FraudStatus,
  Organizer,
  OrganizerOnboardingRequest,
  OrganizerUpdateRequest,
  OrganizerListFilters,
} from './organizer'

export type {
  EventType,
  EventVisibility,
  Event,
  CreateEventRequest,
  UpdateEventRequest,
  EventFilters,
} from './event'

export type {
  Category as ApiCategory,
  CreateCategoryRequest,
  CategoryListParams,
} from './category'

export type {
  Ticket,
  CreateTicketRequest,
  UpdateTicketRequest,
} from './ticket'

export type {
  RegistrationStatus,
  AttendanceStatus,
  Participant as ApiParticipant,
  RegisterParticipantRequest,
  CheckinRequest,
  ParticipantListParams,
} from './participant'

export type {
  PaymentMethod as ApiPaymentMethod,
  PaymentStatus as ApiPaymentStatus,
  Transaction as ApiTransaction,
  CreateTransactionRequest,
  TransactionListParams,
} from './transaction'

export type {
  SettlementStatus as ApiSettlementStatus,
  Settlement as ApiSettlement,
  SettlementListParams,
} from './settlement'

export type {
  RefundStatus,
  Refund,
  RefundRequest,
  RefundListParams,
} from './refund'

export type {
  SupportTicketCategory,
  SupportTicketStatus,
  SupportTicket,
  CreateSupportTicketRequest,
  UpdateSupportTicketRequest,
  SupportTicketListParams,
} from './support-ticket'

export type { Bank } from './bank'

export type { Facility } from './facility'

// ==========================================
// Event <-> Workshop mapper
// ==========================================

import type { Event as ApiEvent, EventVisibility } from './event'
import { resolveStorageUrl } from '@/lib/api'

const visibilityToStatusMap: Record<EventVisibility, WorkshopStatus> = {
  draft: 'draft',
  published: 'upcoming',
  cancelled: 'cancelled',
  completed: 'completed',
}

export function eventToWorkshop(event: ApiEvent): Workshop {
  const image = resolveStorageUrl(event.banner_url)
  return {
    uuid: event.uuid,
    title: event.title,
    shortDescription: event.description.slice(0, 120),
    fullDescription: event.description,
    category: event.category_name || '',
    difficultyLevel: 'beginner',
    date: event.start_date,
    startTime: event.start_date,
    endTime: event.end_date,
    location: event.location || '',
    workshopType: event.event_type === 'online' ? 'online' : 'in-person',
    capacity: event.quota,
    registeredCount: 0,
    price: 0,
    images: image ? [image] : [],
    organizerId: event.organizer_uuid || '',
    organizerName: event.organizer_name || '',
    organizerAvatar: '',
    status: visibilityToStatusMap[event.visibility],
    tags: event.facilities || [],
    rating: 0,
    reviewCount: 0,
    image,
    time: event.start_date,
    organizerTitle: event.organizer_name || '',
  }
}
