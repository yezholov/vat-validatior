import { AnimatePresence, motion } from 'motion/react'
import { Check } from 'lucide-react'
import { popSpring, softSpring, spring } from './animation'

interface ServiceStatusModalProps {
  show: boolean
  title: string
  description: string
  email: string
  notifySent: boolean
  queueError: string | null
  isSubmitting: boolean
  onEmailChange: (email: string) => void
  onClose: () => void
  onSubmit: () => void
}

export function ServiceStatusModal({
  show,
  title,
  description,
  email,
  notifySent,
  queueError,
  isSubmitting,
  onEmailChange,
  onClose,
  onSubmit,
}: ServiceStatusModalProps) {
  return (
    <AnimatePresence>
      {show && (
        <>
          <motion.div
            key="backdrop"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.25 }}
            onClick={onClose}
            className="absolute inset-0 z-20 bg-neutral-900/8 backdrop-blur-[2px] dark:bg-black/30"
          />

          <motion.div
            key="modal"
            initial={{ opacity: 0, scale: 0.9, y: 20, filter: 'blur(8px)' }}
            animate={{ opacity: 1, scale: 1, y: 0, filter: 'blur(0px)' }}
            exit={{ opacity: 0, scale: 0.92, y: 16, filter: 'blur(6px)' }}
            transition={softSpring}
            className="pointer-events-none absolute inset-0 z-30 flex items-center justify-center p-6"
          >
            <div className="pointer-events-auto w-full max-w-md rounded-3xl border border-neutral-200/70 bg-white/92 p-8 shadow-[0_24px_64px_-12px_rgba(0,0,0,0.16),0_4px_16px_-4px_rgba(0,0,0,0.08)] backdrop-blur-3xl dark:border-neutral-700/70 dark:bg-neutral-900/90 dark:shadow-[0_24px_64px_-12px_rgba(0,0,0,0.55),0_4px_16px_-4px_rgba(0,0,0,0.35)]">
              <div className="space-y-4">
                <div>
                  <h2 className="mb-1.5 tracking-tight text-neutral-900 dark:text-neutral-100">{title}</h2>
                  <p className="text-sm text-neutral-500 dark:text-neutral-400">
                    {description}
                  </p>
                </div>

                <AnimatePresence mode="wait">
                  {notifySent ? (
                    <motion.div
                      key="sent"
                      initial={{ opacity: 0, scale: 0.9, y: 6 }}
                      animate={{ opacity: 1, scale: 1, y: 0 }}
                      exit={{ opacity: 0 }}
                      transition={popSpring}
                      className="flex items-center gap-2 rounded-xl border border-emerald-200/70 bg-emerald-50/80 px-4 py-3 text-sm text-emerald-700"
                    >
                      <Check className="h-4 w-4 shrink-0" />
                      We&apos;ll notify you at <span className="font-mono">{email}</span>
                    </motion.div>
                  ) : (
                    <motion.div key="form" className="space-y-3">
                      <motion.input
                        type="email"
                        value={email}
                        onChange={(event) => onEmailChange(event.target.value)}
                        placeholder="you@company.com"
                        whileFocus={{ scale: 1.01 }}
                        transition={spring}
                        className="w-full rounded-xl border border-neutral-200 bg-white/90 px-4 py-3 text-sm text-neutral-900 shadow-[0_1px_4px_rgba(0,0,0,0.06)] transition-all focus:border-neutral-400 focus:outline-none focus:ring-4 focus:ring-neutral-900/6 dark:border-neutral-700 dark:bg-neutral-950/80 dark:text-neutral-100 dark:focus:border-neutral-500 dark:focus:ring-neutral-200/10"
                      />
                      <div className="flex gap-2">
                        <motion.button
                          onClick={onClose}
                          whileHover={{ scale: 1.02, backgroundColor: '#f5f5f5' }}
                          whileTap={{ scale: 0.97 }}
                          transition={popSpring}
                          className="flex-1 rounded-xl border border-neutral-200 py-3 text-sm transition-colors hover:bg-neutral-50 dark:border-neutral-700 dark:text-neutral-200 dark:hover:bg-neutral-800"
                        >
                          Cancel
                        </motion.button>
                        <motion.button
                          onClick={onSubmit}
                          disabled={!email.trim() || isSubmitting}
                          whileHover={email.trim() ? { scale: 1.02, y: -1 } : {}}
                          whileTap={email.trim() ? { scale: 0.97 } : {}}
                          transition={popSpring}
                          className="flex-1 rounded-xl bg-neutral-900 py-3 text-sm text-white shadow-[0_2px_12px_rgba(0,0,0,0.18)] transition-colors hover:bg-neutral-800 disabled:cursor-not-allowed disabled:opacity-40 dark:bg-neutral-100 dark:text-neutral-900 dark:hover:bg-neutral-200"
                        >
                          {isSubmitting ? 'Sending...' : 'Notify me'}
                        </motion.button>
                      </div>
                      {queueError && (
                        <p className="text-xs text-red-600 dark:text-red-400">{queueError}</p>
                      )}
                    </motion.div>
                  )}
                </AnimatePresence>
              </div>
            </div>
          </motion.div>
        </>
      )}
    </AnimatePresence>
  )
}
