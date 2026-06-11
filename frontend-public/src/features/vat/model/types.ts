export interface VatRequest {
  vatNumber: string
}

export interface VatChangeEntry {
  date: string
  name: string
  address: string
}

export interface VatResponse {
  vatNumber: string
  valid: boolean
  name: string
  address: string
  requestDate: string
  history?: VatChangeEntry[]
}

export interface VatHistoryResponse {
  history: VatResponse[]
}

export interface QueueVatRequest {
  vatNumber: string
  email: string
}

export interface QueueVatResponse {
  message: string
}

export type VatApiErrorCode =
  | 'BAD_REQUEST'
  | 'VIES_UNAVAILABLE'
  | 'QUEUE_DISABLED_WHILE_VIES_HEALTHY'
  | 'RATE_LIMITED'
  | 'SERVER_ERROR'
  | 'NETWORK_ERROR'
  | 'UNKNOWN'

export class VatApiError extends Error {
  code: VatApiErrorCode
  status: number | null
  backendError: string | null
  suggestQueue: boolean

  constructor(
    message: string,
    code: VatApiErrorCode,
    status: number | null = null,
    backendError: string | null = null,
    suggestQueue = false,
  ) {
    super(message)
    this.name = 'VatApiError'
    this.code = code
    this.status = status
    this.backendError = backendError
    this.suggestQueue = suggestQueue
  }
}
