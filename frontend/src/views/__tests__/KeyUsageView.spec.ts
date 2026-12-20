import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'

import KeyUsageView from '../KeyUsageView.vue'
import ProvenanceHub from '@/components/keyUsage/ProvenanceHub.vue'
import { routeLocationKey } from 'vue-router'

const { showInfo, showSuccess, showError, fetchPublicSettings } = vi.hoisted(() => ({
  showInfo: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  fetchPublicSettings: vi.fn(),
}))

const messages: Record<string, string> = {
  'keyUsage.title': 'API Key Usage',
  'keyUsage.subtitle': 'Usage status',
  'keyUsage.placeholder': 'sk-test',
  'keyUsage.query': 'Query',
  'keyUsage.querying': 'Querying...',
  'keyUsage.privacyNote': 'Privacy note',
  'keyUsage.dateRange': 'Date Range:',
  'keyUsage.dateRangeToday': 'Today',
  'keyUsage.dateRange7d': '7 Days',
  'keyUsage.dateRange30d': '30 Days',
  'keyUsage.dateRange90d': '90 Days',
  'keyUsage.dateRangeCustom': 'Custom',
  'keyUsage.apply': 'Apply',
  'keyUsage.used': 'Used',
  'keyUsage.detailInfo': 'Detail Information',
  'keyUsage.tokenStats': 'Token Statistics',
  'keyUsage.dailyDetail': 'Daily Detail',
  'keyUsage.date': 'Date',
  'keyUsage.requests': 'Requests',
  'keyUsage.inputTokens': 'Input Tokens',
  'keyUsage.outputTokens': 'Output Tokens',
  'keyUsage.cacheReadTokens': 'Cache Read',
  'keyUsage.cacheWriteTokens': 'Cache Write',
  'keyUsage.cost': 'Cost',
  'keyUsage.quotaMode': 'Key Quota Mode',
  'keyUsage.walletBalance': 'Wallet Balance',
  'keyUsage.totalQuota': 'Total Quota',
  'keyUsage.limit5h': '5-Hour Limit',
  'keyUsage.limitDaily': 'Daily Limit',
  'keyUsage.limit7d': '7-Day Limit',
  'keyUsage.limitWeekly': 'Weekly Limit',
  'keyUsage.limitMonthly': 'Monthly Limit',
  'keyUsage.remainingQuota': 'Remaining Quota',
  'keyUsage.usedQuota': 'Used Quota',
  'keyUsage.subscriptionType': 'Subscription Type',
  'keyUsage.billingType': 'Billing Type',
  'keyUsage.todayRequests': 'Today Requests',
  'keyUsage.todayInputTokens': 'Today Input',
  'keyUsage.todayOutputTokens': 'Today Output',
  'keyUsage.todayTokens': 'Today Tokens',
  'keyUsage.todayCacheCreation': 'Today Cache Creation',
  'keyUsage.todayCacheRead': 'Today Cache Read',
  'keyUsage.todayCost': 'Today Cost',
  'keyUsage.rpmTpm': 'RPM / TPM',
  'keyUsage.totalRequests': 'Total Requests',
  'keyUsage.totalInputTokens': 'Total Input',
  'keyUsage.totalOutputTokens': 'Total Output',
  'keyUsage.totalTokensLabel': 'Total Tokens',
  'keyUsage.totalCacheCreation': 'Total Cache Creation',
  'keyUsage.totalCacheRead': 'Total Cache Read',
  'keyUsage.totalCost': 'Total Cost',
  'keyUsage.avgDuration': 'Avg Duration',
  'keyUsage.querySuccess': 'Query successful',
  'keyUsage.queryFailed': 'Query failed',
  'keyUsage.queryFailedRetry': 'Query failed, please try again later',
  'home.viewDocs': 'Docs',
  'home.switchToLight': 'Light',
  'home.switchToDark': 'Dark',
  'home.footer.allRightsReserved': 'All rights reserved.',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
      locale: { value: 'en' },
    }),
  }
})

