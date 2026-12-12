<template>
  <div class="space-y-6">
    <!-- 工具栏：状态筛选 + 搜索 + 刷新（同订单页 rx-orders-toolbar） -->
    <div class="rx-glass pv-toolbar rx-rise" style="--rx-i: 2">
      <div class="pv-chips" role="tablist">
        <button
          v-for="chip in stateChips"
          :key="chip.key"
          type="button"
          role="tab"
          class="pv-chip"
          :class="{ 'is-active': stateFilter === chip.key }"
          :aria-selected="stateFilter === chip.key"
          @click="setStateFilter(chip.key)"
        >
          <span v-if="chip.tone" class="pv-dot" :class="`tone-${chip.tone}`" aria-hidden="true"></span>
          {{ chip.label }}
          <span class="pv-chip__count">{{ chip.count }}</span>
        </button>
      </div>
      <label class="pv-search">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="11" cy="11" r="8" /><line x1="21" y1="21" x2="16.65" y2="16.65" />
        </svg>
        <input v-model.trim="search" type="search" :placeholder="t('keyUsage.provenance.search')" />
      </label>
      <button
        type="button"
        class="pv-icon-btn"
        :disabled="loading"
        :title="t('keyUsage.provenance.refresh')"
        @click="load"
      >
        <svg :class="{ 'animate-spin': loading }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <polyline points="23 4 23 10 17 10" /><polyline points="1 20 1 14 7 14" /><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15" />
        </svg>
      </button>
    </div>

    <p v-if="payload?.stale" class="pv-stale">{{ t('keyUsage.provenance.stale') }}</p>

    <!-- 账号列表 -->
    <section class="rx-glass pv-panel rx-rise" style="--rx-i: 3">
      <header class="pv-head">
        <span class="pv-head__title">
          {{ t('keyUsage.provenance.title') }} · {{ t('keyUsage.provenance.total', { count: filtered.length }) }}
        </span>
        <span class="pv-head__hint">
          <template v-if="sortKey === 'default'">{{ t('keyUsage.provenance.defaultSort') }}</template>
          <button v-else type="button" class="pv-link" @click="resetSort">{{ t('keyUsage.provenance.defaultSort') }}</button>
        </span>
      </header>

      <div v-if="loading && !payload" class="pv-skeleton" aria-busy="true">
        <span v-for="n in 6" :key="n" class="pv-skeleton__row"></span>
      </div>

      <div v-else-if="errorMessage && !payload" class="pv-empty">
        <span class="pv-empty__orb" aria-hidden="true"></span>
        <p>{{ errorMessage }}</p>
        <button type="button" class="pv-retry" @click="load">{{ t('keyUsage.provenance.refresh') }}</button>
      </div>

      <div v-else-if="filtered.length === 0" class="pv-empty">
        <span class="pv-empty__orb" aria-hidden="true"></span>
        <p>{{ t('keyUsage.provenance.empty') }}</p>
      </div>

      <div v-else class="pv-table-wrap" :class="{ 'is-refreshing': loading }">
        <table class="pv-table" data-testid="provenance-table">
          <thead>
            <tr>
              <th class="pv-th--name">
                <button type="button" class="pv-sort" @click="toggleSort('name')">
                  {{ t('keyUsage.provenance.name') }}<span class="pv-sort__icon" :class="sortIconClass('name')" aria-hidden="true"></span>
                </button>
              </th>
              <th>
                <button type="button" class="pv-sort" @click="toggleSort('id')">
                  {{ t('keyUsage.provenance.accountId') }}<span class="pv-sort__icon" :class="sortIconClass('id')" aria-hidden="true"></span>
                </button>
              </th>
              <th>{{ t('keyUsage.provenance.platformType') }}</th>
              <th>
                <button type="button" class="pv-sort" @click="toggleSort('state')">
                  {{ t('keyUsage.provenance.status') }}<span class="pv-sort__icon" :class="sortIconClass('state')" aria-hidden="true"></span>
                </button>
              </th>
              <th>{{ t('keyUsage.provenance.schedule') }}</th>
              <th>{{ t('keyUsage.provenance.usageWindows') }}</th>
              <th>
                <button type="button" class="pv-sort" @click="toggleSort('created')">
                  {{ t('keyUsage.provenance.createdAt') }}<span class="pv-sort__icon" :class="sortIconClass('created')" aria-hidden="true"></span>
                </button>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in pageRows" :key="row.id">
              <td>
                <p class="pv-name">{{ row.label || '-' }}</p>
                <p class="pv-email" :title="row.maskedEmail">{{ row.maskedEmail || '' }}</p>
              </td>
              <td class="pv-id">{{ row.number != null ? `#${row.number}` : row.id.slice(0, 8) }}</td>
              <td>
                <div class="pv-badges">
                  <span v-if="row.platform" class="pv-badge">
                    <svg v-if="row.platform.toLowerCase() === 'anthropic'" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 2l1.6 6.1L19.8 5l-3.1 6.2L22 12l-5.3 1.8 3.1 6.2-6.2-3.1L12 22l-1.6-5.1-6.2 3.1 3.1-6.2L2 12l5.3-1.8L4.2 5l6.2 3.1L12 2z" /></svg>
                    {{ row.platform }}
                  </span>
                  <span v-if="row.type" class="pv-badge">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="7.5" cy="15.5" r="4.5" /><path d="M10.7 12.3L21 2M16 7l3 3M19 4l2 2" /></svg>
                    {{ row.type }}
                  </span>
                  <span v-if="row.plan" class="pv-badge">{{ row.plan }}</span>
                </div>
              </td>
              <td>
                <span class="pv-state">
                  <span class="pv-dot" :class="`tone-${stateTone(row.state)}`" aria-hidden="true"></span>
                  {{ stateLabel(row.state) }}
                </span>
              </td>
              <td>
                <span
                  class="pv-switch"
                  :class="{ 'is-on': row.schedulable !== false }"
                  role="switch"
                  :aria-checked="row.schedulable !== false"
                  aria-readonly="true"
                  :title="row.schedulable !== false ? t('keyUsage.provenance.scheduleOn') : t('keyUsage.provenance.scheduleOff')"
                ><span class="pv-switch__knob"></span></span>
              </td>
              <td>
                <ul v-if="row.quotas.length > 0" class="pv-quotas">
                  <li v-for="q in row.quotas" :key="q.label" class="pv-quota">
                    <span class="pv-quota__chip" :class="quotaChipClass(q.label)">{{ q.label }}</span>
                    <span class="pv-quota__bar"><span :class="barToneClass(q.percent)" :style="{ width: `${clampPct(q.percent)}%` }"></span></span>
                    <span class="pv-quota__pct">{{ Math.round(q.percent) }}%</span>
                    <span class="pv-quota__reset">{{ formatCountdown(q.resetAt) }}</span>
                  </li>
                </ul>
                <span v-else class="pv-muted">—</span>
              </td>
              <td class="pv-time">{{ formatDateTime(row.createdAt) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <footer v-if="filtered.length > 0" class="pv-foot">
        <span class="pv-foot__meta">
          <template v-if="payload?.accounts[0]?.sampledAt">{{ t('keyUsage.provenance.sampledAt', { time: formatDateTime(payload.accounts[0].sampledAt) }) }}</template>
        </span>
        <div v-if="pageCount > 1" class="pv-pager">
          <button type="button" class="pv-pager__btn" :disabled="page <= 1" @click="page--">{{ t('keyUsage.provenance.prev') }}</button>
          <span class="pv-pager__info">{{ t('keyUsage.provenance.page', { page, pages: pageCount }) }}</span>
          <button type="button" class="pv-pager__btn" :disabled="page >= pageCount" @click="page++">{{ t('keyUsage.provenance.next') }}</button>
        </div>
      </footer>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getProvenanceAccounts, type ProvenanceAccount, type ProvenanceAccountsPayload } from '@/api/provenance'

const PAGE_SIZE = 50

const { t } = useI18n()

const payload = ref<ProvenanceAccountsPayload | null>(null)
const loading = ref(false)
const errorMessage = ref('')
const search = ref('')
const stateFilter = ref<string>('all')
const page = ref(1)
const now = ref(Date.now())
let clock: ReturnType<typeof setInterval> | null = null

type SortKey = 'default' | 'name' | 'id' | 'state' | 'created'
const sortKey = ref<SortKey>('default')
const sortDir = ref<'asc' | 'desc'>('desc')

interface Row extends ProvenanceAccount {
  number: number | null
}

// ==================== States ====================

const STATE_KEYS: Record<string, string> = { 正常: 'normal', 限额: 'limited', 受限: 'restricted' }
const STATE_RANK: Record<string, number> = { 正常: 0, 限额: 1, 受限: 2 }

function stateTone(state: string): string {
  if (state === '正常') return 'ok'
  if (state === '限额') return 'warn'
  if (state === '受限') return 'bad'
  return 'muted'
}

function stateLabel(state: string): string {
  const key = STATE_KEYS[state]
  return key ? t(`keyUsage.provenance.states.${key}`) : state || '-'
}

// ==================== Data ====================

const rows = computed<Row[]>(() =>
  (payload.value?.accounts || []).map((a) => {
    // 账号 ID 取名称里的编号（如「账号 14655」→ 14655），上游 id 是哈希。
    const m = /(\d+)\s*$/.exec(a.label || '')
    return { ...a, quotas: Array.isArray(a.quotas) ? a.quotas : [], number: m ? Number(m[1]) : null }
  }),
)

const stateChips = computed(() => {
  const counts = new Map<string, number>()
  for (const r of rows.value) counts.set(r.state, (counts.get(r.state) || 0) + 1)
  const states = [...counts.keys()].sort((a, b) => (STATE_RANK[a] ?? 9) - (STATE_RANK[b] ?? 9))
  return [
    { key: 'all', label: t('keyUsage.provenance.all'), count: rows.value.length, tone: '' },
    ...states.map((s) => ({ key: s, label: stateLabel(s), count: counts.get(s) || 0, tone: stateTone(s) })),
  ]
})

const filtered = computed<Row[]>(() => {
  const q = search.value.toLowerCase()
  const list = rows.value.filter((r) => {
    if (stateFilter.value !== 'all' && r.state !== stateFilter.value) return false
    if (!q) return true
    return (r.label || '').toLowerCase().includes(q) || (r.maskedEmail || '').toLowerCase().includes(q) || String(r.number ?? '').includes(q)
  })
  const byId = (a: Row, b: Row) => (a.number ?? -1) - (b.number ?? -1)
  const time = (v?: string) => (v ? Date.parse(v) || 0 : 0)
  const dir = sortDir.value === 'asc' ? 1 : -1
  const cmp: Record<SortKey, (a: Row, b: Row) => number> = {
    // 默认：正常优先，同状态按账号 ID 倒序。
    default: (a, b) => (STATE_RANK[a.state] ?? 9) - (STATE_RANK[b.state] ?? 9) || -byId(a, b),
    name: (a, b) => dir * (a.label || '').localeCompare(b.label || '', undefined, { numeric: true }),
    id: (a, b) => dir * byId(a, b),
    state: (a, b) => dir * ((STATE_RANK[a.state] ?? 9) - (STATE_RANK[b.state] ?? 9)) || -byId(a, b),
    created: (a, b) => dir * (time(a.createdAt) - time(b.createdAt)) || -byId(a, b),
  }
  return [...list].sort(cmp[sortKey.value])
})

const pageCount = computed(() => Math.max(1, Math.ceil(filtered.value.length / PAGE_SIZE)))
const pageRows = computed(() => filtered.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))

