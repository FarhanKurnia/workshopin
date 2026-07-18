export const API_ROUTES = {
  // Auth
  AUTH_LOGIN: '/auth/login',
  AUTH_REGISTER: '/auth/register',
  AUTH_REFRESH: '/auth/refresh',

  // Users
  USERS_ME: '/users/me',
  USERS_ME_EVENTS: '/users/me/events',

  // Organizers
  ORGANIZERS: '/organizers',
  ORGANIZERS_ME: '/organizers/me',
  ORGANIZER_DETAIL: (uuid: string) => `/organizers/${uuid}`,
  ORGANIZER_APPROVE: (uuid: string) => `/organizers/${uuid}/approve`,
  ORGANIZER_REJECT: (uuid: string) => `/organizers/${uuid}/reject`,

  // Events
  EVENTS: '/events',
  EVENT_DETAIL: (uuid: string) => `/events/${uuid}`,
  EVENT_UPLOAD_BANNER: (uuid: string) => `/events/${uuid}/banner`,
  EVENT_PUBLISH: (uuid: string) => `/events/${uuid}/publish`,
  EVENT_CANCEL: (uuid: string) => `/events/${uuid}/cancel`,
  EVENT_COMPLETE: (uuid: string) => `/events/${uuid}/complete`,

  // Categories
  CATEGORIES: '/categories',

  // Tickets
  EVENT_TICKETS: (eventUuid: string) => `/events/${eventUuid}/tickets`,
  TICKET_DETAIL: (uuid: string) => `/tickets/${uuid}`,

  // Participants
  EVENT_PARTICIPANTS: (eventUuid: string) => `/events/${eventUuid}/participants`,
  EVENT_REGISTER: (eventUuid: string) => `/events/${eventUuid}/register`,
  PARTICIPANT_DETAIL: (uuid: string) => `/participants/${uuid}`,
  PARTICIPANT_CANCEL: (uuid: string) => `/participants/${uuid}/cancel`,
  EVENT_CHECKIN: (eventUuid: string) => `/events/${eventUuid}/checkin`,
  EVENT_CHECKINS: (eventUuid: string) => `/events/${eventUuid}/checkins`,

  // Transactions
  PAYMENTS_CREATE: '/payments/create',
  TRANSACTIONS: '/transactions',
  TRANSACTION_DETAIL: (uuid: string) => `/transactions/${uuid}`,

  // Settlements
  SETTLEMENTS: '/settlements',
  SETTLEMENT_DETAIL: (uuid: string) => `/settlements/${uuid}`,
  SETTLEMENT_PROCESS: (uuid: string) => `/settlements/${uuid}/process`,
  SETTLEMENT_COMPLETE: (uuid: string) => `/settlements/${uuid}/complete`,
  SETTLEMENT_HOLD: (uuid: string) => `/settlements/${uuid}/hold`,

  // Refunds
  REFUNDS: '/refunds',
  REFUND_DETAIL: (uuid: string) => `/refunds/${uuid}`,
  REFUND_APPROVE: (uuid: string) => `/refunds/${uuid}/approve`,
  REFUND_REJECT: (uuid: string) => `/refunds/${uuid}/reject`,

  // Support Tickets
  SUPPORT_TICKETS: '/support-tickets',
  SUPPORT_TICKET_DETAIL: (uuid: string) => `/support-tickets/${uuid}`,

  // Banks
  BANKS: '/banks',

  // Facilities
  FACILITIES: '/facilities',

  // Webhooks
  PAYMENTS_WEBHOOK: '/payments/webhook',
} as const

export const EVENT_TYPES = ['online', 'offline', 'hybrid'] as const
export const EVENT_VISIBILITIES = ['draft', 'published', 'cancelled', 'completed'] as const
export const PAYMENT_METHODS = ['qris', 'va', 'ewallet', 'credit_card'] as const
export const PAYMENT_STATUSES = ['pending', 'paid', 'failed', 'expired', 'refunded'] as const
export const SETTLEMENT_STATUSES = ['pending', 'processing', 'completed', 'held'] as const
export const REFUND_STATUSES = ['pending', 'approved', 'rejected', 'processed'] as const
export const SUPPORT_TICKET_CATEGORIES = ['platform_issue', 'payment_issue', 'organizer_issue'] as const
export const SUPPORT_TICKET_STATUSES = ['open', 'in_progress', 'resolved', 'closed'] as const
export const USER_ROLES = ['admin', 'organizer', 'participant'] as const
export const VERIFICATION_STATUSES = ['pending', 'approved', 'rejected'] as const
export const FRAUD_STATUSES = ['safe', 'review', 'blocked'] as const
export const REGISTRATION_STATUSES = ['registered', 'cancelled'] as const
export const ATTENDANCE_STATUSES = ['not_checked_in', 'checked_in'] as const
