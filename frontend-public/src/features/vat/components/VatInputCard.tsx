import { AnimatePresence, motion } from 'motion/react'
import { Loader, Search, X } from 'lucide-react'
import { popSpring, softSpring, spring } from './animation'

interface VatInputCardProps {
  vatNumber: string
  validationError: string | null
  requestError: string | null
  isChecking: boolean
  showUnavailable: boolean
  onVatChange: (value: string) => void
  onSubmit: () => void
}

export function VatInputCard({
  vatNumber,
  validationError,
  requestError,
  isChecking,
  showUnavailable,
  onVatChange,
  onSubmit,
}: VatInputCardProps) {
  return (
    <motion.div
      key="input"
      layout
      initial={{ opacity: 0, scale: 0.96, y: 16, filter: 'blur(8px)' }}
      animate={{ opacity: 1, scale: 1, y: 0, filter: 'blur(0px)' }}
      exit={{ opacity: 0, scale: 0.94, y: -12, filter: 'blur(6px)' }}
      transition={softSpring}
    >
      <div
        className={`rounded-3xl border border-neutral-200/70 bg-white/75 p-8 shadow-[0_8px_40px_-8px_rgba(0,0,0,0.12),0_2px_8px_-2px_rgba(0,0,0,0.06)] backdrop-blur-2xl transition-all duration-300 dark:border-neutral-700/70 dark:bg-neutral-900/75 dark:shadow-[0_8px_40px_-8px_rgba(0,0,0,0.45),0_2px_8px_-2px_rgba(0,0,0,0.35)] ${
          showUnavailable ? 'pointer-events-none scale-[0.98] blur-md' : ''
        }`}
      >
        <div className="space-y-5">
          <motion.div
            whileHover={{ scale: 1.08, rotate: -6 }}
            whileTap={{ scale: 0.93 }}
            transition={popSpring}
            className="inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-[var(--primary-color)] shadow-[0_2px_12px_rgba(69,155,230,0.3)]"
          >
            <Search className="h-5 w-5 text-white" />
          </motion.div>

          <div>
            <h1 className="mb-1 text-xl font-bold tracking-tight text-neutral-900 dark:text-neutral-100">EU VAT Checker</h1>
            <p className="text-sm text-neutral-500 dark:text-neutral-400">Verify European VAT numbers instantly via VIES.</p>
          </div>

          <div>
            <motion.input
              type="text"
              value={vatNumber}
              onChange={(event) => onVatChange(event.target.value.toUpperCase())}
              onKeyDown={(event) => {
                if (event.key === 'Enter' && vatNumber.trim()) {
                  onSubmit()
                }
              }}
              placeholder="BE0123456789"
              whileFocus={{ scale: 1.01 }}
              transition={spring}
              className={`w-full rounded-xl border bg-white/90 px-4 py-3 font-mono text-sm text-neutral-900 shadow-[0_1px_4px_rgba(0,0,0,0.06)] placeholder:text-neutral-300 transition-all focus:outline-none focus:ring-4 dark:bg-neutral-950/80 dark:text-neutral-100 dark:placeholder:text-neutral-500 dark:shadow-[0_1px_4px_rgba(0,0,0,0.3)] ${
                validationError
                  ? 'border-red-300 focus:border-red-400 focus:ring-red-900/10 dark:border-red-500/60 dark:focus:border-red-400 dark:focus:ring-red-500/20'
                  : 'border-neutral-200 focus:border-neutral-400 focus:ring-neutral-900/6 dark:border-neutral-700 dark:focus:border-neutral-500 dark:focus:ring-neutral-200/10'
              }`}
            />
            <AnimatePresence>
              {validationError && (
                <motion.div
                  initial={{ opacity: 0, height: 0, y: -8 }}
                  animate={{ opacity: 1, height: 'auto', y: 0 }}
                  exit={{ opacity: 0, height: 0, y: -8 }}
                  transition={{ duration: 0.2 }}
                  className="mt-2 flex items-start gap-1.5 text-xs text-red-600"
                >
                  <X className="mt-0.5 h-3 w-3 shrink-0" />
                  <span>{validationError}</span>
                </motion.div>
              )}
            </AnimatePresence>
            <AnimatePresence>
              {requestError && (
                <motion.div
                  initial={{ opacity: 0, height: 0, y: -8 }}
                  animate={{ opacity: 1, height: 'auto', y: 0 }}
                  exit={{ opacity: 0, height: 0, y: -8 }}
                  transition={{ duration: 0.2 }}
                  className="mt-2 flex items-start gap-1.5 text-xs text-red-600"
                >
                  <X className="mt-0.5 h-3 w-3 shrink-0" />
                  <span>{requestError}</span>
                </motion.div>
              )}
            </AnimatePresence>
          </div>

          <motion.button
            onClick={onSubmit}
            disabled={!vatNumber.trim() || isChecking}
            whileHover={vatNumber.trim() && !isChecking ? { scale: 1.015, y: -1 } : {}}
            whileTap={vatNumber.trim() && !isChecking ? { scale: 0.97 } : {}}
            transition={popSpring}
            className="relative w-full overflow-hidden rounded-xl bg-neutral-900 py-3 text-sm text-white shadow-[0_2px_12px_rgba(0,0,0,0.18),0_1px_3px_rgba(0,0,0,0.12)] transition-colors hover:cursor-pointer hover:bg-neutral-800 disabled:cursor-not-allowed disabled:opacity-40 dark:bg-neutral-100 dark:text-neutral-900 dark:hover:bg-neutral-200"
          >
            <AnimatePresence mode="wait">
              {isChecking ? (
                <motion.span
                  key="loading"
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -8 }}
                  transition={{ duration: 0.15 }}
                  className="flex items-center justify-center gap-2"
                >
                  <motion.div
                    animate={{ rotate: 360 }}
                    transition={{ duration: 0.8, repeat: Number.POSITIVE_INFINITY, ease: 'linear' }}
                  >
                    <Loader className="h-4 w-4" />
                  </motion.div>
                  Verifying...
                </motion.span>
              ) : (
                <motion.span
                  key="idle"
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -8 }}
                  transition={{ duration: 0.15 }}
                >
                  Verify
                </motion.span>
              )}
            </AnimatePresence>
          </motion.button>

        </div>
      </div>
    </motion.div>
  )
}
