import { createContext, useContext, useState, useCallback, useEffect, type ReactNode } from 'react'
import * as authService from '@/services/auth'
import * as userService from '@/services/users'
import { getAccessToken, clearTokens, ApiError } from '@/lib/api'

export interface AuthUser {
  id: string
  name: string
  email: string
  avatar: string
  role: 'participant' | 'organizer' | 'admin'
}

interface AuthContextType {
  isAuthenticated: boolean
  isLoading: boolean
  user: AuthUser | null
  login: (credentials: { email: string; password: string }) => Promise<AuthUser>
  logout: (redirect: (path: string) => void) => void
}

const AuthContext = createContext<AuthContextType | null>(null)

export function AuthProvider({ children }: { readonly children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const token = getAccessToken()
    if (!token) {
      setIsLoading(false)
      return
    }

    userService
      .getMe()
      .then((apiUser) => {
        setUser({
          id: apiUser.uuid,
          name: apiUser.name,
          email: apiUser.email,
          avatar: apiUser.avatar || '',
          role: apiUser.role,
        })
      })
      .catch((err) => {
        if (err instanceof ApiError && err.status === 401) {
          clearTokens()
        }
      })
      .finally(() => {
        setIsLoading(false)
      })
  }, [])

  const login = useCallback(async (credentials: { email: string; password: string }): Promise<AuthUser> => {
    const res = await authService.login({
      email: credentials.email,
      password: credentials.password,
    })

    const authUser: AuthUser = {
      id: res.user.uuid,
      name: res.user.name,
      email: res.user.email,
      avatar: '',
      role: res.user.role,
    }

    setUser(authUser)
    return authUser
  }, [])

  const logout = useCallback((redirect: (path: string) => void) => {
    authService.logout()
    setUser(null)
    redirect('/login')
  }, [])

  return (
    <AuthContext.Provider
      value={{
        isAuthenticated: !!user,
        isLoading,
        user,
        login,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
