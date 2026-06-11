import type { ReactNode } from 'react'

export function GlassCard({ children, className = '' }: { children: ReactNode; className?: string }) {
  return (
    <div
      className={`rounded-3xl border border-neutral-200/70 bg-white/75 p-8 shadow-[0_8px_40px_-8px_rgba(0,0,0,0.12),0_2px_8px_-2px_rgba(0,0,0,0.06)] backdrop-blur-2xl transition-all duration-300 dark:border-neutral-700/70 dark:bg-neutral-900/75 dark:shadow-[0_8px_40px_-8px_rgba(0,0,0,0.45),0_2px_8px_-2px_rgba(0,0,0,0.35)]  ${className}`}
    >
      {children}
    </div>
  )
}
export function StatusDot({ valid }: { valid: boolean }) {
  return <span className={`inline-block size-1.5 rounded-full ${valid ? 'bg-emerald-500' : 'bg-red-500'}`} />
}