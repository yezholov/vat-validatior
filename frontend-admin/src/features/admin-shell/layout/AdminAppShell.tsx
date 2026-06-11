import { useEffect, useMemo, useState } from 'react'
import { AnimatePresence, motion } from 'motion/react'
import { useLocation, useNavigate, useOutlet } from 'react-router-dom'
import { AdminApiError, getViesOffline, logoutAdmin, setViesOffline } from '../../../api/adminApi'
import { useAuth } from '../../auth/useAuth'
import { Background } from '../components/Background'
import { AdminSidebar } from './AdminSidebar'
import { OfflineBanner } from './OfflineBanner'

export function AdminAppShell() {
  const navigate = useNavigate()
  const location = useLocation()
  const outlet = useOutlet()
  const { adminEmail, clearAuth } = useAuth()
  const [online, setOnline] = useState(true)
  const [isUpdatingOnline, setIsUpdatingOnline] = useState(false)
  const [statusMessage, setStatusMessage] = useState<string | null>(null)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      setErrorMessage(null)
      try {
        const response = await getViesOffline()
        if (!cancelled) {
          setOnline(!response.forcedOffline)
        }
      } catch (error) {
        if (cancelled) {
          return
        }
        setErrorMessage(error instanceof Error ? error.message : 'Could not read VIES mode.')
      }
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [])

  const handleToggleOnline = async () => {
    if (isUpdatingOnline) {
      return
    }
    setIsUpdatingOnline(true)
    setStatusMessage(null)
    setErrorMessage(null)
    try {
      const response = await setViesOffline(online ? true : false)
      const isOnline = !response.forcedOffline
      setOnline(isOnline)
    } catch (error) {
      if (error instanceof AdminApiError && error.status === 401) {
        clearAuth()
        navigate('/login', { replace: true })
        return
      }
      setErrorMessage(error instanceof Error ? error.message : 'Could not update VIES mode.')
    } finally {
      setIsUpdatingOnline(false)
    }
  }

  const handleQuit = async () => {
    // TODO: await logoutAdmin() once backend endpoint is implemented.
    await logoutAdmin()
    clearAuth()
    navigate('/login', { replace: true })
  }

  const resolvedEmail = useMemo(() => adminEmail ?? 'unknown admin', [adminEmail])

  return (
    <div className="relative size-full min-h-screen overflow-hidden bg-[#f6f6f8] dark:bg-zinc-950">
      <Background />
      <div className="relative z-10 flex h-screen">
        <AdminSidebar
          online={online}
          isUpdatingOnline={isUpdatingOnline}
          onToggleOnline={() => void handleToggleOnline()}
          email={resolvedEmail}
          onQuit={() => void handleQuit()}
        />
        <main className="flex-1 overflow-y-auto">
          <OfflineBanner visible={!online} />
          <div className="mx-auto flex w-full max-w-[1400px] flex-col gap-4 px-8 py-8">
            {statusMessage && (
              <div className="rounded-lg border border-emerald-300/60 bg-emerald-50/90 px-4 py-2 text-[13px] text-emerald-800">
                {statusMessage}
              </div>
            )}
            {errorMessage && (
              <div className="rounded-lg border border-red-300/60 bg-red-50/90 px-4 py-2 text-[13px] text-red-700">{errorMessage}</div>
            )}
            <AnimatePresence mode="popLayout">
              <motion.div
                key={location.pathname}
                initial={{ opacity: 0, y: 8 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -4 }}
                transition={{ type: 'spring', stiffness: 400, damping: 30, mass: 0.8 }}
              >
                {outlet}
              </motion.div>
            </AnimatePresence>
          </div>
        </main>
      </div>
    </div>
  )
}
