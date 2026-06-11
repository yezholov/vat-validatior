import { useMemo, useState, type ReactNode } from 'react'
import { AuthContext, type AuthContextValue } from './authContextInstance'

const AUTH_EMAIL_KEY = 'admin.auth.email'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [adminEmail, setAdminEmail] = useState<string | null>(() => {
    return window.sessionStorage.getItem(AUTH_EMAIL_KEY)
  })

  const value = useMemo<AuthContextValue>(
    () => ({
      adminEmail,
      setAuthenticated: (email: string) => {
        const normalizedEmail = email.trim().toLowerCase()
        setAdminEmail(normalizedEmail)
        window.sessionStorage.setItem(AUTH_EMAIL_KEY, normalizedEmail)
      },
      clearAuth: () => {
        setAdminEmail(null)
        window.sessionStorage.removeItem(AUTH_EMAIL_KEY)
      },
    }),
    [adminEmail],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

