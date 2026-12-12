import { apiClient } from './client'

/** One usage window of an upstream account, e.g. "5h", "7d" or "F". */
export interface ProvenanceQuota {
  label: string
  percent: number
  resetAt?: string
}

export interface ProvenanceAccount {
  id: string
  label: string
  maskedEmail: string
  state: string
  sampledAt?: string
  createdAt?: string
  platform: string
  type: string
  plan: string
  schedulable: boolean | null
  quotas: ProvenanceQuota[]
}

export interface ProvenanceAccountsPayload {
  accounts: ProvenanceAccount[]
  mode?: string
  fetched_at: string
  /** True when the upstream failed and the last good snapshot is served. */
  stale: boolean
}

/**
 * Public request-provenance account list. sub2api proxies the configured
 * upstream server-side, so no token is needed (or exposed) in the browser.
 */
export async function getProvenanceAccounts(): Promise<ProvenanceAccountsPayload> {
  const { data } = await apiClient.get<ProvenanceAccountsPayload>('/public/provenance/accounts')
  return data
}
