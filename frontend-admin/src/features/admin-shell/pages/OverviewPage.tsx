import { useEffect, useId, useState } from 'react'
import { motion } from 'motion/react'
import { useNavigate } from 'react-router-dom'
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { AdminApiError } from '../../../api/adminApi'
import { getAdminStats, type AdminStatsRange, type AdminStatsResponse } from '../../../api/adminStats'
import { useAuth } from '../../auth/useAuth'
import { GlassCard } from '../components/GlassCard'

const RANGES: { label: string; value: AdminStatsRange }[] = [
  { label: '24h', value: '24h' },
  { label: '7d', value: '7d' },
  { label: '14d', value: '14d' },
  { label: '30d', value: '30d' },
]

const spring = { type: 'spring' as const, stiffness: 400, damping: 30, mass: 0.8 }

function Stat({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return (
    <GlassCard className="p-5">
      <div className="text-[12px] text-zinc-500 dark:text-zinc-400">{label}</div>
      <div className="mt-2 font-mono text-[28px] leading-none tracking-tight text-zinc-900 dark:text-zinc-100">{value}</div>
      {hint && <div className="mt-2 text-[12px] text-zinc-400 dark:text-zinc-500">{hint}</div>}
    </GlassCard>
  )
}

function formatAxisTick(iso: string, range: AdminStatsRange): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) {
    return ''
  }
  if (range === '24h') {
    return d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
  }
  return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}

function chartRowsFromStats(result: AdminStatsResponse) {
  return result.chart.map((point) => ({
    timestamp: point.timestamp,
    requests: Number(point.requests),
    success: Number(point.success),
    cached: Number(point.cached),
  }))
}

