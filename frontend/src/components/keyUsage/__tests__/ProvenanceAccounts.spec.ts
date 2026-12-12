import { describe, expect, it, beforeEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import ProvenanceAccounts from '../ProvenanceAccounts.vue'

const { getProvenanceAccounts } = vi.hoisted(() => ({ getProvenanceAccounts: vi.fn() }))

vi.mock('@/api/provenance', () => ({ getProvenanceAccounts }))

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

function account(n: number, state: string, extra: Record<string, unknown> = {}) {
  return {
    id: `hash-${n}`,
    label: `账号 ${n}`,
    maskedEmail: `u${n}****@gmail.com`,
    state,
    createdAt: '2026-12-12T03:40:25Z',
    sampledAt: '2026-12-12T03:52:44Z',
    platform: 'Anthropic',
    type: 'OAuth',
    plan: 'Claude Ultra',
    schedulable: null,
    quotas: [],
    ...extra,
  }
}

const accounts = [
  account(100, '受限'),
  account(205, '正常', { quotas: [{ label: '5h', percent: 23.4, resetAt: '2099-01-01T00:00:00Z' }, { label: 'F', percent: 1, resetAt: '2099-01-01T00:00:00Z' }] }),
  account(300, '限额'),
  account(150, '正常', { schedulable: false }),
]

describe('ProvenanceAccounts', () => {
  beforeEach(() => {
    getProvenanceAccounts.mockReset()
    getProvenanceAccounts.mockResolvedValue({ accounts, mode: '本地缓存', fetched_at: '2026-12-12T04:00:00Z', stale: false })
  })

  it('sorts normal accounts first, then by account ID descending', async () => {
    const wrapper = mount(ProvenanceAccounts)
    await flushPromises()

    const ids = wrapper.findAll('tbody .pv-id').map((td) => td.text())
    expect(ids).toEqual(['#205', '#150', '#300', '#100'])
    expect(wrapper.text()).toContain('keyUsage.provenance.total(4)')
  })

  it('renders usage windows, platform badges and the read-only scheduling switch', async () => {
    const wrapper = mount(ProvenanceAccounts)
    await flushPromises()

    const firstRow = wrapper.findAll('tbody tr')[0]
    expect(firstRow.text()).toContain('账号 205')
    expect(firstRow.text()).toContain('Anthropic')
    expect(firstRow.text()).toContain('Claude Ultra')
    expect(firstRow.text()).toContain('5h')
    expect(firstRow.text()).toContain('23%')
    // schedulable: null is shown as on (matches the upstream panel), false as off.
    const switches = wrapper.findAll('tbody .pv-switch')
    expect(switches[0].attributes('aria-checked')).toBe('true')
    expect(switches[1].attributes('aria-checked')).toBe('false')
  })

  it('filters by state chip and by search text', async () => {
    const wrapper = mount(ProvenanceAccounts)
    await flushPromises()

    const restrictedChip = wrapper.findAll('.pv-chip').find((c) => c.text().includes('keyUsage.provenance.states.restricted'))
    expect(restrictedChip).toBeTruthy()
    await restrictedChip!.trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.find('tbody').text()).toContain('账号 100')

    await wrapper.findAll('.pv-chip')[0].trigger('click')
    await wrapper.find('.pv-search input').setValue('300')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.find('tbody').text()).toContain('账号 300')
  })

  it('shows a not-configured message when the backend returns 503', async () => {
    getProvenanceAccounts.mockRejectedValue({ status: 503, message: 'request provenance is not configured' })
    const wrapper = mount(ProvenanceAccounts)
    await flushPromises()

    expect(wrapper.text()).toContain('keyUsage.provenance.notConfigured')
    expect(wrapper.find('table').exists()).toBe(false)
  })
})
