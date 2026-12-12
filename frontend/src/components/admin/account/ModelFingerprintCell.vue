<template>
  <button type="button" class="fingerprint-cell" :title="t('admin.accounts.fingerprint.title')" @click="emit('open', account)">
    <span v-if="quotaPaused" class="fingerprint-empty" role="status">{{ t('admin.accounts.fingerprint.quotaPaused') }}</span>
    <ModelFingerprintResult v-else-if="displaySnapshot" :snapshot="displaySnapshot" compact />
    <span v-else class="fingerprint-empty"><Icon name="chart" size="sm" />{{ t('admin.accounts.fingerprint.notTested') }}</span>
  </button>
</template>

<script setup lang="ts">
import { computed, ref, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import type { Account } from '@/types'
import { isModelFingerprintPending, type ModelFingerprintSnapshot } from '@/api/admin/modelFingerprint'
import { useModelFingerprint, useModelFingerprintExpiry } from '@/composables/useModelFingerprint'
import ModelFingerprintResult from './ModelFingerprintResult.vue'

const props = defineProps<{ account: Account }>()
const emit = defineEmits<{ open: [account: Account]; update: [accountId: string, snapshot: ModelFingerprintSnapshot | null] }>()
const { t } = useI18n()
const saved = computed(() => props.account.extra?.model_fingerprint as ModelFingerprintSnapshot | undefined)
const activeId = computed(() => isModelFingerprintPending(saved.value) ? props.account.id : null)
const { snapshot } = useModelFingerprint(activeId, value => emit('update', props.account.id, value))
const displaySnapshot = useModelFingerprintExpiry(
  computed(() => snapshot.value || saved.value || null),
  () => emit('update', props.account.id, null)
)

// The last score may have failed before the account ran out of quota. Show
// the current pause in the list without rewriting the test or its history.
const quotaPaused = ref(false)
watchEffect(onCleanup => {
  const last = displaySnapshot.value
  const extra = props.account.extra
  quotaPaused.value = false
  if (props.account.platform !== 'openai' || !extra || last?.status !== 'failed' ||
      !['analysis_failed', 'analysis_timeout'].includes(last.error || '')) return
  const now = Date.now()
  let until = 0
  for (const window of ['5h', '7d'] as const) {
    if (!(Number(extra[`codex_${window}_used_percent`]) >= 100)) continue
    const reset = Date.parse(String(extra[`codex_${window}_reset_at`]))
    const seconds = Number(extra[`codex_${window}_reset_after_seconds`])
    const relative = Date.parse(String(extra.codex_usage_updated_at)) + seconds * 1000
    const end = Number.isFinite(reset) ? reset : seconds > 0 && Number.isFinite(relative) ? relative : Infinity
    until = Math.max(until, end)
  }
  if (until <= now) return
  quotaPaused.value = true
  if (Number.isFinite(until) && until - now <= 2147483647) {
    const timer = setTimeout(() => { quotaPaused.value = false }, until - now)
    onCleanup(() => clearTimeout(timer))
  }
})
</script>

<style scoped>
.fingerprint-cell { display: block; width: 156px; max-width: 100%; min-height: 28px; padding: 4px; color: inherit; background: transparent; border: 0; cursor: pointer; border-radius: 4px; }
.fingerprint-cell:hover { background: var(--color-surface-hover); }
.fingerprint-cell:focus-visible { outline: 2px solid var(--color-primary); outline-offset: 2px; }
.fingerprint-empty { display: flex; align-items: center; gap: 6px; color: var(--color-text-tertiary); font-size: var(--font-size-xs); }
</style>
