import { apiPost, setTokens, clearTokens } from '@/lib/api'
import { API_ROUTES } from '@/constants/api'
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  RegisterResponse,
  RefreshResponse,
} from '@/types/auth'

export async function login(data: LoginRequest): Promise<LoginResponse> {
  const res = await apiPost<LoginResponse>(API_ROUTES.AUTH_LOGIN, data)
  setTokens(res.access_token, res.refresh_token)
  return res
}

export async function register(data: RegisterRequest): Promise<RegisterResponse> {
  return apiPost<RegisterResponse>(API_ROUTES.AUTH_REGISTER, data)
}

export async function refreshToken(refresh_token: string): Promise<RefreshResponse> {
  const res = await apiPost<RefreshResponse>(API_ROUTES.AUTH_REFRESH, { refresh_token })
  setTokens(res.access_token, res.refresh_token)
  return res
}

export function logout(): void {
  clearTokens()
}