watch([search, stateFilter, sortKey, sortDir], () => {
  page.value = 1
})
watch(pageCount, (n) => {
  if (page.value > n) page.value = n
})

function setStateFilter(key: string) {
  stateFilter.value = key
}

function toggleSort(key: Exclude<SortKey, 'default'>) {
  if (sortKey.value === key) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortDir.value = 'desc'
  }
}

function resetSort() {
  sortKey.value = 'default'
  sortDir.value = 'desc'
}

function sortIconClass(key: SortKey): string {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? 'is-asc' : 'is-desc'
}

// ==================== Formatting ====================

function clampPct(v: number): number {
  return Math.max(0, Math.min(100, Number(v) || 0))
}

function quotaChipClass(label: string): string {
  return label.toUpperCase() === 'F' ? 'tone-warn' : 'tone-ok'
}

function barToneClass(v: number): string {
  if (v >= 90) return 'tone-bad'
  if (v >= 70) return 'tone-warn'
  return 'tone-ok'
}

function formatCountdown(resetAt?: string): string {
  if (!resetAt) return ''
  const diff = Date.parse(resetAt) - now.value
  if (!Number.isFinite(diff)) return ''
  if (diff <= 0) return t('keyUsage.resetNow')
  const days = Math.floor(diff / 86400000)
  const hours = Math.floor((diff % 86400000) / 3600000)
  const mins = Math.floor((diff % 3600000) / 60000)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  return `${mins}m`
}

