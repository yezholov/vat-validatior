import { motion } from 'motion/react'
import { Building2, LayoutDashboard, ListChecks, LogOut, Power } from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { Search } from 'lucide-react'

const spring = { type: 'spring' as const, stiffness: 400, damping: 30, mass: 0.8 }

type SidebarItem = {
  to: string
  label: string
  icon: typeof LayoutDashboard
}

const items: SidebarItem[] = [
  { to: '/overview', label: 'Overview', icon: LayoutDashboard },
  { to: '/requests', label: 'Requests', icon: ListChecks },
  { to: '/companies', label: 'Companies', icon: Building2 },
]

export function AdminSidebar({
  online,
  isUpdatingOnline,
  email,
  onToggleOnline,
  onQuit,
}: {
  online: boolean
  isUpdatingOnline: boolean
  email: string
  onToggleOnline: () => void
  onQuit: () => void
}) {
  return (
    <aside className="flex h-full w-[240px] shrink-0 flex-col border-r border-black/[0.06] bg-white/55 backdrop-blur-2xl dark:border-white/[0.08] dark:bg-zinc-900/55">
      <div className="px-5 pb-3 pt-5">
        <div className="flex items-center gap-2.5">
          <div className="grid size-7 place-items-center rounded-2xl bg-[var(--primary-color)] shadow-[0_2px_12px_rgba(69,155,230,0.3)] text-[11px] tracking-tight text-white"><Search className="h-5 w-5 text-white" /></div>
          <span className="text-[13px] tracking-tight text-zinc-900 dark:text-zinc-100">VAT Admin</span>
        </div>
      </div>

      <nav className="flex flex-col gap-0.5 px-3 pt-2">
        {items.map((item) => {
          const Icon = item.icon
          return (
            <NavLink key={item.to} to={item.to}>
              {({ isActive }) => (
                <motion.span
                  whileTap={{ scale: 0.98 }}
                  transition={spring}
                  className={`relative flex items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-left text-[13px] ${
                    isActive
                      ? 'text-zinc-900 dark:text-zinc-100'
                      : 'text-zinc-500 hover:bg-black/[0.04] hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-white/[0.05] dark:hover:text-zinc-100'
                  }`}
                >
                  {isActive && (
                    <motion.span
                      layoutId="sidebar-active"
                      className="absolute inset-0 rounded-lg border border-black/[0.06] bg-white shadow-[0_1px_2px_rgba(0,0,0,0.04)] dark:border-white/[0.08] dark:bg-zinc-800"
                      transition={spring}
                    />
                  )}
                  <Icon className="relative size-4 shrink-0" />
                  <span className="relative">{item.label}</span>
                </motion.span>
              )}
            </NavLink>
          )
        })}
      </nav>

      <div className="mt-auto flex flex-col gap-2 px-3 pb-3">
        <div className="flex items-center justify-between rounded-lg border border-black/[0.05] bg-black/[0.03] px-2.5 py-2 dark:border-white/[0.08] dark:bg-white/[0.05]">
          <div className="flex min-w-0 items-center gap-2">
            <span className={`size-1.5 rounded-full ${online ? 'bg-emerald-500' : 'bg-zinc-400'}`} />
            <span className="truncate text-[12px] text-zinc-600 dark:text-zinc-300">{online ? 'System online' : 'System offline'}</span>
          </div>
          <motion.button
            type="button"
            onClick={onToggleOnline}
            disabled={isUpdatingOnline}
            whileTap={{ scale: 0.92 }}
            transition={spring}
            className={`grid size-6 place-items-center rounded-md transition-colors ${
              online
                ? 'text-zinc-500 hover:bg-black/5 hover:text-zinc-900 dark:text-zinc-300 dark:hover:bg-white/10 dark:hover:text-zinc-100'
                : 'bg-[#459BE6] text-white'
            } ${isUpdatingOnline ? 'opacity-70' : ''}`}
            title={online ? 'Set offline' : 'Set online'}
          >
            <Power className="size-3.5" />
          </motion.button>
        </div>

        <div className="flex items-center gap-2 rounded-lg px-2.5 py-2">
          <div className="grid size-7 shrink-0 place-items-center rounded-full bg-zinc-200 text-[11px] text-zinc-700 dark:bg-zinc-700 dark:text-zinc-100">
            {email.slice(0, 1).toUpperCase()}
          </div>
          <span className="flex-1 truncate text-[12px] text-zinc-700 dark:text-zinc-200">{email}</span>
          <motion.button
            type="button"
            onClick={onQuit}
            whileTap={{ scale: 0.92 }}
            transition={spring}
            title="Sign out"
            className="grid size-6 place-items-center rounded-md text-zinc-500 hover:bg-black/5 hover:text-zinc-900 dark:text-zinc-300 dark:hover:bg-white/10 dark:hover:text-zinc-100"
          >
            <LogOut className="size-3.5" />
          </motion.button>
        </div>
      </div>
    </aside>
  )
}
