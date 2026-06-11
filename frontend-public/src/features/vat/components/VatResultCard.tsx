import { AnimatePresence, motion } from 'motion/react'
import { ArrowLeft, Check, ChevronDown, History, MapPin, X } from 'lucide-react'
import type { VatChangeEntry, VatResponse } from '../model/types'
import { formatTimestamp } from '../model/format'
import { popSpring, softSpring, spring } from './animation'

interface VatResultCardProps {
  result: VatResponse
  showHistory: boolean
  sessionHistory: VatResponse[]
  showSessionHistory?: boolean
  requestError: string | null
  onReset: () => void
  onToggleHistory: () => void
}

export function VatResultCard({
  result,
  showHistory,
  showSessionHistory = true,
  requestError,
  onReset,
  onToggleHistory,
}: VatResultCardProps) {
  // sorting in chronological order (from newest to oldest)

  const changeHistory = (result.history ?? []).sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime())

  const getChangeFlags = (item: VatChangeEntry, index: number) => {
    const nextOlder = changeHistory[index + 1]

    return {
      nameChanged: Boolean(nextOlder && item.name !== nextOlder.name),
      addressChanged: Boolean(nextOlder && item.address !== nextOlder.address),
    }
  }

  return (
    <motion.div
      key="result"
      layout
      initial={{ opacity: 0, scale: 0.96, y: 20, filter: 'blur(8px)' }}
      animate={{ opacity: 1, scale: 1, y: 0, filter: 'blur(0px)' }}
      exit={{ opacity: 0, scale: 0.94, y: -12, filter: 'blur(6px)' }}
      transition={softSpring}
    >
      <motion.button
        onClick={onReset}
        initial={{ opacity: 0, x: -16 }}
        animate={{ opacity: 1, x: 0 }}
        transition={{ ...softSpring, delay: 0.1 }}
        whileHover={{ x: -3 }}
        whileTap={{ scale: 0.96 }}
        className="mb-5 flex items-center gap-2 text-sm text-neutral-500 transition-colors hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-neutral-100"
      >
        <ArrowLeft className="h-4 w-4" />
        New check
      </motion.button>

      <div className="rounded-3xl border border-neutral-200/70 bg-white/75 p-8 shadow-[0_8px_40px_-8px_rgba(0,0,0,0.12),0_2px_8px_-2px_rgba(0,0,0,0.06)] backdrop-blur-2xl dark:border-neutral-700/70 dark:bg-neutral-900/75 dark:shadow-[0_8px_40px_-8px_rgba(0,0,0,0.45),0_2px_8px_-2px_rgba(0,0,0,0.35)]">
        <motion.div
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ ...softSpring, delay: 0.08 }}
          className="mb-6 flex items-center justify-between"
        >
          <div className="font-mono text-sm tracking-wide text-neutral-400 dark:text-neutral-500">{result.vatNumber}</div>
          <motion.div
            initial={{ scale: 0.5, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            transition={{ ...popSpring, delay: 0.18 }}
            className={`flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs ${
              result.valid
                ? 'border-emerald-200/80 bg-emerald-50/80 text-emerald-700 shadow-[0_0_0_3px_rgba(16,185,129,0.08)] dark:border-emerald-950/40 dark:bg-emerald-950/40 dark:text-emerald-400 dark:shadow-[0_0_0_3px_rgba(16,185,129,0.08)]'
                : 'border-red-200/80 bg-red-50/80 text-red-700 shadow-[0_0_0_3px_rgba(239,68,68,0.08)] dark:border-red-950/40 dark:bg-red-950/40 dark:text-red-400 dark:shadow-[0_0_0_3px_rgba(239,68,68,0.08)]'
            }`}
          >
            {result.valid ? <Check className="h-3.5 w-3.5" /> : <X className="h-3.5 w-3.5" />}
            {result.valid ? 'Valid' : 'Invalid'}
          </motion.div>
        </motion.div>

        <AnimatePresence mode="wait">
          {result.valid ? (
            <motion.div
              key="valid"
              initial={{ opacity: 0, y: 12, filter: 'blur(4px)' }}
              animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }}
              exit={{ opacity: 0, y: -8, filter: 'blur(4px)' }}
              transition={{ ...softSpring, delay: 0.14 }}
              className="rounded-2xl border border-neutral-200/80 bg-white/60 p-5 shadow-[0_1px_6px_rgba(0,0,0,0.06)] backdrop-blur-sm dark:border-neutral-700/80 dark:bg-neutral-800/70 dark:shadow-[0_1px_6px_rgba(0,0,0,0.35)]"
            >
              <motion.div
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ ...softSpring, delay: 0.22 }}
                className="mb-3 text-2xl tracking-tight text-neutral-900 dark:text-neutral-100"
              >
                {result.name}
              </motion.div>
              <motion.button
                onClick={() =>
                  window.open(
                    `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(result.address)}`,
                    '_blank',
                    'noopener,noreferrer',
                  )
                }
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ ...softSpring, delay: 0.28 }}
                whileHover={{ x: 2 }}
                whileTap={{ scale: 0.98 }}
                className="group flex items-start gap-2 text-left text-sm text-neutral-500 transition-colors hover:text-neutral-800 dark:text-neutral-400 dark:hover:text-neutral-200"
              >
                <MapPin className="mt-0.5 h-4 w-4 shrink-0 text-neutral-400 transition-colors group-hover:text-blue-500 dark:text-neutral-500" />
                <span className="underline-offset-4 group-hover:underline">{result.address}</span>
              </motion.button>
              <div className="mt-4 text-xs text-neutral-400 dark:text-neutral-500">Checked {formatTimestamp(result.requestDate)}</div>
            </motion.div>
          ) : (
            <motion.div
              key="invalid"
              initial={{ opacity: 0, y: 10, filter: 'blur(4px)' }}
              animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }}
              exit={{ opacity: 0 }}
              transition={{ ...softSpring, delay: 0.14 }}
              className="rounded-2xl border border-red-100/80 bg-red-50/40 p-5 text-sm text-neutral-500 dark:border-red-600/40 dark:bg-red-950/30 dark:text-neutral-300"
            >
              This VAT number could not be verified in the EU VIES database.
            </motion.div>
          )}
        </AnimatePresence>

        {requestError && <p className="mt-3 text-xs text-red-600">{requestError}</p>}

        {showSessionHistory && changeHistory.length > 0 && (
          <motion.div
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ ...softSpring, delay: 0.32 }}
            className="mt-5"
          >
            <motion.button
              onClick={onToggleHistory}
              whileHover={{ x: 1 }}
              whileTap={{ scale: 0.98 }}
              transition={popSpring}
              className="flex w-full items-center justify-between py-1 text-sm text-neutral-500 transition-colors hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-neutral-100"
            >
              <span className="flex items-center gap-2">
                <History className="h-4 w-4" />
                History of changes ({changeHistory.length})
              </span>
              <motion.div animate={{ rotate: showHistory ? 180 : 0 }} transition={spring}>
                <ChevronDown className="h-4 w-4" />
              </motion.div>
            </motion.button>
            <AnimatePresence>
              {showHistory && (
                <motion.div
                  initial={{ height: 0, opacity: 0 }}
                  animate={{ height: 'auto', opacity: 1 }}
                  exit={{ height: 0, opacity: 0 }}
                  transition={softSpring}
                  style={{ overflow: 'hidden' }}
                >
                  <div className="mt-3 space-y-2 pb-1">
                    {changeHistory.map((item, index) => {
                      const { nameChanged, addressChanged } = getChangeFlags(item, index)

                      return (
                        <div
                          key={`${item.date}-${item.name}-${item.address}`}
                          className="rounded-xl border border-neutral-200/70 bg-neutral-50/60 p-3.5 text-sm shadow-[0_1px_3px_rgba(0,0,0,0.04)] backdrop-blur-sm dark:border-neutral-700/70 dark:bg-neutral-800/60 dark:shadow-[0_1px_3px_rgba(0,0,0,0.3)]"
                        >
                          <div className="flex items-start justify-between gap-3">
                            <div className="space-y-1">
                              <div className={` ${nameChanged ? 'font-bold text-primary' : 'text-neutral-500'}`}>
                                {item.name}
                                
                              </div>
                              <div className={`text-xs ${addressChanged ? 'font-bold text-primary' : 'text-neutral-500'}`}>
                                {item.address}
                              </div>
                            </div>
                            <div className="shrink-0 text-right text-[11px] text-neutral-400 dark:text-neutral-500">
                              {formatTimestamp(item.date)}
                            </div>
                          </div>
                        </div>
                      )
                    })}
                  </div>
                </motion.div>
              )}
            </AnimatePresence>
          </motion.div>
        )}
      </div>
    </motion.div>
  )
}
