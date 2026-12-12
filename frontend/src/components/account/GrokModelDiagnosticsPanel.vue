<template>
  <section
    data-testid="grok-model-diagnostics"
    class="grok-diag"
  >
    <div
      data-testid="grok-diagnostics-summary"
      class="grok-diag__summary"
    >
      <div class="grok-diag__summary-info">
        <div class="grok-diag__title-row">
          <h3 class="grok-diag__title">
            {{ t('admin.accounts.grokModelDiagnostics.catalogTitle') }}
          </h3>
          <p data-testid="grok-diagnostics-state" :class="stateClass">{{ headline }}</p>
        </div>
        <p class="grok-diag__meta">
          <span v-if="modelCountLabel">{{ modelCountLabel }}</span>
          <span v-if="catalogHost">{{ modelCountLabel ? ' · ' : '' }}{{ catalogHost }}</span>
          <span data-testid="grok-diagnostics-last-success">
            {{ modelCountLabel || catalogHost ? ' · ' : '' }}{{ t('admin.accounts.grokModelDiagnostics.lastSuccessRelative', { time: lastSuccessRelative }) }}
          </span>
        </p>
      </div>
      <button
        v-if="canSync"
        type="button"
        data-testid="grok-diagnostics-sync"
        class="btn btn-secondary btn-sm"
        :title="t('admin.accounts.grokModelDiagnostics.syncSavedConfig')"
        :aria-label="`${t('admin.accounts.grokModelDiagnostics.syncCatalog')} — ${t('admin.accounts.grokModelDiagnostics.syncSavedConfig')}`"
        :disabled="syncing || loading"
        @click="requestSync"
      >
        <Icon name="refresh" size="xs" aria-hidden="true" class="grok-diag__sync-icon" />
        {{ syncing ? t('common.loading') : t('admin.accounts.grokModelDiagnostics.syncCatalog') }}
      </button>
    </div>

    <p v-if="loading" class="grok-diag__status-line">
      {{ t('common.loading') }}
    </p>
    <p
      v-if="refreshFailed"
      data-testid="grok-diagnostics-refresh-failed"
      class="grok-diag__status-line grok-diag__status-line--err"
    >
      {{ t('admin.accounts.grokModelDiagnostics.refreshFailed') }}
    </p>

    <div
      v-if="showFailureNotice || showFallbackNotice || showStateNotice || showPreviousValid"
      class="grok-diag__notice"
    >
      <p v-if="showFailureNotice" class="grok-diag__notice-row">
        <Icon name="exclamationTriangle" size="xs" aria-hidden="true" class="grok-diag__notice-icon" />
        <span>{{ attemptErrorLabel }}</span>
      </p>
      <p v-if="showFallbackNotice" class="grok-diag__notice-row">
        <Icon name="exclamationTriangle" size="xs" aria-hidden="true" class="grok-diag__notice-icon" />
        <span>{{ t('admin.accounts.grokModelDiagnostics.fallbackNotice') }}</span>
      </p>
      <p v-if="showPreviousValid">{{ t('admin.accounts.grokModelDiagnostics.previousCatalogValid') }}</p>
      <p v-if="effectiveState === 'stale'">{{ t('admin.accounts.grokModelDiagnostics.staleNotice') }}</p>
      <p v-if="effectiveState === 'source_changed'">{{ t('admin.accounts.grokModelDiagnostics.changedNotice') }}</p>
      <p v-if="effectiveState === 'unknown'">{{ t('admin.accounts.grokModelDiagnostics.unknownNotice') }}</p>
    </div>

    <div
      v-if="missingMappings.length > 0"
      class="grok-diag__notice"
    >
      <p data-testid="grok-diagnostics-missing-summary" class="grok-diag__notice-row">
        <Icon name="exclamationTriangle" size="xs" aria-hidden="true" class="grok-diag__notice-icon" />
        <span>{{ t('admin.accounts.grokModelDiagnostics.missingSummary', { count: missingMappings.length }) }}</span>
      </p>
      <p class="grok-diag__notice-sub">{{ t('admin.accounts.grokModelDiagnostics.summaryNotice') }}</p>
      <button
        type="button"
        data-testid="grok-diagnostics-difference-toggle"
        class="grok-diag__diff-toggle"
        :aria-expanded="differencesOpen"
        :aria-controls="differencesId"
        @click="differencesOpen = !differencesOpen"
      >
        <Icon
          name="chevronRight"
          size="xs"
          aria-hidden="true"
          :class="{ 'grok-diag__chevron--open': differencesOpen }"
        />
        {{ differencesOpen
          ? t('admin.accounts.grokModelDiagnostics.hideDifferences')
          : t('admin.accounts.grokModelDiagnostics.viewDifferences') }}
      </button>
      <div
        v-if="differencesOpen"
        :id="differencesId"
        data-testid="grok-diagnostics-difference-list"
        class="grok-diag__diff-list"
      >
        <p>{{ t('admin.accounts.grokModelDiagnostics.notListed') }} {{ t('admin.accounts.grokModelDiagnostics.compatibilityNotice') }}</p>
        <p v-if="attemptStatus === 'configured_fallback'">
          {{ t('admin.accounts.grokModelDiagnostics.lastSuccessRelative', { time: lastSuccessRelative }) }}
        </p>
        <ul class="grok-diag__list">
          <li v-for="(item, index) in missingMappings" :key="`${item.requested}-${index}`">
            <MappingRow :item="item" :status="''" />
          </li>
        </ul>
      </div>
    </div>

    <div class="grok-diag__details-wrap">
      <button
        type="button"
        data-testid="grok-diagnostics-details-toggle"
        class="grok-diag__details-btn"
        :aria-expanded="detailsOpen"
        :aria-controls="detailsId"
        @click="detailsOpen = !detailsOpen"
      >
        <Icon
          name="chevronRight"
          size="xs"
          aria-hidden="true"
          :class="{ 'grok-diag__chevron--open': detailsOpen }"
        />
        {{ t('admin.accounts.grokModelDiagnostics.details') }}
      </button>
      <div
        v-if="detailsOpen"
        :id="detailsId"
        data-testid="grok-diagnostics-details"
        class="grok-diag__details"
      >
        <dl class="grok-diag__dl">
          <div>
            <dt class="grok-diag__dt">
              {{ effectiveState !== 'fresh'
                ? t('admin.accounts.grokModelDiagnostics.historicalSource')
                : t('admin.accounts.grokModelDiagnostics.source') }}
            </dt>
            <dd data-testid="grok-diagnostics-endpoint" class="grok-diag__mono">
              {{ diagnostics?.endpoint || t('admin.accounts.grokModelDiagnostics.unknown') }}
            </dd>
          </div>
          <div>
            <dt class="grok-diag__dt">{{ t('admin.accounts.grokModelDiagnostics.lastSuccess') }}</dt>
            <dd class="grok-diag__dd">{{ observedTime(diagnostics?.fetched_at) }}</dd>
          </div>
          <div>
            <dt class="grok-diag__dt">{{ t('admin.accounts.grokModelDiagnostics.lastAttempt') }}</dt>
            <dd data-testid="grok-diagnostics-last-attempt" class="grok-diag__dd grok-diag__break">
              <template v-if="diagnostics?.last_attempt">
                {{ attemptLabel }}
                <template v-if="attemptDetail"> {{ attemptDetail }}</template>
                {{ observedTime(diagnostics.last_attempt.finished_at) }}
              </template>
              <template v-else>{{ t('admin.accounts.grokModelDiagnostics.unknown') }}</template>
            </dd>
          </div>
        </dl>

        <div class="grok-diag__section">
          <h4 class="grok-diag__title">
            {{ effectiveState !== 'fresh'
              ? t('admin.accounts.grokModelDiagnostics.historicalModels')
              : t('admin.accounts.grokModelDiagnostics.upstreamModels') }}
          </h4>
          <ul class="grok-diag__models">
            <li
              v-for="model in diagnostics?.models ?? []"
              :key="model"
              data-testid="grok-diagnostics-model"
              class="grok-diag__mono"
            >
              {{ model }}
            </li>
          </ul>
        </div>

        <div class="grok-diag__section" data-testid="grok-diagnostics-mappings">
          <h4 class="grok-diag__title">
            {{ t('admin.accounts.grokModelDiagnostics.savedMappings') }}
          </h4>
          <p v-if="hasFreshGaps" class="grok-diag__meta">
            {{ t('admin.accounts.grokModelDiagnostics.compatibilityNotice') }}
          </p>
          <div class="grok-diag__map-head">
            <span>{{ t('admin.accounts.grokModelDiagnostics.requestColumn') }}</span>
            <span>{{ t('admin.accounts.grokModelDiagnostics.targetColumn') }}</span>
          </div>
          <ul class="grok-diag__list grok-diag__map-list">
            <li v-for="(item, index) in diagnostics?.mappings ?? []" :key="`${item.requested}-${index}`">
              <MappingRow :item="item" :status="mappingStatus(item)" />
            </li>
          </ul>
        </div>
      </div>
    </div>

    <p
      v-if="dirty"
      data-testid="grok-diagnostics-dirty"
      class="grok-diag__dirty"
    >
      <Icon name="infoCircle" size="xs" aria-hidden="true" class="grok-diag__notice-icon" />
      <span>{{ t('admin.accounts.grokModelDiagnostics.savedConfigHint') }}</span>
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import type { GrokModelDiagnosticItem, GrokModelDiagnostics } from '@/types'
import { formatDateTime, formatRelativeTime } from '@/utils/format'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{
  diagnostics: GrokModelDiagnostics | null
  loading?: boolean
  dirty?: boolean
  refreshFailed?: boolean
  canSync?: boolean
  syncing?: boolean
}>(), {
  diagnostics: null,
  loading: false,
  dirty: false,
  refreshFailed: false,
  canSync: false,
  syncing: false
})

