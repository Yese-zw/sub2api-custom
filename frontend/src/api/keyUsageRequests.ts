import { buildGatewayUrl } from './url'

export type ProvenanceMatchStatus = 'matched' | 'unmatched' | 'pending' | 'disabled'

export interface KeyRequestProvenance {
  status: ProvenanceMatchStatus
  match_by?: 'request_id' | 'fingerprint'
  account_label?: string
  masked_email?: string
  upstream_id?: string
  upstream_at?: string
}

export interface KeyRequestRecord {
  id: number
  request_id: string
  created_at: string
  model: string
  stream: boolean
  input_tokens: number
  output_tokens: number
  cache_creation_tokens: number
  cache_read_tokens: number
  total_tokens: number
  /** Standard cost (list price, before the rate multiplier). */
  cost: number
  actual_cost: number
  duration_ms: number | null
  provenance: KeyRequestProvenance
}

export interface KeyRequestRecordsPage {
  items: KeyRequestRecord[]
  page: number
  page_size: number
  total: number
  pages: number
  provenance: { enabled: boolean; as_of: string | null }
}

export interface KeyRequestRecordsQuery {
  page: number
  pageSize: number
  startDate?: string
  endDate?: string
  timezone?: string
}

/**
 * GET /v1/usage/requests — the caller key's own request records, each matched
 * against the upstream provenance records. Authenticated by the API key itself.
 */
export async function fetchKeyRequestRecords(apiKey: string, query: KeyRequestRecordsQuery, signal?: AbortSignal): Promise<KeyRequestRecordsPage> {
  const params = new URLSearchParams({ page: String(query.page), page_size: String(query.pageSize) })
  if (query.startDate) params.set('start_date', query.startDate)
  if (query.endDate) params.set('end_date', query.endDate)
  if (query.timezone) params.set('timezone', query.timezone)
  const res = await fetch(`${buildGatewayUrl('/v1/usage/requests')}?${params.toString()}`, {
    headers: { Authorization: `Bearer ${apiKey}` },
    signal,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => null)
    throw new Error(body?.error?.message || body?.message || `HTTP ${res.status}`)
  }
  const body = (await res.json()) as Partial<KeyRequestRecordsPage> | null
  return {
    items: Array.isArray(body?.items) ? body.items : [],
    page: Number(body?.page) || query.page,
    page_size: Number(body?.page_size) || query.pageSize,
    total: Number(body?.total) || 0,
    pages: Number(body?.pages) || 0,
    provenance: body?.provenance ?? { enabled: false, as_of: null },
  }
}
