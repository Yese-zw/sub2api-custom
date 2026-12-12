<template>
  <section class="rx-glass rr-panel rx-rise" style="--rx-i: 14" data-testid="request-records">
    <header class="rr-head">
      <div class="rr-head__title">
        <span class="rx-section-head__index">{{ sectionIndex }}</span>
        <h2 class="rx-section-head__title">{{ t('keyUsage.records.title') }}</h2>
        <span class="rr-head__count">{{ t('keyUsage.records.total', { count: total }) }}</span>
      </div>
      <div class="rr-head__tools">
        <span v-if="asOfText" class="rr-head__hint">{{ t('keyUsage.records.syncedTo', { time: asOfText }) }}</span>
        <select v-model.number="pageSize" class="rr-select" :aria-label="t('keyUsage.records.pageSize')">
          <option v-for="n in PAGE_SIZES" :key="n" :value="n">{{ t('keyUsage.records.perPage', { n }) }}</option>
        </select>
        <button type="button" class="rr-icon-btn" :disabled="loading" :title="t('keyUsage.records.refresh')" @click="load">
          <svg :class="{ 'animate-spin': loading }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <polyline points="23 4 23 10 17 10" /><polyline points="1 20 1 14 7 14" /><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15" />
          </svg>
        </button>
      </div>
    </header>

    <div v-if="loading && !data" class="rr-skeleton" aria-busy="true">
      <span v-for="n in 5" :key="n" class="rr-skeleton__row"></span>
    </div>

    <div v-else-if="errorMessage && !data" class="rr-empty">
      <p>{{ errorMessage }}</p>
      <button type="button" class="rr-btn" @click="load">{{ t('keyUsage.records.refresh') }}</button>
    </div>

    <div v-else-if="!data || data.items.length === 0" class="rr-empty">
      <p>{{ t('keyUsage.records.empty') }}</p>
    </div>

    <div v-else class="rr-table-wrap" :class="{ 'is-refreshing': loading }">
      <table class="rr-table">
        <thead>
          <tr>
            <th>{{ t('keyUsage.records.time') }}</th>
            <th>{{ t('keyUsage.records.model') }}</th>
            <th class="is-num">{{ t('keyUsage.records.input') }}</th>
            <th class="is-num">{{ t('keyUsage.records.output') }}</th>
            <th class="is-num">{{ t('keyUsage.records.cacheWrite') }}</th>
            <th class="is-num">{{ t('keyUsage.records.cacheRead') }}</th>
            <th class="is-num">{{ t('keyUsage.records.cost') }}</th>
            <th class="is-num">{{ t('keyUsage.records.duration') }}</th>
            <th>{{ t('keyUsage.records.account') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in data.items" :key="row.id">
            <td class="rr-time">{{ formatDateTime(row.created_at) }}</td>
            <td class="rr-model" :title="row.model">{{ row.model || '-' }}</td>
            <td class="is-num">{{ fmt(row.input_tokens) }}</td>
            <td class="is-num">{{ fmt(row.output_tokens) }}</td>
            <td class="is-num">{{ fmt(row.cache_creation_tokens) }}</td>
            <td class="is-num">{{ fmt(row.cache_read_tokens) }}</td>
            <td class="is-num rr-cost">${{ (row.actual_cost || 0).toFixed(4) }}</td>
            <td class="is-num">{{ row.duration_ms != null ? `${(row.duration_ms / 1000).toFixed(1)}s` : '-' }}</td>
            <td>
              <template v-if="row.provenance?.status === 'matched'">
                <p v-if="row.provenance.account_label" class="rr-account">{{ row.provenance.account_label }}</p>
                <span v-else class="rr-tag tone-muted">{{ t('keyUsage.records.unknownAccount') }}</span>
                <p class="rr-email" :title="row.provenance.masked_email">{{ row.provenance.masked_email || '' }}</p>
              </template>
              <span v-else-if="row.provenance?.status === 'unmatched'" class="rr-tag tone-bad">{{ t('keyUsage.records.unmatched') }}</span>
              <span v-else-if="row.provenance?.status === 'pending'" class="rr-tag tone-warn">{{ t('keyUsage.records.pending') }}</span>
              <span v-else class="rr-muted">—</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <footer v-if="data && data.total > 0" class="rr-foot">
      <span class="rr-foot__meta">{{ t('keyUsage.records.page', { page, pages: pageCount }) }}</span>
      <div class="rr-pager">
        <button type="button" class="rr-btn" :disabled="page <= 1 || loading" @click="goTo(1)">«</button>
        <button type="button" class="rr-btn" :disabled="page <= 1 || loading" @click="goTo(page - 1)">{{ t('keyUsage.records.prev') }}</button>
        <button type="button" class="rr-btn" :disabled="page >= pageCount || loading" @click="goTo(page + 1)">{{ t('keyUsage.records.next') }}</button>
        <button type="button" class="rr-btn" :disabled="page >= pageCount || loading" @click="goTo(pageCount)">»</button>
      </div>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchKeyRequestRecords, type KeyRequestRecordsPage } from '@/api/keyUsageRequests'

const PAGE_SIZES = [20, 50, 100]

const props = defineProps<{
  apiKey: string
  startDate?: string
  endDate?: string
  timezone?: string
  sectionIndex?: string
}>()

const { t } = useI18n()

const data = ref<KeyRequestRecordsPage | null>(null)
const loading = ref(false)
const errorMessage = ref('')
const page = ref(1)
const pageSize = ref(20)
let controller: AbortController | null = null

const total = computed(() => data.value?.total ?? 0)
const pageCount = computed(() => Math.max(1, data.value?.pages || Math.ceil(total.value / pageSize.value) || 1))
const asOfText = computed(() => (data.value?.provenance?.as_of ? formatDateTime(data.value.provenance.as_of) : ''))

async function load() {
  if (!props.apiKey) return
  controller?.abort()
  const current = new AbortController()
  controller = current
  loading.value = true
  errorMessage.value = ''
  try {
    data.value = await fetchKeyRequestRecords(props.apiKey, {
      page: page.value,
      pageSize: pageSize.value,
      startDate: props.startDate,
      endDate: props.endDate,
      timezone: props.timezone,
    }, current.signal)
  } catch (err) {
    if ((err as Error)?.name === 'AbortError') return
    errorMessage.value = (err as Error)?.message || t('keyUsage.records.loadFailed')
  } finally {
    if (controller === current) loading.value = false
  }
}

function goTo(target: number) {
  page.value = Math.min(Math.max(1, target), pageCount.value)
}

watch(() => [props.apiKey, props.startDate, props.endDate, props.timezone, pageSize.value], () => {
  if (page.value !== 1) {
    page.value = 1 // the page watcher reloads
  } else {
    load()
  }
}, { immediate: true })

watch(page, () => load())

onUnmounted(() => controller?.abort())

function fmt(v: number | null | undefined): string {
  return v == null ? '-' : v.toLocaleString()
}

function formatDateTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}/${p(d.getMonth() + 1)}/${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}
</script>