const emit = defineEmits<{
  sync: []
}>()

const { t } = useI18n()
const nowMs = ref(Date.now())
const detailsOpen = ref(false)
const differencesOpen = ref(false)
const instanceId = useId()
const detailsId = 'grok-catalog-' + instanceId
const differencesId = 'grok-differences-' + instanceId
const RFC3339_RE = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.\d+)?(?:Z|[+-](\d{2}):(\d{2}))$/
const ATTEMPT_LABEL_KEYS: Record<string, string> = {
  success: 'admin.accounts.grokModelDiagnostics.attemptSuccess',
  failed: 'admin.accounts.grokModelDiagnostics.syncFailed',
  configured_fallback: 'admin.accounts.grokModelDiagnostics.attemptFallback'
}
const ERROR_LABEL_KEYS: Record<string, string> = {
  configuration: 'admin.accounts.grokModelDiagnostics.errorConfiguration',
  http_error: 'admin.accounts.grokModelDiagnostics.errorHTTP',
  transport: 'admin.accounts.grokModelDiagnostics.errorTransport',
  invalid_response: 'admin.accounts.grokModelDiagnostics.errorInvalidResponse',
  empty_catalog: 'admin.accounts.grokModelDiagnostics.errorEmptyCatalog',
  too_large: 'admin.accounts.grokModelDiagnostics.errorTooLarge',
  persistence: 'admin.accounts.grokModelDiagnostics.errorPersistence'
}

