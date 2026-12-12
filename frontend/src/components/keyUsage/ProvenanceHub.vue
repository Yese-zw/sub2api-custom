<template>
  <div class="ku-shared space-y-6">
    <!-- 说明：并非所有分组 / 请求都能溯源 -->
    <div class="pvh-notice" role="note" data-testid="provenance-notice">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <circle cx="12" cy="12" r="10" /><line x1="12" y1="16" x2="12" y2="12" /><line x1="12" y1="8" x2="12.01" y2="8" />
      </svg>
      <div>
        <p class="pvh-notice__title">{{ t('keyUsage.hub.noticeTitle') }}</p>
        <p class="pvh-notice__body">{{ t('keyUsage.hub.noticeBody') }}</p>
      </div>
    </div>

    <div
      class="rx-tabs pvh-tabs"
      role="tablist"
      :style="{ '--rx-tab-count': tabs.length, '--rx-tab-index': tabIndex }"
    >
      <span class="rx-tabs__pill" aria-hidden="true"></span>
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        role="tab"
        :aria-selected="active === tab.key"
        class="rx-tabs__tab"
        :class="{ 'is-active': active === tab.key }"
        :data-testid="`hub-tab-${tab.key}`"
        @click="active = tab.key"
      >{{ tab.label }}</button>
    </div>

    <ProvenanceAccounts v-if="active === 'pool'" />
    <RequestTrace v-else />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ProvenanceAccounts from './ProvenanceAccounts.vue'
import RequestTrace from './RequestTrace.vue'
import './key-usage-shared.css'

type HubTab = 'pool' | 'provenance'

const props = withDefaults(defineProps<{ initialTab?: HubTab }>(), { initialTab: 'pool' })

const { t } = useI18n()

const active = ref<HubTab>(props.initialTab)
const tabs = computed(() => [
  { key: 'pool' as const, label: t('keyUsage.tabs.pool') },
  { key: 'provenance' as const, label: t('keyUsage.tabs.provenance') },
])
const tabIndex = computed(() => Math.max(0, tabs.value.findIndex((tab) => tab.key === active.value)))
</script>

<style scoped>
.pvh-notice {
  display: flex;
  gap: 0.75rem;
  padding: 0.9rem 1.1rem;
  border-radius: var(--rx-radius-md, 0.75rem);
  color: #92400e;
  background: rgba(245, 158, 11, 0.1);
  border: 1px solid rgba(245, 158, 11, 0.28);
}
.pvh-notice svg {
  width: 1.15rem;
  height: 1.15rem;
  flex-shrink: 0;
  margin-top: 0.1rem;
}
.pvh-notice__title {
  font-size: 0.85rem;
  font-weight: 700;
}
.pvh-notice__body {
  margin-top: 0.2rem;
  font-size: 0.8rem;
  line-height: 1.6;
}
:global(html.dark) .pvh-notice {
  color: #fcd34d;
  background: rgba(245, 158, 11, 0.1);
  border-color: rgba(245, 158, 11, 0.25);
}
.pvh-tabs {
  max-width: 22rem;
}
.pvh-tabs .rx-tabs__tab {
  white-space: nowrap;
}
</style>
