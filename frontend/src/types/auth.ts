export type UserRole = 'organizer' | 'participant' | 'admin'

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  user: AuthUser
}

export interface AuthUser {
  uuid: string
  name: string
  email: string
  role: UserRole
}

export interface RegisterRequest {
  email: string
  name: string
  password: string
  role: 'organizer' | 'participant'
}

export interface RegisterResponse {
  uuid: string
  name: string
  email: string
  role: UserRole
}

export interface RefreshRequest {
  refresh_token: string
}

export interface RefreshResponse {
  access_token: string
  refresh_token: string
}
