import { useEffect, useRef } from 'react'
import { AnimatePresence, motion } from 'motion/react'
import { useNavigate, useParams } from 'react-router-dom'
import { useVatFeature } from '../hooks/useVatFeature'
import { normalizeVatNumber } from '../model/validation'
import { RecentInquiries } from './RecentInquiries'
import { ServiceStatusModal } from './ServiceStatusModal'
import { softSpring } from './animation'
import { VatBackground } from './VatBackground'
import { VatInputCard } from './VatInputCard'
import { VatResultCard } from './VatResultCard'

export function VatChecker() {
  const navigate = useNavigate()
  const { vatNumber: routeVatNumber } = useParams()
  const autoSearchedVat = useRef<string | null>(null)
  const normalizedRouteVat = routeVatNumber ? normalizeVatNumber(routeVatNumber) : null

  const {
    vatNumber,
    handleVatNumberChange,
    result,
    sessionHistory,
    recentInquiries,
    isChecking,
    isHistoryLoading,
    showHistory,
    setShowHistory,
    validationError,
    requestError,
    showUnavailable,
    unavailableTitle,
    unavailableDescription,
    email,
    setEmail,
    notifySent,
    queueError,
    isQueueSubmitting,
    submitVatCheck,
    resetResult,
    closeUnavailableModal,
    submitNotification,
  } = useVatFeature()

  const visibleResult = result && normalizedRouteVat && result.vatNumber === normalizedRouteVat ? result : null

  useEffect(() => {
    if (!routeVatNumber) {
      autoSearchedVat.current = null
      return
    }

    const normalizedRouteVat = normalizeVatNumber(routeVatNumber)
    if (!normalizedRouteVat) {
      return
    }

    if (autoSearchedVat.current === normalizedRouteVat) {
      return
    }

    autoSearchedVat.current = normalizedRouteVat
    void submitVatCheck({ vatOverride: normalizedRouteVat })
  }, [routeVatNumber, submitVatCheck])

  const handleSubmit = async () => {
    const submitResult = await submitVatCheck()
    if (submitResult.status === 'success') {
      autoSearchedVat.current = submitResult.vatNumber
      navigate(`/${submitResult.vatNumber}`)
    }
  }

  const handleSelectRecent = async (selectedVat: string) => {
    const submitResult = await submitVatCheck({ vatOverride: selectedVat })
    if (submitResult.status === 'success') {
      autoSearchedVat.current = submitResult.vatNumber
      navigate(`/${submitResult.vatNumber}`)
    }
  }

  const handleReset = () => {
    autoSearchedVat.current = null
    resetResult()
    navigate('/')
  }

  return (
    <div className="relative flex min-h-screen items-center justify-center overflow-hidden p-6">
      <VatBackground />

      <motion.div layout transition={softSpring} className="relative z-10 flex w-full max-w-xl flex-col gap-6">
        <AnimatePresence mode="wait">
          {!visibleResult ? (
            <VatInputCard
              vatNumber={vatNumber}
              validationError={validationError}
              requestError={requestError}
              isChecking={isChecking}
              showUnavailable={showUnavailable}
              onVatChange={(value) => {
                handleVatNumberChange(value)
              }}
              onSubmit={() => void handleSubmit()}
            />
          ) : (
            <VatResultCard
              result={visibleResult}
              showHistory={showHistory}
              sessionHistory={sessionHistory}
              showSessionHistory
              requestError={requestError}
              onReset={handleReset}
              onToggleHistory={() => setShowHistory(!showHistory)}
            />
          )}
        </AnimatePresence>

        <AnimatePresence mode="popLayout">
          {!visibleResult && (
            <motion.div layout>
              <RecentInquiries
                items={recentInquiries}
                showUnavailable={showUnavailable}
                isHistoryLoading={isHistoryLoading}
                onSelect={(selectedVat) => void handleSelectRecent(selectedVat)}
              />
            </motion.div>
          )}
        </AnimatePresence>
      </motion.div>

      <ServiceStatusModal
        show={showUnavailable}
        title={unavailableTitle}
        description={unavailableDescription}
        email={email}
        notifySent={notifySent}
        queueError={queueError}
        isSubmitting={isQueueSubmitting}
        onEmailChange={setEmail}
        onClose={closeUnavailableModal}
        onSubmit={() => void submitNotification()}
      />
    </div>
  )
}