const appStoreState = vi.hoisted(() => ({
  cachedPublicSettings: null as Record<string, unknown> | null,
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copied: { value: false }, copyToClipboard: vi.fn() }),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    get cachedPublicSettings() {
      return appStoreState.cachedPublicSettings
    },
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

describe('KeyUsageView daily detail', () => {
  beforeEach(() => {
    showInfo.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
    fetchPublicSettings.mockReset()
    localStorage.clear()

    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => window.setTimeout(() => cb(0), 0))
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        mode: 'quota_limited',
        isValid: true,
        status: 'active',
        quota: {
          limit: 10,
          used: 1,
          remaining: 9,
          unit: 'USD',
        },
        usage: {
          today: {
            requests: 1,
            input_tokens: 10,
            output_tokens: 20,
            cache_creation_tokens: 0,
            cache_read_tokens: 0,
            total_tokens: 30,
            actual_cost: 0.01,
          },
          total: {
            requests: 12,
            input_tokens: 100,
            output_tokens: 200,
            cache_creation_tokens: 10,
            cache_read_tokens: 30,
            total_tokens: 340,
            actual_cost: 0.12,
          },
          rpm: 0,
          tpm: 0,
        },
        daily_usage: [
          {
            date: '2026-05-19',
            requests: 12,
            input_tokens: 100,
            output_tokens: 200,
            cache_read_tokens: 30,
            cache_write_tokens: 10,
            total_tokens: 340,
            cost: 0.15,
            actual_cost: 0.12,
          },
          { date: '2026-05-17', requests: 1, input_tokens: 1, output_tokens: 1, cache_read_tokens: 0, cache_write_tokens: 0, total_tokens: 2, cost: 0.01, actual_cost: 0.01 },
          { date: '2026-05-18', requests: 1, input_tokens: 1, output_tokens: 1, cache_read_tokens: 0, cache_write_tokens: 0, total_tokens: 2, cost: 0.01, actual_cost: 0.01 },
        ],
      }),
    }))
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it.each([
    { phase: 'before the first frame', elapsed: 0 },
    { phase: 'during the start delay', elapsed: 16 },
    { phase: 'during the animation', elapsed: 250 },
    { phase: 'after completion', elapsed: 1200 },
  ])('animates quota usage and stops scheduling frames on unmount $phase', async ({ elapsed }) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'performance'] })
    const requestFrame = vi.fn((cb: FrameRequestCallback) => setTimeout(() => cb(performance.now()), 16))
    vi.stubGlobal('requestAnimationFrame', requestFrame)
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })

    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    vi.advanceTimersByTime(elapsed)
    await nextTick()
    const percentage = wrapper.text().match(/(\d+)%/)?.[1]
    wrapper.unmount()

    if (elapsed === 250) {
      expect(Number(percentage)).toBeGreaterThan(0)
      expect(Number(percentage)).toBeLessThan(10)
    } else {
      expect(percentage).toBe(elapsed === 1200 ? '10' : '0')
    }
    expect(requestFrame).toHaveBeenCalled()
    requestFrame.mockClear()
    vi.advanceTimersByTime(1200)
    expect(requestFrame).not.toHaveBeenCalled()
  })

  it('renders daily usage detail rows after a successful query', async () => {
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })

    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    await nextTick()

    const fetchMock = vi.mocked(fetch)
    expect(fetchMock).toHaveBeenCalledWith(
      expect.stringContaining('/v1/usage?'),
      expect.objectContaining({
        headers: { Authorization: 'Bearer sk-test-key' },
      })
    )
    expect(String(fetchMock.mock.calls[0][0])).toContain('days=30')

    const text = wrapper.text()
    expect(text).toContain('Daily Detail')
    expect(text).toContain('Date')
    expect(text).toContain('Cache Read')
    expect(text).toContain('Cache Write')
    expect(text).toContain('2026-05-19')
    expect(text).toContain('12')
    expect(text).toContain('100')
    expect(text).toContain('200')
    expect(text).toContain('30')
    expect(text).toContain('10')
    // 费用展示标准费用（cost），不是实际扣费（actual_cost）。
    expect(text).toContain('$0.15')
    expect(text).not.toContain('$0.12')

    // 按日明细：最新日期在最上面。
    const dates = wrapper.findAll('.ku-row__title').map((el) => el.text()).filter((d) => /^\d{4}-\d{2}-\d{2}$/.test(d))
    expect(dates).toEqual(['2026-05-19', '2026-05-18', '2026-05-17'])

    wrapper.unmount()
  })

  it('queries the current local calendar date near midnight', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 6, 13, 0, 30))

    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })

    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()

    const requestUrl = String(vi.mocked(fetch).mock.calls[0][0])
    expect(requestUrl).toContain('start_date=2026-07-13')
    expect(requestUrl).toContain('end_date=2026-07-13')

    wrapper.unmount()
  })
})

