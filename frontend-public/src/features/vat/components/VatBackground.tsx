import { motion } from 'motion/react'

export function VatBackground() {
  return (
    <>
      <motion.div
        className="pointer-events-none absolute h-[520px] w-[520px] rounded-full bg-[var(--primary-color)]/10 blur-[100px]"
        style={{ top: '-10%', left: '-8%' }}
        animate={{ x: [0, 40, 0], y: [15, 20, 0] }}
        transition={{ duration: 12, repeat: Number.POSITIVE_INFINITY, repeatType: 'mirror', ease: 'easeInOut' }}
      />
      <motion.div
        className="pointer-events-none absolute h-[400px] w-[400px] rounded-full bg-[var(--primary-color)]/10 blur-[120px]"
        style={{ bottom: '-5%', right: '-6%' }}
        animate={{ x: [0, -35, 0], y: [0, -25, 0] }}
        transition={{
          duration: 10,
          repeat: Number.POSITIVE_INFINITY,
          repeatType: 'mirror',
          ease: 'easeInOut',
          delay: 2,
        }}
      />
      <motion.div
        className="pointer-events-none absolute h-[280px] w-[280px] rounded-full bg-[var(--primary-color)]/12 blur-[80px]"
        style={{ top: '40%', right: '12%' }}
        animate={{ x: [0, 20, -15, 0], y: [10, -10, 5, 0] }}
        transition={{
          duration: 15,
          repeat: Number.POSITIVE_INFINITY,
          repeatType: 'mirror',
          ease: 'easeInOut',
          delay: 4,
        }}
      />
    </>
  )
}
