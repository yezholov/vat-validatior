import {
  VatApiError,
  type QueueVatRequest,
  type QueueVatResponse,
  type VatHistoryResponse,
  type VatRequest,
  type VatResponse,
} from '../model/types'
import { getStoredSessionId, persistSessionIdFromHeaders, sessionHeaderName } from './session'

const JSON_HEADERS = {
  'Content-Type': 'application/json',
}

interface BackendJsonError {
  error?: string
  suggest_queue?: boolean
  message?: string
  actionSucceed?: boolean
  errorWrappers?: Array<{
    error?: string
  }>
}

function extractWrappedBackendError(payload: BackendJsonError): string | null {
  if (!Array.isArray(payload.errorWrappers) || payload.errorWrappers.length === 0) {
    return null
  }
  const first = payload.errorWrappers[0]
  return typeof first?.error === 'string' && first.error.trim() ? first.error : null
}

function isMsUnavailableWrappedPayload(payload: unknown): payload is BackendJsonError {
  if (!payload || typeof payload !== 'object') {
    return false
  }
  const candidate = payload as BackendJsonError
  return extractWrappedBackendError(candidate) === 'MS_UNAVAILABLE'
}

async function parseErrorPayload(response: Response): Promise<{ message: string; backendError: string | null; suggestQueue: boolean }> {
  try {
    const raw = await response.text()
    if (!raw.trim()) {
      return {
        message: `Request failed with status ${response.status}`,
        backendError: null,
        suggestQueue: false,
      }
    }

    try {
      const parsed = JSON.parse(raw) as BackendJsonError
      const wrappedError = extractWrappedBackendError(parsed)
      const backendError = wrappedError ?? parsed.error ?? null
      const suggestQueue =
        parsed.suggest_queue === true ||
        backendError === 'COUNTRY_OFFLINE'
      return {
        message:
          parsed.message ??
          (backendError === 'VIES_UNAVAILABLE'
            ? 'VIES service is temporarily unavailable. We can send you the result by email.'
            : backendError === 'COUNTRY_OFFLINE'
              ? 'This country VAT service is temporarily unavailable. We can send you the result by email.'
              : backendError ?? raw),
        backendError,
        suggestQueue,
      }
    } catch {
      return {
        message: raw.trim(),
        backendError: null,
        suggestQueue: false,
      }
    }
  } catch {
    return {
      message: `Request failed with status ${response.status}`,
      backendError: null,
      suggestQueue: false,
    }
  }
}

function mapStatusToError(
  status: number,
  fallbackMessage: string,
  backendError: string | null = null,
  suggestQueue = false,
): VatApiError {
  if (backendError === 'MS_UNAVAILABLE' || backendError === 'VIES_UNAVAILABLE') {
    return new VatApiError(
      'VIES service is temporarily unavailable. We can send you the result by email.',
      'VIES_UNAVAILABLE',
      status,
      backendError,
      true,
    )
  }

  if (backendError === 'COUNTRY_OFFLINE') {
    return new VatApiError(
      fallbackMessage || 'This country VAT service is temporarily unavailable. We can send you the result by email.',
      'VIES_UNAVAILABLE',
      status,
      backendError,
      true,
    )
  }

  if (status === 400) {
    return new VatApiError(fallbackMessage, 'BAD_REQUEST', status, backendError, suggestQueue)
  }

  if (status === 503) {
    return new VatApiError(
      'VIES service is temporarily unavailable. We can send you the result by email.',
      'VIES_UNAVAILABLE',
      status,
      backendError,
      suggestQueue,
    )
  }

  if (status === 409 && backendError === 'QUEUE_DISABLED_WHILE_VIES_HEALTHY') {
    return new VatApiError(
      'Queue is disabled while VIES is healthy.',
      'QUEUE_DISABLED_WHILE_VIES_HEALTHY',
      status,
      backendError,
      suggestQueue,
    )
  }

  if (status === 429) {
    return new VatApiError('Too many requests. Please try again shortly.', 'RATE_LIMITED', status, backendError, suggestQueue)
  }

  if (status >= 500) {
    return new VatApiError('Server error. Please try again in a moment.', 'SERVER_ERROR', status, backendError, suggestQueue)
  }

  return new VatApiError(fallbackMessage, 'UNKNOWN', status, backendError, suggestQueue)
}

async function parseJsonOrThrow<T>(response: Response, context: string): Promise<T> {
  try {
    return (await response.json()) as T
  } catch {
    throw new VatApiError(`Invalid JSON received from ${context}.`, 'UNKNOWN', response.status)
  }
}

export interface ValidateVatResult {
  sessionId: string | null
  data: VatResponse
}

export async function validateVat(vatNumber: string): Promise<ValidateVatResult> {
  const requestBody: VatRequest = { vatNumber }
  const storedSessionId = getStoredSessionId()
  const headers = new Headers(JSON_HEADERS)

  if (storedSessionId) {
    headers.set(sessionHeaderName(), storedSessionId)
  }

  let response: Response
  try {
    response = await fetch('/api/validate', {
      method: 'POST',
      headers,
      body: JSON.stringify(requestBody),
    })
  } catch {
    throw new VatApiError('Network error while validating VAT.', 'NETWORK_ERROR')
  }

  if (!response.ok) {
    const payload = await parseErrorPayload(response)
    throw mapStatusToError(response.status, payload.message, payload.backendError, payload.suggestQueue)
  }

  const data = await parseJsonOrThrow<unknown>(response, '/api/validate')
  if (isMsUnavailableWrappedPayload(data)) {
    throw new VatApiError(
      'VIES service is temporarily unavailable. We can send you the result by email.',
      'VIES_UNAVAILABLE',
      response.status,
      'MS_UNAVAILABLE',
      true,
    )
  }
  const sessionId = persistSessionIdFromHeaders(response.headers) ?? storedSessionId

  return { data: data as VatResponse, sessionId }
}

export interface GetVatHistoryResult {
  sessionId: string | null
  data: VatHistoryResponse
}

export async function getVatHistory(): Promise<GetVatHistoryResult> {
  const storedSessionId = getStoredSessionId()

  if (!storedSessionId) {
    return { sessionId: null, data: { history: [] } }
  }

  const headers = new Headers()
  headers.set(sessionHeaderName(), storedSessionId)

  let response: Response
  try {
    response = await fetch('/api/history', {
      method: 'GET',
      headers,
    })
  } catch {
    throw new VatApiError('Network error while loading session history.', 'NETWORK_ERROR')
  }

  if (!response.ok) {
    const payload = await parseErrorPayload(response)
    throw mapStatusToError(response.status, payload.message, payload.backendError, payload.suggestQueue)
  }

  const data = await parseJsonOrThrow<VatHistoryResponse>(response, '/api/history')
  const sessionId = persistSessionIdFromHeaders(response.headers) ?? storedSessionId

  return { data, sessionId }
}

export async function queueVatValidation(vatNumber: string, email: string): Promise<QueueVatResponse> {
  const requestBody: QueueVatRequest = {
    vatNumber,
    email,
  }

  let response: Response
  try {
    response = await fetch('/api/vat/queue', {
      method: 'POST',
      headers: new Headers(JSON_HEADERS),
      body: JSON.stringify(requestBody),
    })
  } catch {
    throw new VatApiError('Network error while queueing VAT validation.', 'NETWORK_ERROR')
  }

  if (!response.ok) {
    const payload = await parseErrorPayload(response)
    throw mapStatusToError(response.status, payload.message, payload.backendError, payload.suggestQueue)
  }

  return parseJsonOrThrow<QueueVatResponse>(response, '/api/vat/queue')
}