function formatDateTime(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}/${p(d.getMonth() + 1)}/${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

// ==================== Load ====================

async function load() {
  if (loading.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    payload.value = await getProvenanceAccounts()
    now.value = Date.now()
  } catch (err) {
    const status = (err as { status?: number })?.status
    errorMessage.value = status === 503 ? t('keyUsage.provenance.notConfigured') : t('keyUsage.provenance.loadFailed')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  clock = setInterval(() => { now.value = Date.now() }, 60000)
})

onUnmounted(() => {
  if (clock) clearInterval(clock)
})
</script>

<style scoped>
/* ---------- 工具栏 ---------- */
.pv-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  padding: 0.7rem 0.75rem 0.7rem 1rem;
}
.pv-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}
.pv-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.4rem 0.8rem;
  border-radius: 9999px;
  font-size: 0.8rem;
  font-weight: 650;
  color: var(--rx-muted);
  border: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
  transition: color 0.2s ease, background 0.2s ease, border-color 0.2s ease;
}
.pv-chip:hover { color: var(--rx-ink); border-color: var(--rx-line-strong); }
.pv-chip.is-active {
  color: var(--rx-on-accent);
  background: var(--rx-accent);
  border-color: var(--rx-accent);
}
.pv-chip__count {
  font-size: 0.7rem;
  font-weight: 700;
  opacity: 0.75;
  font-variant-numeric: tabular-nums;
}
.pv-search {
  display: flex;
  flex: 1 1 14rem;
  align-items: center;
  gap: 0.5rem;
  min-width: 12rem;
  margin-left: auto;
  padding: 0.45rem 0.85rem;
  border-radius: 9999px;
  color: var(--rx-faint);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line);
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}
.pv-search:focus-within {
  border-color: var(--rx-line-strong);
  box-shadow: 0 0 0 3px var(--rx-accent-soft);
}
.pv-search svg { width: 1rem; height: 1rem; flex-shrink: 0; }
.pv-search input {
  width: 100%;
  min-width: 0;
  border: 0;
  padding: 0;
  background: transparent;
  font-size: 0.85rem;
  color: var(--rx-ink);
  outline: none;
  box-shadow: none;
}
.pv-search input::placeholder { color: var(--rx-faint); }
.pv-icon-btn {
  display: grid;
  place-items: center;
  width: 2.3rem;
  height: 2.3rem;
  border-radius: var(--rx-radius-sm);
  color: var(--rx-muted);
  border: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
  transition: color 0.2s ease, border-color 0.2s ease;
}
.pv-icon-btn:hover:not(:disabled) { color: var(--rx-ink); border-color: var(--rx-line-strong); }
.pv-icon-btn:disabled { opacity: 0.6; }
.pv-icon-btn svg { width: 1.05rem; height: 1.05rem; }
.pv-stale {
  padding: 0.7rem 1rem;
  border-radius: var(--rx-radius-md);
  font-size: 0.8rem;
  color: var(--rx-tint-ink);
  background: var(--rx-tint);
  border: 1px solid var(--rx-line-soft);
}

