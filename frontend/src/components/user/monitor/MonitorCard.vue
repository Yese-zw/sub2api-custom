<template>
  <button
    type="button"
    class="rx-monitor-card group text-left p-5 min-h-[280px] w-full flex flex-col"
    :class="{ 'is-issue': item.primary_status !== STATUS_OPERATIONAL }"
    @click="emit('click')"
  >
    <!-- Header: icon + name/model + status chip -->
    <div class="flex items-start gap-3">
      <span
        class="w-9 h-9 rounded-xl ring-1 ring-black/5 dark:ring-white/10 grid place-items-center flex-shrink-0"
        :class="[providerGradient(item.provider), providerTintClass]"
      >
        <ProviderIcon :provider="item.provider" :size="20" />
      </span>
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold truncate text-gray-900 dark:text-gray-100">
          {{ item.name }}
        </div>
        <div class="mt-0.5 flex items-center gap-1.5 min-w-0">
          <span
            class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium flex-shrink-0"
            :class="providerBadgeClass(item.provider)"
          >
            {{ providerLabel(item.provider) }}
          </span>
          <!-- 纯配额模式主模型是占位符 "quota"，展示层替换为本地化「配额」标签 -->
          <span class="font-mono text-xs truncate text-gray-500 dark:text-gray-400">
            {{ formatMonitorModel(item.primary_model) }}
          </span>
          <span
            v-if="item.group_name"
            class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300 flex-shrink-0"
          >
            {{ item.group_name }}
          </span>
        </div>
      </div>
      <span
        class="px-2.5 py-1 rounded-full text-xs font-semibold flex-shrink-0"
        :class="statusBadgeClass(item.primary_status)"
      >
        {{ statusLabel(item.primary_status) }}
      </span>
    </div>

    <!-- Metrics -->
    <MonitorMetricPair
      primary-icon="bolt"
      :cache-label="item.show_cache_rate ? t('monitorCommon.cacheRate') : undefined"
      :cache-value="item.show_cache_rate ? cacheRateText : undefined"
      :cache-unit="item.show_cache_rate && item.cache_rate != null ? '%' : undefined"
      :primary-label="t('monitorCommon.dialogLatency')"
      :primary-value="formatLatency(item.primary_latency_ms)"
      primary-unit="ms"
      secondary-icon="globe"
      :secondary-label="t('monitorCommon.endpointPing')"
      :secondary-value="formatLatency(item.primary_ping_latency_ms)"
      secondary-unit="ms"
    />

    <!-- 配额模式：最新用量/余额快照（服务端已按系统开关剥离，此处 flag 为纵深防御） -->
    <MonitorQuotaView v-if="quotaVisible" :snapshot="item.latest_quota" class="mt-2" />

    <!-- Divider -->
    <div class="mt-4 border-t border-gray-100 dark:border-dark-700/60"></div>

    <!-- Availability row + 智商状态入口（同一排，同一风格） -->
    <div class="mt-3 flex items-start justify-around gap-4">
      <MonitorAvailabilityRow
        class="min-w-0 flex-1"
        :window-label="availabilityLabel"
        :value="availabilityValue"
        :samples-label="extraModelsCountLabel"
      />
      <MonitorIQEntry
        v-if="item.iq_enabled"
        class="min-w-0 flex-1"
        :label="t('monitorIQ.button')"
        :detail-label="t('monitorIQ.viewDetail')"
        :recent="item.iq_recent ?? []"
        @open="showIQ = true"
      />
    </div>

    <!-- Timeline -->
    <MonitorTimeline
      :buckets="item.timeline"
      :countdown-seconds="countdownSeconds"
    />

    <MonitorIQDialog
      v-if="item.iq_enabled"
      :show="showIQ"
      :monitor-id="item.id"
      :monitor-name="item.name"
      @close="showIQ = false"
    />
  </button>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView } from '@/api/channelMonitor'
import {
  useChannelMonitorFormat,
  providerGradient,
} from '@/composables/useChannelMonitorFormat'
import { isChannelMonitorQuotaVisible } from '@/utils/featureFlags'
import { STATUS_OPERATIONAL } from '@/constants/channelMonitor'
import ProviderIcon from './ProviderIcon.vue'
import MonitorMetricPair from './MonitorMetricPair.vue'
import MonitorAvailabilityRow from './MonitorAvailabilityRow.vue'
import MonitorTimeline from './MonitorTimeline.vue'
import MonitorIQDialog from './MonitorIQDialog.vue'
import MonitorIQEntry from './MonitorIQEntry.vue'
import MonitorQuotaView from '@/components/common/MonitorQuotaView.vue'

