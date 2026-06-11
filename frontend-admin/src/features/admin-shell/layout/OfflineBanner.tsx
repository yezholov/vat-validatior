export function OfflineBanner({ visible }: { visible: boolean }) {
  if (!visible) {
    return null
  }

  return (
    <div className="sticky top-0 z-20 border-b border-amber-300/70 bg-amber-50/90 px-8 py-2 text-[12px] text-amber-800 backdrop-blur-md dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-400/50">
      System is offline. Incoming VAT lookups are paused.
    </div>
  )
}