/* ---------- 面板 ---------- */
.pv-panel { overflow: hidden; }
.pv-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem 1rem;
  padding: 1rem 1.4rem;
  border-bottom: 1px solid var(--rx-line);
  background: var(--rx-tint);
}
.pv-head__title {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--rx-tint-ink);
}
.pv-head__hint {
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--rx-tint-ink);
}
.pv-link {
  text-decoration: underline;
  text-underline-offset: 3px;
}

/* ---------- 表格 ---------- */
.pv-table-wrap { overflow-x: auto; transition: opacity 0.3s ease; }
.pv-table-wrap.is-refreshing { opacity: 0.55; }
.pv-table {
  width: 100%;
  min-width: 980px;
  border-collapse: collapse;
}
.pv-table th:first-child,
.pv-table td:first-child { padding-left: 1.4rem; }
.pv-table th:last-child,
.pv-table td:last-child { padding-right: 1rem; }
.pv-table th {
  padding: 0.8rem 0.7rem;
  text-align: left;
  white-space: nowrap;
  border-bottom: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
}
.pv-table td {
  padding: 0.9rem 0.7rem;
  vertical-align: middle;
  border-bottom: 1px solid var(--rx-line-soft);
}
.pv-table tbody tr:last-child td { border-bottom: 0; }
.pv-sort {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font: inherit;
  letter-spacing: inherit;
  text-transform: inherit;
  color: inherit;
}
.pv-sort:hover { color: var(--rx-ink); }
.pv-sort__icon {
  position: relative;
  width: 0.5rem;
  height: 0.75rem;
  opacity: 0.45;
}
.pv-sort__icon::before,
.pv-sort__icon::after {
  content: '';
  position: absolute;
  left: 0;
  border-left: 4px solid transparent;
  border-right: 4px solid transparent;
}
.pv-sort__icon::before { top: 0; border-bottom: 4px solid currentColor; }
.pv-sort__icon::after { bottom: 0; border-top: 4px solid currentColor; }
.pv-sort__icon.is-asc,
.pv-sort__icon.is-desc { opacity: 1; color: var(--rx-accent); }
.pv-sort__icon.is-asc::after,
.pv-sort__icon.is-desc::before { opacity: 0.25; }