// 图标配色与 utils/platformColors.ts 的平台色对齐（新 4 家 + ollama_cloud）。
const PROVIDER_TINT: Record<string, string> = {
  openai: 'text-emerald-600 dark:text-emerald-300',
  anthropic: 'text-orange-600 dark:text-orange-300',
  gemini: 'text-sky-600 dark:text-sky-300',
  grok: 'text-zinc-700 dark:text-zinc-200',
  antigravity: 'text-purple-600 dark:text-purple-300',
  kimi: 'text-pink-600 dark:text-pink-300',
  zhipu: 'text-indigo-600 dark:text-indigo-300',
  deepseek: 'text-teal-600 dark:text-teal-300',
  opencode_go: 'text-amber-700 dark:text-amber-300',
  ollama_cloud: 'text-stone-600 dark:text-stone-300',
}

const props = defineProps<{
  item: UserMonitorView
  window: '7d' | '15d' | '30d'
  availabilityValue: number | null
  countdownSeconds: number
}>()

const emit = defineEmits<{
  (e: 'click'): void
}>()

const { t } = useI18n()
const showIQ = ref(false)
const {
  statusLabel,
  statusBadgeClass,
  providerLabel,
  providerBadgeClass,
  formatLatency,
  formatMonitorModel,
} = useChannelMonitorFormat()

const providerTintClass = computed(() =>
  PROVIDER_TINT[props.item.provider] ?? 'text-gray-500 dark:text-gray-300'
)

const cacheRateText = computed(() =>
  props.item.cache_rate == null ? t('monitorCommon.latencyEmpty') : props.item.cache_rate.toFixed(2)
)

const quotaVisible = computed(
  () => isChannelMonitorQuotaVisible() && !!props.item.latest_quota
)

const availabilityLabel = computed(() => {
  const win = t(`channelStatus.windowTab.${props.window}`)
  return `${t('monitorCommon.availabilityPrefix')} · ${win}`
})

const extraModelsCountLabel = computed(() => {
  const count = props.item.extra_models?.length ?? 0
  if (count === 0) return undefined
  return t('monitorCommon.extraModelsCount', { n: count })
})
</script>

<style scoped>
/* 玻璃卡：在充值风舞台内取主题令牌，独立使用时回落到原白卡配色 */
.rx-monitor-card {
  position: relative;
  border-radius: var(--rx-radius-lg, 1rem);
  background: var(--rx-surface, rgba(255, 255, 255, 0.7));
  border: 1px solid var(--rx-line, rgba(229, 231, 235, 0.8));
  box-shadow: var(--rx-highlight, 0 0 0 transparent), var(--rx-shadow, 0 1px 3px rgba(0, 0, 0, 0.04));
  transition: transform 0.4s var(--rx-spring, ease), box-shadow 0.3s ease, border-color 0.3s ease, background 0.3s ease;
  animation: rx-monitor-in 0.6s var(--rx-ease, ease) both;
}

/* 顶部一抹状态色晕：正常为淡绿，异常为琥珀并缓慢呼吸 */
.rx-monitor-card::before {
  content: '';
  pointer-events: none;
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background: radial-gradient(120% 60% at 100% 0%, rgba(22, 163, 74, 0.1), transparent 55%);
}

.rx-monitor-card.is-issue::before {
  background: radial-gradient(120% 70% at 100% 0%, rgba(217, 119, 6, 0.18), transparent 60%);
  animation: rx-monitor-alert 3s ease-in-out infinite;
}

@keyframes rx-monitor-alert {
  0%, 100% { opacity: 0.6; }
  50% { opacity: 1; }
}

.rx-monitor-card.is-issue {
  border-color: rgba(217, 119, 6, 0.28);
}

.rx-monitor-card > * {
  position: relative;
}

.rx-monitor-card:hover {
  transform: translateY(-3px);
  background: var(--rx-surface-hover, #fff);
  border-color: var(--rx-line-strong, #d1d5db);
  box-shadow: var(--rx-shadow-lg, 0 10px 40px rgba(0, 0, 0, 0.08));
}

.rx-monitor-card:focus-visible {
  outline: 2px solid var(--rx-accent, #14b8a6);
  outline-offset: 3px;
}

@keyframes rx-monitor-in {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: none; }
}

@media (prefers-reduced-motion: reduce) {
  .rx-monitor-card {
    animation: none;
  }
}
</style>
