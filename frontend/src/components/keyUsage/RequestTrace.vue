<template>
  <div class="ku-shared space-y-6">
    <section class="rx-glass rx-panel rx-rise" style="--rx-i: 2">
      <header class="rx-section-head">
        <span class="rx-section-head__index">01</span>
        <h2 class="rx-section-head__title">API Key</h2>
      </header>
      <div class="ku-trace-form">
        <label class="ku-field ku-trace-form__field" :class="{ 'is-filled': apiKey !== '' }">
          <span class="ku-field__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="11" width="18" height="11" rx="2" ry="2" /><path d="M7 11V7a5 5 0 0 1 10 0v4" />
            </svg>
          </span>
          <input
            v-model="apiKey"
            :type="keyVisible ? 'text' : 'password'"
            :placeholder="t('keyUsage.placeholder')"
            autocomplete="off"
            spellcheck="false"
            class="ku-field__input"
            data-testid="trace-key-input"
            @keydown.enter="queryTrace"
          />
          <button type="button" class="ku-field__toggle" @click.prevent="keyVisible = !keyVisible">
            <svg v-if="!keyVisible" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24" />
              <line x1="1" y1="1" x2="23" y2="23" />
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" /><circle cx="12" cy="12" r="3" />
            </svg>
          </button>
          <span class="ku-field__line" aria-hidden="true"></span>
        </label>
        <button type="button" class="rx-cta ku-trace-form__cta" data-testid="trace-query" @click="queryTrace">
          <span class="rx-cta__shine" aria-hidden="true"></span>
          <span class="rx-cta__content">
            {{ t('keyUsage.query') }}
            <svg class="rx-cta__arrow" viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="M4 10h11m0 0l-4.5-4.5M15 10l-4.5 4.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
          </span>
        </button>
      </div>
      <div class="ku-trace-range">
        <span class="ku-trace-range__label">{{ t('keyUsage.dateRange').replace(/[:：]\s*$/, '') }}</span>
        <div
          class="rx-tabs ku-tabs-sm"
          role="tablist"
          :style="{ '--rx-tab-count': traceRanges.length, '--rx-tab-index': traceRangeIndex }"
        >
          <span class="rx-tabs__pill" aria-hidden="true"></span>
          <button
            v-for="range in traceRanges"
            :key="range.key"
            type="button"
            role="tab"
            :aria-selected="traceRange === range.key"
            class="rx-tabs__tab"
            :class="{ 'is-active': traceRange === range.key }"
            @click="traceRange = range.key"
          >{{ range.label }}</button>
        </div>
      </div>
      <p class="ku-privacy">{{ t('keyUsage.privacyNote') }}</p>
    </section>

    <KeyRequestRecords
      v-if="traceKey"
      :api-key="traceKey"
      :start-date="traceDates.start"
      :end-date="traceDates.end"
      :timezone="traceDates.timezone"
      section-index="02"
    />
    <div v-else class="rx-glass rx-empty rx-rise" style="--rx-i: 3">
      <span class="rx-empty__orb" aria-hidden="true"></span>
      <p>{{ t('keyUsage.trace.emptyHint') }}</p>
    </div>

    <!-- 请求记录接口说明 -->
    <section class="rx-glass rx-panel rx-rise" style="--rx-i: 15" data-testid="records-api-docs">
      <header class="rx-section-head">
        <span class="rx-section-head__index">{{ traceKey ? '03' : '02' }}</span>
        <h2 class="rx-section-head__title">{{ t('keyUsage.api.recordsTitle') }}</h2>
        <span class="rx-section-head__hint">GET</span>
      </header>
      <p class="ku-api__desc">{{ t('keyUsage.api.recordsDescription') }}</p>
      <div class="ku-api__block">
        <p class="ku-api__label">{{ t('keyUsage.api.auth') }}</p>
        <div class="ku-code ku-code--inline">
          <code>Authorization: Bearer &lt;API_KEY&gt;</code>
        </div>
        <p class="ku-api__note">{{ t('keyUsage.api.authNote') }}</p>
      </div>
      <div class="ku-api__block">
        <p class="ku-api__label">{{ t('keyUsage.api.endpoint') }}</p>
        <div class="ku-code ku-code--inline" data-testid="records-endpoint">
          <code><span class="ku-code__verb">GET</span> {{ recordsEndpoint }}</code>
          <button type="button" class="ku-code__copy" @click="copyToClipboard(recordsEndpoint)">
            {{ t('keyUsage.api.copy') }}
          </button>
        </div>
      </div>
      <div class="ku-api__block">
        <p class="ku-api__label">{{ t('keyUsage.api.params') }}</p>
        <ul class="ku-rows ku-rows--compact">
          <li v-for="param in recordsParams" :key="param.name" class="ku-row ku-row--param">
            <code class="ku-param__name">{{ param.name }}</code>
            <p class="ku-param__desc">{{ param.desc }}</p>
          </li>
        </ul>
      </div>
      <div class="ku-api__block">
        <p class="ku-api__label">{{ t('keyUsage.api.example') }}</p>
        <div class="ku-code">
          <pre><code>{{ recordsCurlExample }}</code></pre>
          <button type="button" class="ku-code__copy" @click="copyToClipboard(recordsCurlExample)">
            {{ t('keyUsage.api.copy') }}
          </button>
        </div>
      </div>
      <div class="ku-api__block">
        <p class="ku-api__label">{{ t('keyUsage.api.response') }}</p>
        <ul class="ku-rows ku-rows--compact">
          <li v-for="field in recordsFields" :key="field.name" class="ku-row ku-row--param">
            <code class="ku-param__name">{{ field.name }}</code>
            <p class="ku-param__desc">{{ field.desc }}</p>
          </li>
        </ul>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { buildGatewayUrl } from '@/api/client'
