import { describe, expect, it, beforeEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import KeyRequestRecords from '../KeyRequestRecords.vue'

const { fetchKeyRequestRecords } = vi.hoisted(() => ({ fetchKeyRequestRecords: vi.fn() }))
vi.mock('@/api/keyUsageRequests', () => ({ fetchKeyRequestRecords }))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}(${Object.values(params).join(',')})` : key,
    }),
  }
})

function record(id: number, status: string, extra: Record<string, unknown> = {}) {
  return {
    id,
    request_id: `client:${id}`,
    created_at: '2026-12-12T04:00:00Z',
    model: 'claude-sonnet-5-5',
    stream: true,
    input_tokens: 23,
    output_tokens: 461,
    cache_creation_tokens: 487,
    cache_read_tokens: 26181,
    total_tokens: 27152,
    actual_cost: 0.0123,
    duration_ms: 5606,
    provenance: { status, ...extra },
  }
}

function pageOf(page: number, pages: number, items: unknown[]) {
  return { items, page, page_size: 20, total: pages * 20, pages, provenance: { enabled: true, as_of: '2026-12-12T04:40:00Z' } }
}

describe('KeyRequestRecords', () => {
  beforeEach(() => {
    fetchKeyRequestRecords.mockReset()
  })

  it('shows the matched account, unmatched and pending states', async () => {
    fetchKeyRequestRecords.mockResolvedValue(pageOf(1, 1, [
      record(1, 'matched', { account_label: '账号 14640', masked_email: 'bn****@gmail.com', match_by: 'fingerprint' }),
      record(2, 'unmatched'),
      record(3, 'pending'),
    ]))
    const wrapper = mount(KeyRequestRecords, { props: { apiKey: 'sk-test', startDate: '2026-12-01', endDate: '2026-12-12', timezone: 'Asia/Shanghai' } })
    await flushPromises()

    expect(fetchKeyRequestRecords).toHaveBeenCalledWith('sk-test', expect.objectContaining({
      page: 1, pageSize: 20, startDate: '2026-12-01', endDate: '2026-12-12', timezone: 'Asia/Shanghai',
    }), expect.anything())
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('账号 14640')
    expect(rows[0].text()).toContain('bn****@gmail.com')
    expect(rows[1].text()).toContain('keyUsage.records.unmatched')
    expect(rows[2].text()).toContain('keyUsage.records.pending')
  })

  it('pages through records on the server', async () => {
    fetchKeyRequestRecords.mockImplementation(async (_key: string, q: { page: number }) => pageOf(q.page, 3, [record(q.page, 'unmatched')]))
    const wrapper = mount(KeyRequestRecords, { props: { apiKey: 'sk-test' } })
    await flushPromises()

    const next = wrapper.findAll('.rr-pager .rr-btn').find((b) => b.text() === 'keyUsage.records.next')!
    await next.trigger('click')
    await flushPromises()
    expect(fetchKeyRequestRecords).toHaveBeenLastCalledWith('sk-test', expect.objectContaining({ page: 2 }), expect.anything())
    expect(wrapper.text()).toContain('keyUsage.records.page(2,3)')

    await wrapper.find('select').setValue('50')
    await flushPromises()
    expect(fetchKeyRequestRecords).toHaveBeenLastCalledWith('sk-test', expect.objectContaining({ page: 1, pageSize: 50 }), expect.anything())
  })
})