export function OverviewPage() {
  const navigate = useNavigate()
  const { clearAuth } = useAuth()
  const gradientId = useId().replace(/:/g, '')
  const [range, setRange] = useState<AdminStatsRange>('24h')
  const [data, setData] = useState<AdminStatsResponse | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    const run = async () => {
      setIsLoading(true)
      setErrorMessage(null)
      try {
        const result = await getAdminStats(range)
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
          setErrorMessage(error instanceof Error ? error.message : 'Could not load admin stats.')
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
  }, [clearAuth, navigate, range])

  const chartData = data ? chartRowsFromStats(data) : []
  const totals = data?.totals

  const successPct =
    totals && totals.requests > 0 ? Math.round((totals.success / totals.requests) * 100) : 0
  const cachePct = totals && totals.requests > 0 ? Math.round((totals.cached / totals.requests) * 100) : 0

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-[22px] tracking-tight text-zinc-900 dark:text-zinc-100">Overview</h1>
          <p className="mt-1 text-[13px] text-zinc-500 dark:text-zinc-400">Activity and performance over the selected window.</p>
        </div>

        <div className="flex rounded-lg border border-black/[0.06] bg-white/70 p-0.5 backdrop-blur-md dark:border-white/[0.08] dark:bg-zinc-900/70">
          {RANGES.map((item) => {
            const active = item.value === range
            return (
              <motion.button
                key={item.value}
                type="button"
                onClick={() => setRange(item.value)}
                disabled={isLoading}
                whileTap={{ scale: 0.97 }}
                transition={spring}
                className={`relative rounded-md px-3.5 py-1 text-[12px] ${
                  active ? 'text-zinc-900 dark:text-zinc-100' : 'text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-zinc-100'
                } ${isLoading ? 'opacity-60' : ''}`}
              >
                {active && (
                  <motion.span
                    layoutId="range-pill"
                    className="absolute inset-0 rounded-md border border-black/[0.06] bg-white shadow-[0_1px_2px_rgba(0,0,0,0.04)] dark:border-white/[0.08] dark:bg-zinc-800"
                    transition={spring}
                  />
                )}
                <span className="relative">{item.label}</span>
              </motion.button>
            )
          })}
        </div>
      </div>

      {errorMessage && (
        <div className="rounded-lg border border-red-300/60 bg-red-50/90 px-4 py-2 text-[13px] text-red-700 dark:border-red-500/40 dark:bg-red-950/40 dark:text-red-300">{errorMessage}</div>
      )}

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
        <Stat label="Requests" value={totals !== undefined ? totals.requests.toLocaleString() : '-'} />
        <Stat label="Sessions" value={totals !== undefined ? totals.unique_sessions.toLocaleString() : '-'} />
        <Stat
          label="Successful"
          value={totals !== undefined ? totals.success.toLocaleString() : '-'}
          hint={totals !== undefined && totals.requests > 0 ? `${successPct}% of total` : undefined}
        />
        <Stat
          label="Cached"
          value={totals !== undefined ? totals.cached.toLocaleString() : '-'}
          hint={totals !== undefined && totals.requests > 0 ? `${cachePct}% hit rate` : undefined}
        />
        <Stat label="Avg response" value={totals !== undefined ? `${totals.avg_duration_ms} ms` : '-'} />
      </div>

      <GlassCard className="p-6">
        <div className="mb-4 flex flex-wrap items-center justify-between gap-4">
          <div>
            <div className="text-[14px] tracking-tight text-zinc-900 dark:text-zinc-100">Traffic</div>
            <div className="text-[12px] text-zinc-500 dark:text-zinc-400">
              Requests, successes and cache hits
              {data?.bucket_size && (
                <span className="text-zinc-400 dark:text-zinc-500"> · Bucket: {data.bucket_size}</span>
              )}
            </div>
          </div>
          <div className="flex items-center gap-4 text-[11px] text-zinc-500 dark:text-zinc-400">
            <Legend color="#459BE6" label="Requests" />
            <Legend color="#18181b" label="Successful" />
            <Legend color="#a1a1aa" label="Cached" />
          </div>
        </div>
        <div className="-mx-2 min-h-[320px]">
          {isLoading && (
            <div className="flex h-[320px] items-center justify-center text-[13px] text-zinc-500 dark:text-zinc-400">Loading stats...</div>
          )}
          {!isLoading && chartData.length === 0 && !errorMessage && (
            <div className="flex h-[320px] items-center justify-center text-[13px] text-zinc-500 dark:text-zinc-400">No buckets returned for this range.</div>
          )}
          {!isLoading && chartData.length > 0 && (
            <ResponsiveContainer width="100%" height={320}>
              <AreaChart data={chartData} margin={{ top: 10, right: 8, left: 0, bottom: 0 }}>
                <defs>
                  <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="#459BE6" stopOpacity={0.25} />
                    <stop offset="100%" stopColor="#459BE6" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="rgba(0,0,0,0.05)" vertical={false} />
                <XAxis
                  dataKey="timestamp"
                  stroke="#a1a1aa"
                  tickLine={false}
                  axisLine={false}
                  fontSize={11}
                  tickMargin={8}
                  tickFormatter={(value) => (typeof value === 'string' ? formatAxisTick(value, range) : '')}
                  interval="preserveStartEnd"
                />
                <YAxis stroke="#a1a1aa" tickLine={false} axisLine={false} fontSize={11} width={32} />
                <Tooltip
                  labelFormatter={(value) =>
                    typeof value === 'string' ? new Date(value).toLocaleString('en-GB') : ''
                  }
                  cursor={{ stroke: 'rgba(0,0,0,0.1)', strokeDasharray: '3 3' }}
                  contentStyle={{
                    background: 'rgba(255,255,255,0.92)',
                    backdropFilter: 'blur(12px)',
                    border: '1px solid rgba(0,0,0,0.06)',
                    borderRadius: 10,
                    boxShadow: '0 4px 16px rgba(0,0,0,0.06)',
                    fontSize: 12,
                  }}
                />
                <Area type="monotone" dataKey="requests" stroke="#459BE6" strokeWidth={1.75} fill={`url(#${gradientId})`} />
                <Area type="monotone" dataKey="success" stroke="#18181b" strokeWidth={1.5} fill="transparent" />
                <Area type="monotone" dataKey="cached" stroke="#a1a1aa" strokeDasharray="4 3" strokeWidth={1.25} fill="transparent" />
              </AreaChart>
            </ResponsiveContainer>
          )}
        </div>
      </GlassCard>
    </div>
  )
}

function Legend({ color, label }: { color: string; label: string }) {
  return (
    <span className="inline-flex items-center gap-1.5">
      <span className="inline-block h-[2px] w-3" style={{ backgroundColor: color }} />
      {label}
    </span>
  )
}