describe('KeyUsageView subscription feature flag', () => {
  beforeEach(() => {
    localStorage.clear()
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => window.setTimeout(() => cb(0), 0))
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        mode: 'wallet',
        isValid: true,
        status: 'active',
        balance: 5.5,
        usage: {
          today: { requests: 0, input_tokens: 0, output_tokens: 0, cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 0, actual_cost: 0 },
          total: { requests: 0, input_tokens: 0, output_tokens: 0, cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 0, actual_cost: 0 },
          rpm: 0,
          tpm: 0,
        },
        daily_usage: [],
      }),
    }))
  })

  afterEach(() => {
    appStoreState.cachedPublicSettings = null
    vi.unstubAllGlobals()
  })

  async function mountAndQuery() {
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })
    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    await nextTick()
    return wrapper
  }

  it('hides balance, remaining quota and subscription type, and shows today cost instead', async () => {
    const wrapper = await mountAndQuery()
    const text = wrapper.text()

    expect(text).not.toContain('Subscription Type')
    expect(text).not.toContain('Billing Type')
    expect(text).not.toContain('Wallet Balance')
    expect(text).not.toContain('Remaining Quota')
    expect(text).not.toContain('$5.50')
    expect(wrapper.get('[data-testid="hero-amount"]').text()).toContain('0.00')
    wrapper.unmount()
  })

  it('shows only today in token stats and drops the footer', async () => {
    const wrapper = await mountAndQuery()
    const text = wrapper.text()

    expect(text).toContain('Today Requests')
    for (const label of ['Total Requests', 'Total Input', 'Total Output', 'Total Tokens', 'Total Cache Creation', 'Total Cache Read', 'Total Cost']) {
      expect(text).not.toContain(label)
    }
    expect(text).not.toContain('All rights reserved.')
    expect(text).not.toContain('GitHub')
    wrapper.unmount()
  })

  it('documents the usage API without exposing the entered key', async () => {
    const wrapper = await mountAndQuery()
    const docs = wrapper.get('[data-testid="usage-api-docs"]').text()

    expect(docs).toContain('/v1/usage')
    expect(docs).toContain('Authorization: Bearer')
    expect(docs).toContain('YOUR_API_KEY')
    for (const param of ['days', 'timezone']) {
      expect(docs).toContain(param)
    }
    // 页面已去掉「统计范围」，文档里也不再列出 start_date / end_date。
    expect(docs).not.toContain('start_date')
    expect(docs).not.toContain('end_date')
    expect(docs).not.toContain('sk-test-key')
    wrapper.unmount()
  })
})

describe('KeyUsageView page split', () => {
  beforeEach(() => {
    localStorage.clear()
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
  })

  const stubs = {
    RouterLink: { template: '<a><slot /></a>' },
    LocaleSwitcher: true,
    Icon: true,
    ProvenanceHub: { props: ['initialTab'], template: '<div data-testid="hub-stub">{{ initialTab }}</div>' },
  }

  it('/key-usage shows only the usage query, without pool / provenance tabs', () => {
    const wrapper = mount(KeyUsageView, { global: { stubs } })

    expect(wrapper.find('[data-testid="hub-stub"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid^="page-tab-"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="usage-api-docs"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('/query shows the account pool / request provenance hub instead of the usage query', () => {
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs,
        provide: { [routeLocationKey as symbol]: { path: '/query', query: { tab: 'provenance' } } },
      },
    })

    expect(wrapper.get('[data-testid="hub-stub"]').text()).toBe('provenance')
    expect(wrapper.find('[data-testid="usage-api-docs"]').exists()).toBe(false)
    wrapper.unmount()
  })
})

describe('ProvenanceHub', () => {
  it('shows the traceability notice and switches between the account pool and request trace', async () => {
    const wrapper = mount(ProvenanceHub, {
      global: {
        stubs: {
          ProvenanceAccounts: { template: '<div data-testid="pool-stub">pool</div>' },
          KeyRequestRecords: { props: ['apiKey'], template: '<div data-testid="records-stub">{{ apiKey }}</div>' },
        },
      },
    })

    expect(wrapper.get('[data-testid="provenance-notice"]').text()).toContain('keyUsage.hub.noticeTitle')
    expect(wrapper.find('[data-testid="pool-stub"]').exists()).toBe(true)

    await wrapper.get('[data-testid="hub-tab-provenance"]').trigger('click')
    expect(wrapper.find('[data-testid="pool-stub"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="records-api-docs"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="records-stub"]').exists()).toBe(false)

    await wrapper.get('[data-testid="trace-key-input"]').setValue('sk-trace-key')
    await wrapper.get('[data-testid="trace-query"]').trigger('click')
    expect(wrapper.get('[data-testid="records-stub"]').text()).toBe('sk-trace-key')
    expect(wrapper.get('[data-testid="records-api-docs"]').text()).not.toContain('sk-trace-key')
    wrapper.unmount()
  })
})