.pv-name {
  font-size: 0.9rem;
  font-weight: 650;
  color: var(--rx-ink);
}
.pv-table tbody tr:hover .pv-name { color: var(--rx-accent); }
.pv-email {
  max-width: 10rem;
  overflow: hidden;
  margin-top: 0.15rem;
  font-size: 0.75rem;
  color: var(--rx-faint);
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pv-id {
  font-size: 0.85rem;
  color: var(--rx-muted);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.pv-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem;
  width: 11.5rem;
}
.pv-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.15rem 0.45rem;
  border-radius: 6px;
  font-size: 0.75rem;
  font-weight: 600;
  white-space: nowrap;
  color: #c2410c;
  background: rgba(249, 115, 22, 0.12);
}
.pv-badge svg { width: 0.75rem; height: 0.75rem; }
.pv-state {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.85rem;
  font-weight: 600;
  white-space: nowrap;
  color: var(--rx-ink-2);
}
.pv-dot {
  width: 0.5rem;
  height: 0.5rem;
  flex-shrink: 0;
  border-radius: 9999px;
  background: var(--rx-faint);
}
.pv-dot.tone-ok { background: #22c55e; }
.pv-dot.tone-warn { background: #f59e0b; }
.pv-dot.tone-bad { background: #f43f5e; }
.pv-chip.is-active .pv-dot { box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.6); }

/* 只读调度开关 */
.pv-switch {
  position: relative;
  display: inline-block;
  width: 2.6rem;
  height: 1.45rem;
  border-radius: 9999px;
  background: var(--rx-line-strong);
  cursor: default;
}
.pv-switch.is-on { background: #0d9488; }
.pv-switch__knob {
  position: absolute;
  top: 0.15rem;
  left: 0.15rem;
  width: 1.15rem;
  height: 1.15rem;
  border-radius: 9999px;
  background: #fff;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.25);
  transition: transform 0.25s var(--rx-ease);
}
.pv-switch.is-on .pv-switch__knob { transform: translateX(1.15rem); }

/* 用量窗口 */
.pv-quotas {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.pv-quota {
  display: grid;
  grid-template-columns: 2rem 2.2rem 2.6rem auto;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.7rem;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.pv-quota__chip {
  padding: 0.1rem 0;
  border-radius: 5px;
  text-align: center;
  font-weight: 700;
}
.pv-quota__chip.tone-ok { color: #047857; background: rgba(16, 185, 129, 0.15); }
.pv-quota__chip.tone-warn { color: #b45309; background: rgba(245, 158, 11, 0.18); }
.pv-quota__bar {
  position: relative;
  height: 0.35rem;
  overflow: hidden;
  border-radius: 9999px;
  background: var(--rx-line);
}
.pv-quota__bar span {
  position: absolute;
  inset: 0 auto 0 0;
  border-radius: inherit;
}
.pv-quota__bar .tone-ok { background: #22c55e; }
.pv-quota__bar .tone-warn { background: #f59e0b; }
.pv-quota__bar .tone-bad { background: #f43f5e; }
.pv-quota__pct {
  text-align: right;
  font-weight: 650;
  color: var(--rx-ink-2);
}
.pv-quota__reset { color: var(--rx-faint); }
.pv-muted { color: var(--rx-faint); }
.pv-time {
  font-size: 0.85rem;
  color: var(--rx-muted);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

/* ---------- 底栏 / 分页 ---------- */
.pv-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.9rem 1.4rem;
  border-top: 1px solid var(--rx-line);
}
.pv-foot__meta {
  font-size: 0.75rem;
  color: var(--rx-faint);
}
.pv-pager {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}
.pv-pager__info {
  font-size: 0.8rem;
  color: var(--rx-muted);
  font-variant-numeric: tabular-nums;
}
.pv-pager__btn,
.pv-retry {
  padding: 0.4rem 0.9rem;
  border-radius: 9999px;
  font-size: 0.8rem;
  font-weight: 650;
  color: var(--rx-ink-2);
  border: 1px solid var(--rx-line);
  background: var(--rx-surface-2);
  transition: color 0.2s ease, border-color 0.2s ease;
}
.pv-pager__btn:hover:not(:disabled),
.pv-retry:hover { color: var(--rx-ink); border-color: var(--rx-line-strong); }
.pv-pager__btn:disabled { opacity: 0.45; cursor: not-allowed; }

/* ---------- 空态 / 骨架 ---------- */
.pv-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.6rem;
  padding: 3.5rem 1.5rem;
  text-align: center;
  color: var(--rx-muted);
}
.pv-empty__orb {
  width: 3rem;
  height: 3rem;
  margin-bottom: 0.5rem;
  border-radius: 9999px;
  border: 1px solid var(--rx-line-strong);
  background: radial-gradient(circle at 32% 30%, var(--rx-surface-hover), var(--rx-surface-2) 60%);
  box-shadow: var(--rx-shadow);
}
.pv-skeleton {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  padding: 1.2rem 1.4rem;
}
.pv-skeleton__row {
  position: relative;
  display: block;
  height: 3.2rem;
  overflow: hidden;
  border-radius: var(--rx-radius-sm);
  background: var(--rx-surface-2);
}
.pv-skeleton__row::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(100deg, transparent 20%, var(--rx-surface-hover) 50%, transparent 80%);
  transform: translateX(-100%);
  animation: pv-shimmer 1.6s ease-in-out infinite;
}
@keyframes pv-shimmer {
  to { transform: translateX(100%); }
}
</style>

<style>
/* 暗色下的橙色 / 绿色标签提亮（scoped 中无法安全依赖 html.dark 前缀，放在非 scoped 块） */
html.dark .rx-stage .pv-badge { color: #fdba74; background: rgba(249, 115, 22, 0.16); }
html.dark .rx-stage .pv-quota__chip.tone-ok { color: #6ee7b7; background: rgba(16, 185, 129, 0.16); }
html.dark .rx-stage .pv-quota__chip.tone-warn { color: #fcd34d; background: rgba(245, 158, 11, 0.16); }
</style>
