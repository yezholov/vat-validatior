export interface AdminMeResponse {
  email: string
}

export interface ViesOfflineResponse {
  forcedOffline: boolean
}

interface RequestMagicLinkPayload {
  email: string
}

interface VerifyMagicLinkPayload {
  email: string
  pass: string
}

interface ErrorPayload {
  error?: string
  message?: string
}

export class AdminApiError extends Error {
  status: number | null

  constructor(message: string, status: number | null = null) {
    super(message)
    this.name = 'AdminApiError'
    this.status = status
  }
}

async function parseErrorMessage(response: Response): Promise<string> {
  const fallback = `Request failed with status ${response.status}`
  try {
    const raw = await response.text()
    if (!raw.trim()) {
      return fallback
    }

    try {
      const parsed = JSON.parse(raw) as ErrorPayload
      return parsed.message ?? parsed.error ?? raw
    } catch {
      return raw
    }
  } catch {
    return fallback
  }
}

export async function fetchJson<T>(url: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(url, {
      credentials: 'include',
      ...init,
    })
  } catch {
    throw new AdminApiError('Network error. Please check your connection.')
  }

  if (!response.ok) {
    throw new AdminApiError(await parseErrorMessage(response), response.status)
  }

  try {
    return (await response.json()) as T
  } catch {
    throw new AdminApiError('Invalid server response.', response.status)
  }
}

export async function requestAdminAuth(email: string): Promise<void> {
  const payload: RequestMagicLinkPayload = { email }
  await fetchJson<{ message: string }>('/api/admin/auth/request', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
}

export async function verifyAdminAuth(email: string, pass: string): Promise<AdminMeResponse> {
  const payload: VerifyMagicLinkPayload = { email, pass }
  return fetchJson<AdminMeResponse>('/api/admin/auth/verify', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
}

export async function getAdminMe(): Promise<AdminMeResponse> {
  return fetchJson<AdminMeResponse>('/api/admin/me')
}

export async function getViesOffline(): Promise<ViesOfflineResponse> {
  return fetchJson<ViesOfflineResponse>('/api/debug/vies/offline')
}

export async function setViesOffline(enabled: boolean): Promise<ViesOfflineResponse> {
  return fetchJson<ViesOfflineResponse>(`/api/debug/vies/offline?enabled=${enabled ? 'true' : 'false'}`)
}

// TODO: Replace placeholder once backend exposes logout endpoint.
export async function logoutAdmin(): Promise<void> {
  return Promise.resolve()
}
