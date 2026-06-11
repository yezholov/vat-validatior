const SESSION_STORAGE_KEY = 'vat-validator.session-id'
const SESSION_HEADER = 'X-Session-ID'

export function getStoredSessionId(): string | null {
  return window.localStorage.getItem(SESSION_STORAGE_KEY)
}

export function persistSessionIdFromHeaders(headers: Headers): string | null {
  const headerValue = headers.get(SESSION_HEADER)

  if (!headerValue) {
    return null
  }

  window.localStorage.setItem(SESSION_STORAGE_KEY, headerValue)
  return headerValue
}

export function sessionHeaderName(): string {
  return SESSION_HEADER
}
