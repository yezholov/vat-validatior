import { useEffect, useState } from 'react'
import { motion } from 'motion/react'
import { Check, Copy } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { AdminApiError } from '../../../api/adminApi'
import { clampAdminLimit, getAdminRequests, type AdminRequestsPage } from '../../../api/adminData'
import { useAuth } from '../../auth/useAuth'
import { GlassCard, StatusDot } from '../components/GlassCard'

const spring = { type: 'spring' as const, stiffness: 400, damping: 30, mass: 0.8 }

const LIMIT_PRESETS = [25, 50, 100, 200]

function formatDateTime(iso: string) {
  return new Date(iso).toLocaleString('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function CopyableId({ id }: { id: string }) {
  const [copied, setCopied] = useState(false)
  const short = id.slice(0, 8)

  return (
    <motion.button
      type="button"
      whileTap={{ scale: 0.95 }}
      onClick={(event) => {
        event.stopPropagation()
        void navigator.clipboard?.writeText(id)
        setCopied(true)
        window.setTimeout(() => setCopied(false), 1200)
      }}
      title={id}
      className="group inline-flex items-center gap-1.5 rounded-md px-1.5 py-0.5 font-mono text-[12px] text-zinc-600 transition-colors hover:bg-black/[0.05] dark:text-zinc-300 dark:hover:bg-white/[0.06]"
    >
      <span>{short}</span>
      {copied ? <Check className="size-3 text-emerald-600" /> : <Copy className="size-3 text-zinc-400 group-hover:text-zinc-700 dark:group-hover:text-zinc-100" />}
    </motion.button>
  )
}

export function RequestsPage() {
  const navigate = useNavigate()
  const { clearAuth } = useAuth()
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(50)
  const [data, setData] = useState<AdminRequestsPage | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const effectiveLimit = clampAdminLimit(limit)

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      setIsLoading(true)
      setErrorMessage(null)
      try {
        const result = await getAdminRequests({ page, limit: effectiveLimit })
        if (!cancelled) {
          setData(result)
        }
      } catch (error) {
        if (!cancelled) {
          if (error instanceof AdminApiError && error.status === 401) {
            clearAuth()
            navigate('/login', { replace: true })
            return
          }
          setData(null)
          setErrorMessage(error instanceof Error ? error.message : 'Could not load requests.')
        }
      } finally {
        if (!cancelled) {
          setIsLoading(false)
        }
      }
    }

    const timeoutId = window.setTimeout(() => {
      void run()
    }, 0)

    return () => {
      cancelled = true
      window.clearTimeout(timeoutId)
    }
  }, [clearAuth, navigate, page, effectiveLimit])

  const total = data?.total ?? 0
  const items = data?.items ?? []
  const totalPages = total > 0 ? Math.max(1, Math.ceil(total / (data?.limit ?? effectiveLimit))) : 1
  const resolvedLimit = data?.limit ?? effectiveLimit

  const offsetStart = total === 0 ? 0 : (page - 1) * resolvedLimit + 1
  const offsetEnd = total === 0 ? 0 : Math.min(page * resolvedLimit, total)

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-[22px] tracking-tight text-zinc-900 dark:text-zinc-100">Requests</h1>
          <p className="mt-1 text-[13px] text-zinc-500 dark:text-zinc-400">Audit log rows from the database.</p>
        </div>
        <div className="flex flex-wrap items-center gap-3 text-[13px] text-zinc-600 dark:text-zinc-300">
          <label className="flex items-center gap-2">
            <span className="text-zinc-500 dark:text-zinc-400">Per page</span>
            <select
              value={effectiveLimit}
              disabled={isLoading}
              onChange={(event) => {
                const next = clampAdminLimit(Number(event.target.value))
                setLimit(next)
                setPage(1)
              }}
              className="rounded-lg border border-black/[0.08] bg-white/70 px-2 py-1.5 dark:border-white/[0.10] dark:bg-zinc-900/70"
            >
              {LIMIT_PRESETS.map((preset) => (
                <option key={preset} value={preset}>{preset}</option>
              ))}
            </select>
          </label>
        </div>
      </div>

      {errorMessage && (
        <div className="rounded-lg border border-red-300/60 bg-red-50/90 px-4 py-2 text-[13px] text-red-700 dark:border-red-500/40 dark:bg-red-950/40 dark:text-red-300">{errorMessage}</div>
      )}

      <GlassCard className="overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-[13px]">
            <thead>
              <tr className="border-b border-black/[0.06] text-left text-[11px] uppercase tracking-wider text-zinc-500 dark:border-white/[0.08] dark:text-zinc-400">
                <th className="w-12 px-5 py-2.5 font-medium"></th>
                <th className="px-3 py-2.5 font-medium">ID</th>
                <th className="px-3 py-2.5 font-medium">VAT</th>
                <th className="px-3 py-2.5 font-medium">Company</th>
                <th className="px-3 py-2.5 font-medium">Address</th>
                <th className="px-5 py-2.5 text-right font-medium">Confirmed</th>
              </tr>
            </thead>
            <tbody>
              {isLoading && (
                <tr>
                  <td className="px-5 py-8 text-center text-zinc-500 dark:text-zinc-400" colSpan={6}>
                    Loading...
                  </td>
                </tr>
              )}
              {!isLoading && items.map((item) => {
                const clickable = item.valid
                return (
                  <motion.tr
                    key={item.id}
                    whileHover={clickable ? { backgroundColor: 'rgba(0,0,0,0.025)' } : undefined}
                    transition={spring}
                    onClick={() => clickable && navigate(`/companies/${encodeURIComponent(item.vatNumber)}`)}
                    className={`border-b border-black/[0.04] last:border-0 dark:border-white/[0.06] ${clickable ? 'cursor-pointer' : 'cursor-default'}`}
                  >
                    <td className="px-5 py-3">
                      <StatusDot valid={item.valid} />
                    </td>
                    <td className="px-3 py-3">
                      <CopyableId id={item.id} />
                    </td>
                    <td className="px-3 py-3 font-mono tracking-wider text-zinc-900 dark:text-zinc-100">{item.vatNumber}</td>
                    <td className="px-3 py-3 text-zinc-800 dark:text-zinc-200">{item.name}</td>
                    <td className="px-3 py-3 text-zinc-500 dark:text-zinc-400">{item.address}</td>
                    <td className="whitespace-nowrap px-5 py-3 text-right text-zinc-500 dark:text-zinc-400">{formatDateTime(item.requestDate)}</td>
                  </motion.tr>
                )
              })}
              {!isLoading && items.length === 0 && (
                <tr>
                  <td className="px-5 py-8 text-center text-[13px] text-zinc-500 dark:text-zinc-400" colSpan={6}>
                    No rows on this page.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </GlassCard>

      {!isLoading && total > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-3 text-[13px] text-zinc-600 dark:text-zinc-400">
          <span>
            {offsetStart}–{offsetEnd} of {total.toLocaleString()}
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              className="rounded-lg border border-black/[0.08] px-3 py-1.5 hover:bg-black/[0.04] disabled:cursor-not-allowed disabled:opacity-50 dark:border-white/[0.10] dark:hover:bg-white/[0.06]"
            >
              Previous
            </button>
            <span className="text-zinc-700 dark:text-zinc-300">
              Page {page} of {totalPages}
            </span>
            <button
              type="button"
              disabled={page >= totalPages}
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              className="rounded-lg border border-black/[0.08] px-3 py-1.5 hover:bg-black/[0.04] disabled:cursor-not-allowed disabled:opacity-50 dark:border-white/[0.10] dark:hover:bg-white/[0.06]"
            >
              Next
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
