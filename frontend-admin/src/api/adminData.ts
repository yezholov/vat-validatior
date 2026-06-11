import { fetchJson } from './adminApi'

export interface AdminRequestItem {
  id: string
  vatNumber: string
  name: string
  address: string
  valid: boolean
  requestDate: string
  createdAt: string
}

export interface AdminRequestsPage {
  page: number
  limit: number
  total: number
  items: AdminRequestItem[]
}

export interface AdminCompanyItem {
  vatNumber: string
  name: string
  address: string
  firstSeen: string
  lastValidation: string
}

export interface AdminCompaniesPage {
  page: number
  limit: number
  total: number
  items: AdminCompanyItem[]
}

export interface VatEntityHistoryItem {
  date: string
  name: string
  address: string
}

/** Same JSON shape as public VATResponse (`valid` field in API). */
export interface AdminCompanyDetailResponse {
  vatNumber: string
  valid: boolean
  name: string
  address: string
  requestDate: string
  history?: VatEntityHistoryItem[]
}

const DEFAULT_LIMIT = 50
const MIN_LIMIT = 1
const MAX_LIMIT = 200

export function clampAdminLimit(limit: number): number {
  if (!Number.isFinite(limit) || limit < MIN_LIMIT || limit > MAX_LIMIT) {
    return DEFAULT_LIMIT
  }
  return Math.floor(limit)
}

export async function getAdminRequests(params: { page?: number; limit?: number } = {}): Promise<AdminRequestsPage> {
  const page = typeof params.page === 'number' && params.page >= 1 ? Math.floor(params.page) : 1
  const limit = params.limit !== undefined ? clampAdminLimit(params.limit) : DEFAULT_LIMIT
  const searchParams = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  })
  return fetchJson<AdminRequestsPage>(`/api/admin/requests?${searchParams.toString()}`, {
    method: 'GET',
  })
}

export async function getAdminCompanies(params: { page?: number; limit?: number } = {}): Promise<AdminCompaniesPage> {
  const page = typeof params.page === 'number' && params.page >= 1 ? Math.floor(params.page) : 1
  const limit = params.limit !== undefined ? clampAdminLimit(params.limit) : DEFAULT_LIMIT
  const searchParams = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  })
  return fetchJson<AdminCompaniesPage>(`/api/admin/companies?${searchParams.toString()}`, {
    method: 'GET',
  })
}

export async function getAdminCompany(vatSegment: string): Promise<AdminCompanyDetailResponse> {
  const trimmed = vatSegment.trim()
  const path = `/api/admin/companies/${encodeURIComponent(trimmed)}`
  return fetchJson<AdminCompanyDetailResponse>(path, {
    method: 'GET',
  })
}
