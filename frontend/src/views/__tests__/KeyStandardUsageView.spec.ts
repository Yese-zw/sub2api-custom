import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'

import KeyStandardUsageView from '../KeyStandardUsageView.vue'

const { showInfo, showSuccess, showError, fetchPublicSettings } = vi.hoisted(() => ({
  showInfo: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  fetchPublicSettings: vi.fn(),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}(${Object.values(params).join(',')})` : key,
      locale: { value: 'en' },
    }),
  }
})

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    cachedPublicSettings: null,
    siteName: 'Sub2API',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings,
    showInfo,
    showSuccess,
    showError,
  }),
}))

const usageResponse = {
  mode: 'quota_limited',
  isValid: true,
  status: 'active',
  quota: { limit: 50, used: 7.77, remaining: 42.23, unit: 'USD' },
  remaining: 42.23,
  usage: {
    today: { requests: 3, input_tokens: 10, output_tokens: 20, total_tokens: 30, cost: 1.5, actual_cost: 0.75 },
    total: { requests: 40, input_tokens: 100, output_tokens: 200, total_tokens: 300, cost: 12.34, actual_cost: 6.17 },
    rpm: 0,
    tpm: 0,
  },
  daily_usage: [
    { date: '2026-12-10', requests: 5, input_tokens: 1, output_tokens: 2, cache_read_tokens: 0, cache_write_tokens: 0, cost: 2.4, actual_cost: 1.2 },
  ],
  model_stats: [
    { model: 'claude-x', requests: 4, total_tokens: 30, cost: 3.25, actual_cost: 1.63, account_cost: 0.91 },
    { model: 'gpt-y', requests: 1, total_tokens: 5, cost: 0.004, actual_cost: 0.002, account_cost: 0.001 },
  ],
}

function mountView() {
  return mount(KeyStandardUsageView, {
    global: {
      stubs: {
        RouterLink: { template: '<a><slot /></a>' },
        LocaleSwitcher: true,
        Icon: true,
      },
    },
  })
}

describe('KeyStandardUsageView', () => {
  beforeEach(() => {
    showInfo.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
    localStorage.clear()
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => usageResponse }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('asks for a key before querying', async () => {
    const wrapper = mountView()
    await wrapper.find('input').trigger('keydown.enter')
    expect(showInfo).toHaveBeenCalledWith('keyUsage.enterApiKey')
    expect(fetch).not.toHaveBeenCalled()
  })

  it('shows only standard cost and never actual-charge amounts', async () => {
    const wrapper = mountView()
    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    await nextTick()

    expect(fetch).toHaveBeenCalledWith(
      expect.stringContaining('/v1/usage?'),
      expect.objectContaining({ headers: { Authorization: 'Bearer sk-test-key' } }),
    )

    expect(wrapper.get('[data-testid="summary-today"]').text()).toContain('$1.50')
    expect(wrapper.get('[data-testid="summary-total"]').text()).toContain('$12.34')
    // Range total is the sum of model_stats standard cost: 3.25 + 0.004
    expect(wrapper.get('[data-testid="summary-range"]').text()).toContain('$3.25')

    const text = wrapper.text()
    expect(text).toContain('$2.40') // daily row standard cost
    expect(text).toContain('$0.0040') // sub-cent standard cost stays visible

    // actual_cost, account_cost, quota and remaining amounts must not leak.
    for (const hidden of ['$0.75', '$6.17', '$1.20', '$1.63', '$0.91', '$7.77', '$42.23', '$50.00']) {
      expect(text).not.toContain(hidden)
    }
    expect(showSuccess).toHaveBeenCalledWith('keyUsage.querySuccess')
  })

  it('surfaces API errors', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: false,
      status: 401,
      json: async () => ({ error: { message: 'Invalid API key' } }),
    }))
    const wrapper = mountView()
    await wrapper.find('input').setValue('sk-bad')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()

    expect(showError).toHaveBeenCalledWith('Invalid API key')
    expect(wrapper.find('[data-testid="summary-total"]').exists()).toBe(false)
  })
})
