import { createContext } from 'react'

export interface AuthContextValue {
  adminEmail: string | null
  setAuthenticated: (email: string) => void
  clearAuth: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)
