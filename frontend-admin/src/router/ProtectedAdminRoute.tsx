import { useEffect, useState, type ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { AdminApiError, getAdminMe } from '../api/adminApi'
import { useAuth } from '../features/auth/useAuth'

export function ProtectedAdminRoute({ children }: { children: ReactNode }) {
  const { setAuthenticated, clearAuth } = useAuth()
  const [status, setStatus] = useState<'checking' | 'authorized' | 'unauthorized' | 'error'>('checking')
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const [retrySeed, setRetrySeed] = useState(0)

  useEffect(() => {
    let cancelled = false

    const run = async () => {
      setStatus('checking')
      setErrorMessage(null)

      try {
        const me = await getAdminMe()
        if (cancelled) {
          return
        }
        setAuthenticated(me.email)
        setStatus('authorized')
      } catch (error) {
        if (cancelled) {
          return
        }

        if (error instanceof AdminApiError && error.status === 401) {
          clearAuth()
          setStatus('unauthorized')
          return
        }

        setStatus('error')
        setErrorMessage(error instanceof Error ? error.message : 'Unexpected error')
      }
    }

    void run()

    return () => {
      cancelled = true
    }
  }, [clearAuth, retrySeed, setAuthenticated])

  if (status === 'checking') {
    return (
      <div className="relative flex min-h-screen items-center justify-center bg-[#f6f6f8] p-6 dark:bg-zinc-950">
        <div className="w-full max-w-[560px] rounded-2xl border border-black/10 bg-white/70 p-8 text-[14px] text-zinc-700 backdrop-blur-2xl dark:border-white/10 dark:bg-zinc-900/70 dark:text-zinc-200">
          Checking admin session...
        </div>
      </div>
    )
  }

  if (status === 'unauthorized') {
    return <Navigate to="/login" replace />
  }

  if (status === 'error') {
    return (
      <div className="relative flex min-h-screen items-center justify-center bg-[#f6f6f8] p-6 dark:bg-zinc-950">
        <div className="w-full max-w-[560px] rounded-2xl border border-black/10 bg-white/70 p-8 backdrop-blur-2xl dark:border-white/10 dark:bg-zinc-900/70">
          <p className="text-[13px] text-red-700 dark:text-red-400">{errorMessage ?? 'Could not validate admin session.'}</p>
          <button
            type="button"
            className="mt-4 rounded-xl bg-zinc-900 px-4 py-2 text-[14px] text-white dark:bg-zinc-100 dark:text-zinc-900"
            onClick={() => setRetrySeed((prev) => prev + 1)}
          >
            Retry
          </button>
        </div>
      </div>
    )
  }

  return <>{children}</>
}