import { formatDateLocalInput } from '@/utils/format'
import { useClipboard } from '@/composables/useClipboard'
import KeyRequestRecords from './KeyRequestRecords.vue'
import './key-usage-shared.css'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const apiKey = ref('')
const keyVisible = ref(false)

type TraceRange = 'all' | 'today' | '7d' | '30d'

// 点「查询」后才把 Key 交给请求记录列表。
const traceKey = ref('')
const traceRange = ref<TraceRange>('all')
const traceRanges = computed(() => [
  { key: 'all' as const, label: t('keyUsage.trace.rangeAll') },
  { key: 'today' as const, label: t('keyUsage.dateRangeToday') },
  { key: '7d' as const, label: t('keyUsage.dateRange7d') },
  { key: '30d' as const, label: t('keyUsage.dateRange30d') },
])
const traceRangeIndex = computed(() => Math.max(0, traceRanges.value.findIndex((r) => r.key === traceRange.value)))
const traceDates = computed(() => {
  const timezone = getBrowserTimezone()
  if (traceRange.value === 'all') return { timezone }
  const now = new Date()
  const days = traceRange.value === 'today' ? 0 : traceRange.value === '7d' ? 7 : 30
  return {
    start: formatDateLocalInput(new Date(now.getTime() - days * 86400000)),
    end: formatDateLocalInput(now),
    timezone,
  }
})

function queryTrace() {
  const key = apiKey.value.trim()
  if (!key) {
    appStore.showInfo(t('keyUsage.enterApiKey'))
    return
  }
  traceKey.value = key
}

// ==================== API Docs ====================

// 优先使用后台配置的对外 API 地址，否则回落到网关地址。
const recordsEndpoint = computed(() => {
  const base = String(appStore.cachedPublicSettings?.api_base_url || '').trim().replace(/\/+$/, '').replace(/\/v1$/, '')
  return base ? `${base}/v1/usage/requests` : buildGatewayUrl('/v1/usage/requests')
})

const recordsParams = computed(() => [
  { name: 'page', desc: t('keyUsage.api.paramPage') },
  { name: 'page_size', desc: t('keyUsage.api.paramPageSize') },
  { name: 'start_date / end_date', desc: t('keyUsage.api.paramRecordsRange') },
  { name: 'timezone', desc: t('keyUsage.api.paramRecordsTimezone') },
])

const recordsFields = computed(() => [
  { name: 'items[]', desc: t('keyUsage.api.fieldRecordItems') },
  { name: 'items[].provenance', desc: t('keyUsage.api.fieldRecordProvenance') },
  { name: 'total / pages', desc: t('keyUsage.api.fieldRecordPaging') },
  { name: 'provenance.as_of', desc: t('keyUsage.api.fieldRecordAsOf') },
])

const recordsCurlExample = computed(() => {
  const query = new URLSearchParams({ page: '1', page_size: '50', timezone: getBrowserTimezone() })
  return `curl -s "${recordsEndpoint.value}?${query.toString()}" \\\n  -H "Authorization: Bearer YOUR_API_KEY"`
})

function getBrowserTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}
</script>
