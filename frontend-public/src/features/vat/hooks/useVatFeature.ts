import { useCallback, useEffect, useMemo, useState } from 'react'
import { getVatHistory, queueVatValidation, validateVat } from '../api/vatApi'
import { VatApiError, type VatResponse } from '../model/types'
import { normalizeVatNumber, validateVatFormat } from '../model/validation'

interface SubmitOptions {
  vatOverride?: string
  suppressUnavailableModal?: boolean
}

type SubmitStatus = 'success' | 'validation_error' | 'vies_unavailable' | 'error'

interface SubmitResult {
  status: SubmitStatus
  vatNumber: string
}

export function useVatFeature() {
  const [vatNumber, setVatNumber] = useState('')
  const [result, setResult] = useState<VatResponse | null>(null)
  const [sessionHistory, setSessionHistory] = useState<VatResponse[]>([])
  const [isChecking, setIsChecking] = useState(false)
  const [isHistoryLoading, setIsHistoryLoading] = useState(false)
  const [showHistory, setShowHistory] = useState(false)
  const [validationError, setValidationError] = useState<string | null>(null)
  const [requestError, setRequestError] = useState<string | null>(null)
  const [showUnavailable, setShowUnavailable] = useState(false)
  const [unavailableTitle, setUnavailableTitle] = useState('VIES is temporarily unavailable')
  const [unavailableDescription, setUnavailableDescription] = useState(
    'Leave your email and we can send VAT validation details once service is available.',
  )
  const [email, setEmail] = useState('')
  const [notifySent, setNotifySent] = useState(false)
  const [queueError, setQueueError] = useState<string | null>(null)
  const [isQueueSubmitting, setIsQueueSubmitting] = useState(false)
  const [pendingQueueVat, setPendingQueueVat] = useState<string | null>(null)

  const loadHistory = useCallback(async () => {
    setIsHistoryLoading(true)
    try {
      const historyResult = await getVatHistory()
      setSessionHistory(historyResult.data.history)
    } catch {
      setRequestError('Could not load your session history right now.')
    } finally {
      setIsHistoryLoading(false)
    }
  }, [])

  useEffect(() => {
    // Initial load of persisted session history.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadHistory()
  }, [loadHistory])

  useEffect(() => {
    const timeoutId = window.setTimeout(() => {
      setValidationError(vatNumber ? validateVatFormat(vatNumber) : null)
    }, 1200)

    return () => {
      window.clearTimeout(timeoutId)
    }
  }, [vatNumber])

  const handleVatNumberChange = useCallback((rawValue: string) => {
    setVatNumber(normalizeVatNumber(rawValue))
    setValidationError(null)
    setRequestError(null)
  }, [])

  const submitVatCheck = useCallback(
    async (options?: SubmitOptions): Promise<SubmitResult> => {
      const rawVat = options?.vatOverride ?? vatNumber
      const normalizedVat = normalizeVatNumber(rawVat)
      const formatError = validateVatFormat(normalizedVat)

      if (formatError) {
        setValidationError(formatError)
        return { status: 'validation_error', vatNumber: normalizedVat }
      }

      if (isChecking) {
        return { status: 'error', vatNumber: normalizedVat }
      }

      if (options?.vatOverride) {
        setVatNumber(normalizedVat)
      }

      setValidationError(null)
      setRequestError(null)
      setQueueError(null)
      setIsChecking(true)

      try {
        const validation = await validateVat(normalizedVat)
        setResult(validation.data)
        setShowHistory(false)
        setPendingQueueVat(validation.data.vatNumber)
        setShowUnavailable(false)

        try {
          const history = await getVatHistory()
          setSessionHistory(history.data.history)
        } catch {
          setRequestError('VAT was validated, but history could not be refreshed.')
        }

        return { status: 'success', vatNumber: normalizedVat }
      } catch (error) {
        if (
          error instanceof VatApiError &&
          error.code === 'VIES_UNAVAILABLE' &&
          options?.suppressUnavailableModal !== true
        ) {
          setPendingQueueVat(normalizedVat)
          if (error.backendError === 'COUNTRY_OFFLINE') {
            setUnavailableTitle('Country VAT service is temporarily unavailable')
            setUnavailableDescription(error.message)
          } else {
            setUnavailableTitle('VIES is temporarily unavailable')
            setUnavailableDescription(
              'Leave your email and we can send VAT validation details once service is available.',
            )
          }
          setShowUnavailable(true)
          return { status: 'vies_unavailable', vatNumber: normalizedVat }
        }

        if (error instanceof Error) {
          setRequestError(error.message)
        } else {
          setRequestError('Unexpected error during VAT validation.')
        }

        return { status: 'error', vatNumber: normalizedVat }
      } finally {
        setIsChecking(false)
      }
    },
    [isChecking, vatNumber],
  )

  const resetResult = useCallback(() => {
    setResult(null)
    setVatNumber('')
    setShowHistory(false)
    setValidationError(null)
    setRequestError(null)
    setQueueError(null)
    setNotifySent(false)
    setShowUnavailable(false)
    setUnavailableTitle('VIES is temporarily unavailable')
    setUnavailableDescription('Leave your email and we can send VAT validation details once service is available.')
  }, [])

  const recentInquiries = useMemo(() => sessionHistory.slice(0, 10), [sessionHistory])

  const closeUnavailableModal = useCallback(() => {
    setShowUnavailable(false)
    setNotifySent(false)
    setQueueError(null)
  }, [])

  const submitNotification = useCallback(async () => {
    const trimmedEmail = email.trim()
    if (!trimmedEmail || !pendingQueueVat || isQueueSubmitting) {
      return
    }

    setIsQueueSubmitting(true)
    setQueueError(null)

    try {
      await queueVatValidation(pendingQueueVat, trimmedEmail)
      setNotifySent(true)
      window.setTimeout(() => {
        setShowUnavailable(false)
        setNotifySent(false)
        setEmail('')
      }, 2200)
      return
    } catch (error) {
      if (error instanceof VatApiError && error.code === 'QUEUE_DISABLED_WHILE_VIES_HEALTHY') {
        setShowUnavailable(false)
        setNotifySent(false)
        await submitVatCheck({ vatOverride: pendingQueueVat, suppressUnavailableModal: true })
        return
      }

      if (error instanceof Error) {
        setQueueError(error.message)
      } else {
        setQueueError('Could not queue your request right now.')
      }
    } finally {
      setIsQueueSubmitting(false)
    }
  }, [email, isQueueSubmitting, pendingQueueVat, submitVatCheck])

  return {
    vatNumber,
    setVatNumber,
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
  }
}
