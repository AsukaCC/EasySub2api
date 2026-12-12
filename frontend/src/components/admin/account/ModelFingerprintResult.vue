<template>
  <div v-if="snapshot" class="fingerprint-result" :class="{ 'fingerprint-result--compact': compact }">
    <div v-if="!compact" class="fingerprint-model" :title="snapshot.model">{{ snapshot.model }}</div>
    <div v-if="snapshot.status === 'queued' || snapshot.status === 'waiting'" class="fingerprint-status" role="status">
      <Icon name="clock" size="sm" />
      {{ t(`admin.accounts.fingerprint.queue.${snapshot.queue_reason || 'workers_busy'}`) }}
    </div>
    <div v-else-if="snapshot.status === 'cancelled'" class="fingerprint-skipped" role="status">{{ t('admin.accounts.fingerprint.cancelled') }}</div>
    <div v-else-if="snapshot.status === 'running'" class="fingerprint-status" role="status">
      <Icon name="refresh" size="sm" class="fingerprint-spin" />
      {{ t('admin.accounts.fingerprint.progress', { count: snapshot.sampling_mode === 'independent' ? snapshot.valid : snapshot.completed, total: snapshot.total }) }}
    </div>
    <div v-else-if="snapshot.status === 'skipped'" class="fingerprint-skipped" role="status" :title="t(`admin.accounts.fingerprint.skips.${snapshot.error}`)">
      {{ t(`admin.accounts.fingerprint.skips.${snapshot.error}`) }}
    </div>
    <div v-else-if="snapshot.status === 'failed'" class="fingerprint-error" role="status" :title="t(`admin.accounts.fingerprint.errors.${snapshot.error || 'upstream_failed'}`)">
      {{ t(`admin.accounts.fingerprint.errors.${snapshot.error || 'upstream_failed'}`) }}
    </div>
    <template v-else-if="snapshot.result">
      <div v-if="snapshot.result.decision === 'reject'" class="fingerprint-skipped" :title="rejectReason">
        {{ t('admin.accounts.fingerprint.notAttributed') }}
        <div v-if="!compact" class="fingerprint-reason">{{ rejectReason }}</div>
      </div>
      <div v-else-if="!compact && snapshot.result.accepted_model" class="fingerprint-verdict">
        {{ t('admin.accounts.fingerprint.attributedModel', { model: snapshot.result.accepted_model }) }}
      </div>
      <div v-if="!compact" class="fingerprint-bar" role="img" :aria-label="familyLabel" :title="familyLabel">
        <span v-for="family in displayedFamilies" :key="family.family"
          :class="familyColor(family.family)"
          :style="{ width: `${family.probability * 100}%` }" />
      </div>
      <div v-if="!compact" class="fingerprint-families">
        <span v-for="family in displayedFamilies" :key="family.family">
          <i :class="familyColor(family.family)" />
          {{ family.display_name }} {{ percent(family.probability) }}
        </span>
      </div>
      <div v-for="item in visibleModels" :key="item.model" class="fingerprint-row">
        <span class="fingerprint-candidate" :title="item.model">{{ item.model }}</span>
        <span>{{ percent(item.probability) }}</span>
        <div v-if="!compact" class="fingerprint-model-bar"><span :style="{ width: `${item.probability * 100}%` }" /></div>
      </div>
      <details v-if="!compact && snapshot.result.models.length > 3" class="fingerprint-more">
        <summary>{{ t('admin.accounts.fingerprint.allCandidates') }}</summary>
        <div v-for="item in snapshot.result.models.slice(3)" :key="item.model" class="fingerprint-row">
          <span class="fingerprint-candidate">{{ item.model }}</span><span>{{ percent(item.probability) }}</span>
        </div>
      </details>
    </template>
    <time v-if="!compact && snapshot.finished_at" class="fingerprint-time">{{ new Date(snapshot.finished_at).toLocaleString() }}</time>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import type { ModelFingerprintSnapshot } from '@/api/admin/modelFingerprint'

