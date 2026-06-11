import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { AdminApiError, requestAdminAuth, verifyAdminAuth, getAdminMe } from '../../api/adminApi'
import { Background } from '../admin-shell/components/Background'
import { GlassCard } from '../admin-shell/components/GlassCard'
import { useAuth } from './useAuth'

const NEUTRAL_AUTH_MESSAGE =
  'If such email is registered in system, you will get email with authentication link on your mail.'

function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)
}

export function AdminLoginPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const { setAuthenticated, clearAuth } = useAuth()
  const [email, setEmail] = useState('')
  const [requestMessage, setRequestMessage] = useState<string | null>(null)
  const [requestError, setRequestError] = useState<string | null>(null)
  const [isRequesting, setIsRequesting] = useState(false)
  const [isVerifying, setIsVerifying] = useState(false)
  const [isCheckingSession, setIsCheckingSession] = useState(false)

  const magicEmail = useMemo(() => searchParams.get('email') ?? '', [searchParams])
  const magicPass = useMemo(() => searchParams.get('pass') ?? '', [searchParams])
  const hasMagicParams = Boolean(magicEmail && magicPass)

  useEffect(() => {
    if (hasMagicParams) {
      return
    }

    let cancelled = false
    const run = async () => {
      setIsCheckingSession(true)
      try {
        const me = await getAdminMe()
        if (cancelled) {
          return
        }
        setAuthenticated(me.email)
        navigate('/', { replace: true })
      } catch (error) {
        if (cancelled) {
          return
        }
        if (error instanceof AdminApiError && error.status === 401) {
          clearAuth()
        }
      } finally {
        if (!cancelled) {
          setIsCheckingSession(false)
        }
      }
    }

    void run()

    return () => {
      cancelled = true
    }
  }, [clearAuth, hasMagicParams, navigate, setAuthenticated])

  useEffect(() => {
    if (!hasMagicParams) {
      return
    }

    let cancelled = false
    const run = async () => {
      setIsVerifying(true)
      setRequestError(null)
      setRequestMessage(null)

      try {
        await verifyAdminAuth(magicEmail, magicPass)
        const me = await getAdminMe()

        if (cancelled) {
          return
        }

        setAuthenticated(me.email)
        navigate('/', { replace: true })
      } catch (error) {
        if (cancelled) {
          return
        }

        clearAuth()
        if (error instanceof AdminApiError && error.status === 401) {
          setRequestError('Authentication link is invalid or expired. Please request a new link.')
        } else {
          setRequestError(error instanceof Error ? error.message : 'Could not verify magic link.')
        }
        setSearchParams({})
      } finally {
        if (!cancelled) {
          setIsVerifying(false)
        }
      }
    }

    void run()

    return () => {
      cancelled = true
    }
  }, [clearAuth, hasMagicParams, magicEmail, magicPass, navigate, setAuthenticated, setSearchParams])

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const normalizedEmail = email.trim().toLowerCase()

    if (!isValidEmail(normalizedEmail)) {
      setRequestError('Please enter a valid email address.')
      setRequestMessage(null)
      return
    }

    setIsRequesting(true)
    setRequestError(null)

    try {
      await requestAdminAuth(normalizedEmail)
      setRequestMessage(NEUTRAL_AUTH_MESSAGE)
      setEmail('')
    } catch (error) {
      if (error instanceof AdminApiError && error.status === 500) {
        clearAuth()
        setRequestError('Server error. Please try again later.')
      } else {
        setRequestError(error instanceof Error ? error.message : 'Could not process request.')
      }
      setRequestMessage(null)
    } finally {
      setIsRequesting(false)
    }
  }

  if (isVerifying || isCheckingSession) {
    return (
      <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#f6f6f8] p-6 dark:bg-zinc-950">
        <Background />
        <GlassCard className="relative z-10 w-full max-w-[560px] p-8">
          <h1 className="text-[28px] tracking-tight text-zinc-900 dark:text-zinc-100">Admin Login</h1>
          <p className="mt-2 text-[14px] text-zinc-600 dark:text-zinc-300">
            {isVerifying ? 'Verifying authentication link...' : 'Checking existing session...'}
          </p>
        </GlassCard>
      </div>
    )
  }

  return (
    <div className="relative flex min-h-screen items-center justify-center overflow-hidden p-6">
      <Background />
      <GlassCard className="relative z-10 w-full max-w-[560px] p-8">
        <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
          <div>
            <h1 className="mb-1 text-xl font-bold tracking-tight text-neutral-900 dark:text-neutral-100">Admin Login</h1>
            <p className="text-sm text-neutral-500 dark:text-neutral-400">Enter your admin email to receive a magic-link.</p>
          </div>

          <input
            id="admin-email"
            type="email"
            className="w-full rounded-xl border bg-white/90 px-4 py-3 text-sm text-neutral-900 shadow-[0_1px_4px_rgba(0,0,0,0.06)] placeholder:text-neutral-300 transition-all focus:outline-none focus:ring-4 dark:bg-neutral-950/80 dark:text-neutral-100 dark:placeholder:text-neutral-500 dark:shadow-[0_1px_4px_rgba(0,0,0,0.3)] border-neutral-200 focus:border-neutral-400 focus:ring-neutral-900/6 dark:border-neutral-700 dark:focus:border-neutral-500 dark:focus:ring-neutral-200/10"
            placeholder="admin@example.com"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            autoComplete="email"
            required
          />

          <button
            type="submit"
            className="relative w-full overflow-hidden rounded-xl bg-neutral-900 py-3 text-sm text-white shadow-[0_2px_12px_rgba(0,0,0,0.18),0_1px_3px_rgba(0,0,0,0.12)] transition-colors hover:cursor-pointer hover:bg-neutral-800 disabled:cursor-not-allowed disabled:opacity-40 dark:bg-neutral-100 dark:text-neutral-900 dark:hover:bg-neutral-200"
            disabled={isRequesting || !isValidEmail(email)}
          >
            {isRequesting ? 'Sending...' : 'Send magic link'}
          </button>

          {requestMessage && <p className="text-[13px] text-emerald-700 dark:text-emerald-400">{requestMessage}</p>}
          {requestError && <p className="text-[13px] text-red-700 dark:text-red-400">{requestError}</p>}
        </form>
      </GlassCard>
    </div>
  )
}