<style scoped>
.rr-panel { overflow: hidden; }
.rr-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem 1rem;
  padding: 1.1rem 1.4rem;
  border-bottom: 1px solid var(--rx-line);
}
.rr-head__title {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}
.rr-head__count {
  padding: 0 0.5rem;
  border-radius: 9999px;
  font-size: 0.72rem;
  font-weight: 700;
  line-height: 1.5rem;
  color: var(--rx-muted);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line-soft);
  font-variant-numeric: tabular-nums;
}
.rr-head__tools {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
.rr-head__hint {
  font-size: 0.75rem;
  color: var(--rx-faint);
}
.rr-select {
  height: 2.3rem;
  padding: 0 2rem 0 0.8rem;
  border-radius: var(--rx-radius-sm);
  font-size: 0.8rem;
  color: var(--rx-ink-2);
  background-color: var(--rx-surface-2);
  border: 1px solid var(--rx-line);
}
.rr-icon-btn {
  display: grid;
  place-items: center;
  width: 2.3rem;
  height: 2.3rem;
  border-radius: var(--rx-radius-sm);
  color: var(--rx-muted);
  border: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
}
.rr-icon-btn:hover:not(:disabled) { color: var(--rx-ink); border-color: var(--rx-line-strong); }
.rr-icon-btn svg { width: 1.05rem; height: 1.05rem; }

.rr-table-wrap { overflow-x: auto; transition: opacity 0.3s ease; }
.rr-table-wrap.is-refreshing { opacity: 0.55; }
.rr-table {
  width: 100%;
  min-width: 960px;
  border-collapse: collapse;
}
.rr-table th {
  padding: 0.75rem 0.7rem;
  text-align: left;
  white-space: nowrap;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--rx-faint);
  border-bottom: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
}
.rr-table td {
  padding: 0.8rem 0.7rem;
  vertical-align: middle;
  font-size: 0.82rem;
  color: var(--rx-ink-2);
  border-bottom: 1px solid var(--rx-line-soft);
  font-variant-numeric: tabular-nums;
}
.rr-table th:first-child,
.rr-table td:first-child { padding-left: 1.4rem; }
.rr-table th:last-child,
.rr-table td:last-child { padding-right: 1.4rem; }
.rr-table tbody tr:last-child td { border-bottom: 0; }
.rr-table tbody tr:hover td { background: var(--rx-surface-hover); }
.rr-table .is-num { text-align: right; white-space: nowrap; }
.rr-time { white-space: nowrap; color: var(--rx-muted); }
.rr-model {
  max-width: 12rem;
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.78rem;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--rx-ink);
}
.rr-cost { font-weight: 700; color: var(--rx-ink); }
.rr-account {
  font-size: 0.85rem;
  font-weight: 650;
  white-space: nowrap;
  color: var(--rx-ink);
}
.rr-email {
  max-width: 10rem;
  overflow: hidden;
  margin-top: 0.1rem;
  font-size: 0.72rem;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--rx-faint);
}
.rr-tag {
  display: inline-block;
  padding: 0.15rem 0.55rem;
  border-radius: 6px;
  font-size: 0.75rem;
  font-weight: 700;
  white-space: nowrap;
}
.rr-tag.tone-bad { color: #be123c; background: rgba(244, 63, 94, 0.12); }
.rr-tag.tone-warn { color: #b45309; background: rgba(245, 158, 11, 0.15); }
.rr-tag.tone-muted { color: var(--rx-muted); background: var(--rx-surface-2); }
.rr-muted { color: var(--rx-faint); }

.rr-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.9rem 1.4rem;
  border-top: 1px solid var(--rx-line);
}
.rr-foot__meta {
  font-size: 0.8rem;
  color: var(--rx-muted);
  font-variant-numeric: tabular-nums;
}
.rr-pager { display: flex; gap: 0.4rem; }
.rr-btn {
  padding: 0.4rem 0.85rem;
  border-radius: 9999px;
  font-size: 0.8rem;
  font-weight: 650;
  color: var(--rx-ink-2);
  border: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
}
.rr-btn:hover:not(:disabled) { color: var(--rx-ink); border-color: var(--rx-line-strong); }
.rr-btn:disabled { opacity: 0.45; cursor: not-allowed; }

.rr-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.75rem;
  padding: 3rem 1.5rem;
  text-align: center;
  font-size: 0.88rem;
  color: var(--rx-muted);
}
.rr-skeleton {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 1.2rem 1.4rem;
}
.rr-skeleton__row {
  display: block;
  height: 2.6rem;
  border-radius: var(--rx-radius-sm);
  background: var(--rx-surface-2);
  animation: rr-pulse 1.4s ease-in-out infinite;
}
@keyframes rr-pulse {
  50% { opacity: 0.5; }
}
</style>

<style>
html.dark .rx-stage .rr-tag.tone-bad { color: #fda4af; background: rgba(244, 63, 94, 0.16); }
html.dark .rx-stage .rr-tag.tone-warn { color: #fcd34d; background: rgba(245, 158, 11, 0.16); }
</style>