function ownedLabelKey(table: Record<string, string>, value: string | undefined): string | undefined {
  if (!value || !Object.prototype.hasOwnProperty.call(table, value)) return undefined
  return table[value]
}

let timer: ReturnType<typeof setInterval> | undefined

onMounted(() => {
  timer = setInterval(() => {
    nowMs.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (timer !== undefined) clearInterval(timer)
})

function daysInMonth(year: number, month: number): number {
  if (month === 2) {
    const leap = (year % 4 === 0 && year % 100 !== 0) || year % 400 === 0
    return leap ? 29 : 28
  }
  return [31, 0, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][month - 1] ?? 0
}

function parseCatalogTime(value: string | undefined): number | null {
  if (!value) return null
  const match = RFC3339_RE.exec(value.trim())
  if (!match) return null
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const hour = Number(match[4])
  const minute = Number(match[5])
  const second = Number(match[6])
  const offsetHour = match[7] === undefined ? 0 : Number(match[7])
  const offsetMinute = match[8] === undefined ? 0 : Number(match[8])
  if (
    month < 1 || month > 12 ||
    day < 1 || day > daysInMonth(year, month) ||
    hour > 23 || minute > 59 || second > 59 ||
    offsetHour > 23 || offsetMinute > 59
  ) {
    return null
  }
  const parsed = Date.parse(match[0])
  return Number.isFinite(parsed) ? parsed : null
}

const fetchedMs = computed(() => parseCatalogTime(props.diagnostics?.fetched_at))
const expiresMs = computed(() => parseCatalogTime(props.diagnostics?.expires_at))
const fetchedUsable = computed(() => fetchedMs.value !== null && fetchedMs.value <= nowMs.value)

const effectiveState = computed(() => {
  const diagnostics = props.diagnostics
  if (!diagnostics) return 'unknown'
  if (diagnostics.state === 'fresh') {
    if (!fetchedUsable.value || expiresMs.value === null) return 'unknown'
    if (nowMs.value >= expiresMs.value) return 'stale'
    return 'fresh'
  }
  if (diagnostics.state === 'stale' || diagnostics.state === 'source_changed') {
    if (!fetchedUsable.value) return 'unknown'
    return diagnostics.state
  }
  return 'unknown'
})

const attemptStatus = computed(() => props.diagnostics?.last_attempt?.status ?? '')

const missingMappings = computed(() => effectiveState.value === 'fresh'
  ? (props.diagnostics?.mappings ?? []).filter(item => item.status === 'not_listed')
  : [])

const catalogHost = computed(() => {
  try { return new URL(props.diagnostics?.endpoint ?? '').host }
  catch { return '' }
})

const lastSuccessRelative = computed(() => {
  const time = fetchedMs.value
  const current = nowMs.value
  if (time === null || time > current) return t('admin.accounts.grokModelDiagnostics.unknown')
  return formatRelativeTime(props.diagnostics?.fetched_at)
})

const modelCountLabel = computed(() => {
  const count = props.diagnostics?.models?.length ?? 0
  if (effectiveState.value === 'fresh') {
    return t('admin.accounts.grokModelDiagnostics.modelCount', { count })
  }
  if (effectiveState.value === 'stale' || effectiveState.value === 'source_changed') {
    return t('admin.accounts.grokModelDiagnostics.historicalModelCount', { count })
  }
  return ''
})

const headline = computed(() => {
  if (effectiveState.value === 'stale') return t('admin.accounts.grokModelDiagnostics.stale')
  if (effectiveState.value === 'source_changed') return t('admin.accounts.grokModelDiagnostics.sourceChanged')
  if (effectiveState.value === 'unknown') return t('admin.accounts.grokModelDiagnostics.unknown')
  if (attemptStatus.value === 'failed') return t('admin.accounts.grokModelDiagnostics.syncFailed')
  if (attemptStatus.value === 'configured_fallback') return t('admin.accounts.grokModelDiagnostics.attemptFallback')
  return t('admin.accounts.grokModelDiagnostics.fresh')
})

const stateClass = computed(() => {
  const attention = effectiveState.value !== 'fresh'
    || attemptStatus.value === 'failed'
    || attemptStatus.value === 'configured_fallback'
  if (!attention && effectiveState.value === 'fresh') {
    return 'grok-diag__state grok-diag__state--ok'
  }
  if (effectiveState.value === 'unknown' && attemptStatus.value !== 'failed' && attemptStatus.value !== 'configured_fallback') {
    return 'grok-diag__state grok-diag__state--muted'
  }
  return 'grok-diag__state grok-diag__state--warn'
})

const attemptLabel = computed(() => {
  const status = props.diagnostics?.last_attempt?.status
  if (!status) return ''
  return t(ownedLabelKey(ATTEMPT_LABEL_KEYS, status) ?? 'admin.accounts.grokModelDiagnostics.attemptUnknown')
})

const attemptErrorLabel = computed(() => {
  const attempt = props.diagnostics?.last_attempt
  if (!attempt || attempt.status !== 'failed') return ''
  return t(ownedLabelKey(ERROR_LABEL_KEYS, attempt.error_code) ?? 'admin.accounts.grokModelDiagnostics.attemptUnavailable')
})

const attemptDetail = computed(() => {
  if (attemptStatus.value === 'configured_fallback') {
    return t('admin.accounts.grokModelDiagnostics.fallbackNotice')
  }
  return attemptErrorLabel.value
})

const showFailureNotice = computed(() => attemptStatus.value === 'failed')
const showFallbackNotice = computed(() => attemptStatus.value === 'configured_fallback')
const showPreviousValid = computed(() => effectiveState.value === 'fresh'
  && (attemptStatus.value === 'failed' || attemptStatus.value === 'configured_fallback'))
const showStateNotice = computed(() => effectiveState.value === 'stale'
  || effectiveState.value === 'source_changed'
  || effectiveState.value === 'unknown')
const hasFreshGaps = computed(() => missingMappings.value.length > 0)

function observedTime(value: string | undefined): string {
  const parsed = parseCatalogTime(value)
  if (parsed === null || parsed > nowMs.value) return t('admin.accounts.grokModelDiagnostics.unknown')
  return formatDateTime(value)
}

function mappingStatus(item: GrokModelDiagnosticItem): string {
  if (item.status === 'out_of_scope') return t('admin.accounts.grokModelDiagnostics.outOfScope')
  if (item.status === 'unverifiable') return t('admin.accounts.grokModelDiagnostics.unverifiable')
  if (item.status === 'not_listed') {
    return effectiveState.value === 'fresh'
      ? t('admin.accounts.grokModelDiagnostics.notListed')
      : t('admin.accounts.grokModelDiagnostics.historicalComparison')
  }
  if (item.status === 'listed') {
    return effectiveState.value === 'fresh'
      ? t('admin.accounts.grokModelDiagnostics.currentListed')
      : t('admin.accounts.grokModelDiagnostics.historicalComparison')
  }
  return ''
}

function requestSync() {
  if (props.syncing || props.loading) return
  emit('sync')
}

const MappingRow = defineComponent({
  name: 'GrokDiagnosticsMappingRow',
  props: {
    item: { type: Object as () => GrokModelDiagnosticItem, required: true },
    status: { type: String, default: '' }
  },
  setup(rowProps) {
    return () => h('div', { class: 'grok-diag__map-row' }, [
      h('div', { class: 'grok-diag__mono' }, rowProps.item.requested),
      h('div', { class: 'grok-diag__map-target' }, [
        rowProps.item.upstream
          ? h(Icon, { name: 'arrowRight', size: 'xs', 'aria-hidden': 'true', class: 'grok-diag__notice-icon' })
          : null,
        h('div', { class: 'grok-diag__map-val' }, [
          rowProps.item.upstream
            ? h('div', { class: 'grok-diag__mono' }, rowProps.item.upstream)
            : null,
          rowProps.status
            ? h('div', { class: 'grok-diag__map-status' }, rowProps.status)
            : null
        ])
      ])
    ])
  }
})
</script>

<style scoped lang="scss">
.grok-diag {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.grok-diag__summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 1rem;
}

.grok-diag__summary-info {
  min-width: 0;
}

.grok-diag__title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.grok-diag__title {
  margin: 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.grok-diag__state {
  margin: 0;
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-medium);
}

.grok-diag__state--ok {
  color: var(--color-text-success);
}

.grok-diag__state--muted {
  color: var(--color-text-tertiary);
}

.grok-diag__state--warn {
  color: var(--color-text-warning);
}

.grok-diag__meta {
  margin: 0.25rem 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.grok-diag__sync-icon {
  @media (max-width: 639px) {
    display: none;
  }
}

.grok-diag__status-line {
  margin: 0;
  padding: 0 1rem 0.75rem;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.grok-diag__status-line--err {
  color: var(--color-text-danger);
}

.grok-diag__notice {
  margin: 0 1rem 0.75rem;
  padding: 0.5rem 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-warning-border);
  background: var(--glass-tint-warning);
  font-size: var(--font-size-xs);
  color: var(--color-text-warning);

  p {
    margin: 0;
  }

  p + p {
    margin-top: 0.25rem;
  }
}

.grok-diag__notice-row {
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
}

.grok-diag__notice-icon {
  margin-top: 0.125rem;
  flex-shrink: 0;
}

.grok-diag__notice-sub {
  margin-top: 0.25rem;
}

.grok-diag__diff-toggle {
  margin-top: 0.5rem;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  font-weight: var(--font-weight-medium);
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  cursor: pointer;
}

.grok-diag__chevron--open {
  transform: rotate(90deg);
}

.grok-diag__diff-list {
  margin-top: 0.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.grok-diag__list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.grok-diag__details-wrap {
  border-top: 1px solid var(--color-border);
}

.grok-diag__details-btn {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1rem;
  border: 0;
  background: transparent;
  text-align: left;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
  cursor: pointer;
}

.grok-diag__details {
  padding: 1rem;
  border-top: 1px solid var(--color-border);
}

.grok-diag__dl {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  font-size: var(--font-size-xs);
}

.grok-diag__dt {
  color: var(--color-text-tertiary);
}

.grok-diag__dd {
  margin: 0;
}

.grok-diag__break {
  min-width: 0;
  word-break: break-all;
}

.grok-diag__mono,
:deep(.grok-diag__mono) {
  margin: 0;
  min-width: 0;
  word-break: break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
}

.grok-diag__section {
  margin-top: 1rem;
}

.grok-diag__models {
  margin: 0.25rem 0 0;
  padding: 0;
  list-style: none;
  max-height: 12rem;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.grok-diag__map-head {
  display: none;
  margin-top: 0.5rem;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);

  @media (min-width: 640px) {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.75rem;
  }
}

.grok-diag__map-list {
  margin-top: 0.5rem;
}

:deep(.grok-diag__map-row) {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0.25rem;

  @media (min-width: 640px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: start;
    gap: 0.75rem;
  }
}

:deep(.grok-diag__map-target) {
  display: flex;
  min-width: 0;
  align-items: flex-start;
  gap: 0.25rem;
}

:deep(.grok-diag__map-val) {
  min-width: 0;
}

:deep(.grok-diag__map-status) {
  font-size: var(--font-size-xs);
}

.grok-diag__dirty {
  margin: 0;
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
  padding: 0.75rem 1rem;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}
</style>
