import { useEffect, useState } from 'react'
import { motion } from 'motion/react'
import { ArrowLeft } from 'lucide-react'
import { useNavigate, useParams } from 'react-router-dom'
import { AdminApiError } from '../../../api/adminApi'
import { getAdminCompany, type AdminCompanyDetailResponse, type VatEntityHistoryItem } from '../../../api/adminData'
import { useAuth } from '../../auth/useAuth'
import { GlassCard } from '../components/GlassCard'

const spring = { type: 'spring' as const, stiffness: 400, damping: 30, mass: 0.8 }

type Field = 'name' | 'address'

function formatDate(iso: string) {
  return new Date(iso).toLocaleString('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function changedFields(curr: VatEntityHistoryItem, prev?: VatEntityHistoryItem): Set<Field> {
  const out = new Set<Field>()
  if (!prev) {
    return out
  }
  if (curr.name !== prev.name) out.add('name')
  if (curr.address !== prev.address) out.add('address')
  return out
}

export function CompanyDetailPage() {
  const navigate = useNavigate()
  const { clearAuth } = useAuth()
  const { vat = '' } = useParams()

  const [detail, setDetail] = useState<AdminCompanyDetailResponse | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      if (!vat.trim()) {
        setIsLoading(false)
        setDetail(null)
        setErrorMessage('Missing VAT in URL.')
        return
      }

      setIsLoading(true)
      setErrorMessage(null)
      try {
        const result = await getAdminCompany(vat)
        if (!cancelled) {
          setDetail(result)
        }
      } catch (error) {
        if (!cancelled) {
          if (error instanceof AdminApiError && error.status === 401) {
            clearAuth()
            navigate('/login', { replace: true })
            return
          }
          setDetail(null)
          if (error instanceof AdminApiError && error.status === 404) {
            setErrorMessage(error.message || 'Not found.')
          } else if (error instanceof AdminApiError && error.status === 400) {
            setErrorMessage(error.message || 'Invalid VAT number format.')
          } else {
            setErrorMessage(error instanceof Error ? error.message : 'Could not load company.')
          }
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
  }, [clearAuth, navigate, vat])

  const handleBack = () => {
    if (window.history.length > 1) {
      navigate(-1)
      return
    }
    navigate('/companies')
  }

  if (isLoading) {
    return (
      <div className="text-[13px] text-zinc-500 dark:text-zinc-400">Loading...</div>
    )
  }

  if (errorMessage || !detail) {
    return (
      <div className="flex flex-col gap-4">
        <button type="button" onClick={handleBack} className="inline-flex items-center gap-1.5 self-start text-[13px] text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100">
          <ArrowLeft className="size-3.5" /> Back
        </button>
        <p className="text-[13px] text-zinc-600 dark:text-zinc-400">{errorMessage ?? 'Company not found.'}</p>
      </div>
    )
  }

  const history = detail.history ?? []
  const sorted = [...history].sort((a, b) => +new Date(b.date) - +new Date(a.date))
  const oldestIndex = sorted.length - 1
  const vatLabel = detail.vatNumber

  return (
    <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={spring} className="flex flex-col gap-6">
      <motion.button
        type="button"
        whileTap={{ scale: 0.97 }}
        whileHover={{ x: -2 }}
        onClick={handleBack}
        transition={spring}
        className="inline-flex self-start items-center gap-1.5 text-[13px] text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100"
      >
        <ArrowLeft className="size-3.5" /> Back
      </motion.button>

      <div className="flex flex-col gap-1.5">
        <div className="font-mono text-[12px] tracking-wider text-zinc-500 dark:text-zinc-400">{vatLabel}</div>
        <h1 className="text-[24px] leading-tight tracking-tight text-zinc-900 dark:text-zinc-100">{detail.name}</h1>
        <div className="text-[13px] text-zinc-500 dark:text-zinc-400">{detail.address}</div>
        <div className="text-[12px] text-zinc-400 dark:text-zinc-500">
          Last confirmed {formatDate(detail.requestDate)}
        </div>
      </div>

      <div>
        <div className="mb-3 flex items-end justify-between">
          <div>
            <div className="text-[14px] tracking-tight text-zinc-900 dark:text-zinc-100">History</div>
            <div className="text-[12px] text-zinc-500 dark:text-zinc-400">Highlighted cells indicate a change from the previous record (older).</div>
          </div>
        </div>

        <GlassCard className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead>
                <tr className="border-b border-black/[0.06] text-left text-[11px] uppercase tracking-wider text-zinc-500 dark:border-white/[0.08] dark:text-zinc-400">
                  <th className="px-5 py-2.5 font-medium">Date</th>
                  <th className="px-3 py-2.5 font-medium">VAT</th>
                  <th className="px-3 py-2.5 font-medium">Name</th>
                  <th className="px-5 py-2.5 font-medium">Address</th>
                </tr>
              </thead>
              <tbody>
                {sorted.length === 0 && (
                  <tr>
                    <td className="px-5 py-8 text-center text-zinc-500 dark:text-zinc-400" colSpan={4}>
                      No timeline rows returned.
                    </td>
                  </tr>
                )}
                {sorted.map((entry, index) => {
                  const older = sorted[index + 1]
                  const isOldest = index === oldestIndex
                  const isLatest = index === 0
                  const changed = isOldest ? new Set<Field>() : changedFields(entry, older)

                  return (
                    <tr key={`${entry.date}-${index}`} className="border-b border-black/[0.04] align-top last:border-0 dark:border-white/[0.06]">
                      <td className="whitespace-nowrap px-5 py-3">
                        <div className="flex items-center gap-2">
                          <span className={`size-1.5 rounded-full ${isLatest ? 'bg-[#459BE6]' : isOldest ? 'bg-zinc-300' : 'bg-zinc-400'}`} />
                          <span className="text-zinc-700 dark:text-zinc-300">{formatDate(entry.date)}</span>
                          {isLatest && <span className="ml-1 text-[10px] uppercase tracking-wider text-[#1f6cb0]">Current</span>}
                          {isOldest && !isLatest && <span className="ml-1 text-[10px] uppercase tracking-wider text-zinc-400">Initial</span>}
                        </div>
                      </td>
                      <Cell value={vatLabel} mono changed={false} />
                      <Cell value={entry.name} changed={changed.has('name')} />
                      <Cell value={entry.address} changed={changed.has('address')} last />
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </GlassCard>
      </div>
    </motion.div>
  )
}

function Cell({ value, changed, mono, last }: { value: string; changed: boolean; mono?: boolean; last?: boolean }) {
  return (
    <td className={`${last ? 'px-5' : 'px-3'} py-3`}>
      <span className={`${mono ? 'font-mono tracking-wider' : ''} ${changed ? 'text-zinc-900 dark:text-zinc-100' : 'text-zinc-400'}`}>
        {value}
        {changed && <span className="ml-2 inline-block size-1 rounded-full bg-[#459BE6] align-middle" />}
      </span>
    </td>
  )
}