const props = defineProps<{ snapshot: ModelFingerprintSnapshot | null; compact?: boolean }>()
const { t } = useI18n()
const percent = (value: number) => `${(value * 100).toFixed(1)}%`
const visibleModels = computed(() => {
  const result = props.snapshot?.result
  const models = result?.models || []
  if (!props.compact) return models.slice(0, 3)
  if (result?.decision === 'reject') return []
  if (result?.accepted_model) return models.filter(item => item.model === result.accepted_model)
  return models.length ? [models.reduce((top, item) => item.probability > top.probability ? item : top)] : []
})
const displayedFamilies = computed(() => {
  const result = props.snapshot?.result
  const families = result?.families || []
  if (result?.unknown_probability == null) return families
  return [...families, { family: 'unknown', display_name: t('admin.accounts.fingerprint.unknown'), probability: result.unknown_probability }]
})
function familyColor(family: string) {
  if (family === 'gpt') return 'fingerprint-gpt'
  if (family === 'claude') return 'fingerprint-claude'
  return 'fingerprint-unknown'
}
const familyLabel = computed(() => displayedFamilies.value.map(f => `${f.display_name} ${percent(f.probability)}`).join(', '))
const rejectReason = computed(() => {
  const reason = props.snapshot?.result?.reject_reason
  return t(`admin.accounts.fingerprint.rejectReasons.${
    reason === 'outside_library_or_incompatible' || reason === 'insufficient_margin_over_rival' || reason === 'below_absolute_probability_floor' ? reason : 'default'
  }`)
})
</script>

<style scoped>
.fingerprint-result { display: grid; gap: 10px; min-width: 0; font-size: var(--font-size-sm); }
.fingerprint-result--compact { width: 100%; font-size: var(--font-size-xs); text-align: left; }
.fingerprint-result--compact .fingerprint-row { grid-template-columns: minmax(0, 1fr) 44px; column-gap: 6px; }
.fingerprint-result--compact .fingerprint-row > span:last-child { text-align: right; }
.fingerprint-result--compact .fingerprint-candidate,
.fingerprint-result--compact .fingerprint-skipped,
.fingerprint-result--compact .fingerprint-error { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.fingerprint-model { color: var(--color-text-secondary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.fingerprint-bar { display: flex; height: 6px; overflow: hidden; border-radius: 3px; background: var(--color-surface-muted); }
.fingerprint-gpt { background: #138a72; }
.fingerprint-claude { background: #c46a38; }
.fingerprint-unknown { background: var(--color-text-secondary); }
.fingerprint-verdict { font-weight: 600; overflow-wrap: anywhere; }
.fingerprint-reason { margin-top: 2px; font-size: var(--font-size-xs); }
.fingerprint-families { display: flex; flex-wrap: wrap; gap: 16px; }
.fingerprint-families span { display: inline-flex; align-items: center; gap: 5px; }
.fingerprint-families i { width: 8px; height: 8px; border-radius: 2px; }
.fingerprint-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 4px 12px; font-variant-numeric: tabular-nums; }
.fingerprint-candidate { overflow-wrap: anywhere; }
.fingerprint-model-bar { grid-column: 1 / -1; height: 3px; background: var(--color-surface-muted); }
.fingerprint-model-bar span { display: block; height: 100%; background: var(--color-text-secondary); }
.fingerprint-status { display: flex; align-items: center; gap: 6px; }
.fingerprint-error { color: var(--color-text-danger); white-space: normal; }
.fingerprint-skipped { color: var(--color-text-secondary); overflow-wrap: anywhere; }
.fingerprint-time, .fingerprint-more { font-size: var(--font-size-xs); color: var(--color-text-secondary); }
.fingerprint-more summary { cursor: pointer; margin-bottom: 8px; }
.fingerprint-more .fingerprint-row + .fingerprint-row { margin-top: 6px; }
.fingerprint-spin { animation: fingerprint-rotate 1.5s linear infinite; }
@keyframes fingerprint-rotate { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) { .fingerprint-spin { animation: none; } }
</style>
