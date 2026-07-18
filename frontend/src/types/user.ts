import type { UserRole } from './auth'

export interface User {
  uuid: string
  name: string
  email: string
  role: UserRole
  phone?: string
  avatar?: string
  created_at: string
  updated_at: string
}

export interface UserUpdateRequest {
  name?: string
}
