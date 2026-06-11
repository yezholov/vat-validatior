import { fetchJson } from './adminApi'

export type AdminStatsRange = '24h' | '7d' | '14d' | '30d'

export interface AdminStatsTotals {
  requests: number
  success: number
  cached: number
  avg_duration_ms: number
  unique_sessions: number
}

export interface AdminStatsBucketPoint {
  timestamp: string
  requests: number
  success: number
  cached: number
}

export interface AdminStatsResponse {
  range: string
  bucket_size: string
  totals: AdminStatsTotals
  chart: AdminStatsBucketPoint[]
}

export async function getAdminStats(range: AdminStatsRange): Promise<AdminStatsResponse> {
  const params = new URLSearchParams({ range })
  return fetchJson<AdminStatsResponse>(`/api/admin/stats?${params.toString()}`, {
    method: 'GET',
  })
}
