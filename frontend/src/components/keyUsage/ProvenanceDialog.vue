<template>
  <Teleport to="body">
    <div v-if="show" class="pvd-overlay rx-theme" data-testid="provenance-dialog" @click.self="emit('close')">
      <section role="dialog" aria-modal="true" aria-labelledby="provenance-dialog-title" class="pvd-panel">
        <header class="pvd-head">
          <div class="min-w-0">
            <h2 id="provenance-dialog-title" class="pvd-head__title">{{ t('keyUsage.hub.title') }}</h2>
            <p class="pvd-head__sub">{{ t('keyUsage.hub.subtitle') }}</p>
          </div>
          <button class="pvd-close" type="button" :aria-label="t('common.close')" @click="emit('close')">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
              <path d="M6 6l12 12M18 6L6 18" />
            </svg>
          </button>
        </header>
        <div class="pvd-body">
          <ProvenanceHub />
        </div>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ProvenanceHub from './ProvenanceHub.vue'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('close')
}

// 打开时锁定页面滚动并监听 Esc。
watch(
  () => props.show,
  (open) => {
    if (typeof document === 'undefined') return
    document.body.style.overflow = open ? 'hidden' : ''
    if (open) document.addEventListener('keydown', onKeydown)
    else document.removeEventListener('keydown', onKeydown)
  },
  { immediate: true },
)

onUnmounted(() => {
  if (typeof document === 'undefined') return
  document.body.style.overflow = ''
  document.removeEventListener('keydown', onKeydown)
})
</script>

<style scoped>
.pvd-overlay {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0.75rem;
  background: rgba(17, 17, 15, 0.3);
  -webkit-backdrop-filter: blur(6px) saturate(120%);
  backdrop-filter: blur(6px) saturate(120%);
}
:global(html.dark) .pvd-overlay { background: rgba(0, 0, 0, 0.55); }

.pvd-panel {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  width: min(1240px, 100%);
  height: min(92dvh, 960px);
  border-radius: var(--rx-radius-lg, 1rem);
  color: var(--rx-ink, #0f172a);
  background: color-mix(in srgb, var(--rx-surface-hover, #fff) 96%, transparent);
  border: 1px solid var(--rx-line, rgba(15, 23, 42, 0.09));
  box-shadow: var(--rx-highlight, 0 0 0 transparent), var(--rx-shadow-lg, 0 10px 40px rgba(0, 0, 0, 0.12));
  animation: pvd-in 0.4s var(--rx-ease, ease) both;
}
@keyframes pvd-in { from { opacity: 0; transform: translateY(10px) scale(0.99); } to { opacity: 1; transform: none; } }

.pvd-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.1rem 1.4rem;
  border-bottom: 1px solid var(--rx-line, rgba(15, 23, 42, 0.09));
}
.pvd-head__title {
  font-family: var(--rx-display, inherit);
  font-style: var(--rx-display-style, normal);
  font-size: 1.35rem;
  font-weight: 500;
  color: var(--rx-ink, #0f172a);
}
.pvd-head__sub {
  margin-top: 0.2rem;
  font-size: 0.8rem;
  color: var(--rx-muted, #64748b);
}
.pvd-close {
  display: grid;
  place-items: center;
  width: 2.1rem;
  height: 2.1rem;
  flex-shrink: 0;
  border-radius: 9999px;
  color: var(--rx-muted, #64748b);
  border: 1px solid var(--rx-line, rgba(15, 23, 42, 0.09));
  transition: color 0.2s ease, border-color 0.2s ease;
}
.pvd-close:hover { color: var(--rx-ink, #0f172a); border-color: var(--rx-line-strong, rgba(15, 23, 42, 0.16)); }
.pvd-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 1.25rem 1.4rem 1.6rem;
}
@media (prefers-reduced-motion: reduce) {
  .pvd-panel { animation: none; }
}
</style>
