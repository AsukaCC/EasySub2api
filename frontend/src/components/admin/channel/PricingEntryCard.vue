<template>
  <div class="components-admin-channel-pricing-entry-card__panel">
    <!-- Collapsed summary header (clickable) -->
    <div
      class="components-admin-channel-pricing-entry-card__panel-2"
      @click="collapsed = !collapsed"
    >
      <Icon
        :name="collapsed ? 'chevronRight' : 'chevronDown'"
        size="sm"
        :stroke-width="2"
        class="components-admin-channel-pricing-entry-card__icon"
      />

      <!-- Summary: model tags + billing badge -->
      <div v-if="collapsed" class="components-admin-channel-pricing-entry-card__panel-3">
        <!-- Compact model tags (show first 3) -->
        <div class="components-admin-channel-pricing-entry-card__panel-4">
          <span
            v-for="(m, i) in entry.models.slice(0, 3)"
            :key="i"
            class="components-admin-channel-pricing-entry-card__text"
            :class="getPlatformTagClass(props.platform || '')"
          >
            {{ m }}
          </span>
          <span
            v-if="entry.models.length > 3"
            class="components-admin-channel-pricing-entry-card__text-2"
          >
            +{{ entry.models.length - 3 }}
          </span>
          <span
            v-if="entry.models.length === 0"
            class="components-admin-channel-pricing-entry-card__text-3"
          >
            {{ t('admin.channels.form.noModels') }}
          </span>
        </div>

        <!-- Billing mode badge -->
        <span
          class="components-admin-channel-pricing-entry-card__text-4"
        >
          {{ billingModeLabel }}
        </span>
      </div>

      <!-- Expanded: show the label "Pricing Entry" or similar -->
      <div v-else class="components-admin-channel-pricing-entry-card__panel-5">
        {{ t('admin.channels.form.pricingEntry') }}
      </div>

      <!-- Remove button (always visible, stop propagation) -->
      <button
        type="button"
        @click.stop="emit('remove')"
        class="components-admin-channel-pricing-entry-card__action"
      >
        <Icon name="trash" size="sm" />
      </button>
    </div>

    <!-- Expandable content with transition -->
    <div
      class="collapsible-content"
      :class="{ 'collapsible-content--collapsed': collapsed }"
    >
      <div class="collapsible-inner">
        <!-- Header: Models + Billing Mode -->
        <div class="components-admin-channel-pricing-entry-card__panel-6">
          <div class="components-admin-channel-pricing-entry-card__panel-7">
            <label class="components-admin-channel-pricing-entry-card__label">
              {{ t('admin.channels.form.models') }} <span class="components-admin-channel-pricing-entry-card__text-5">*</span>
            </label>
            <ModelTagInput
              :models="entry.models"
              :platform="props.platform"
              @update:models="onModelsUpdate($event)"
              :placeholder="t('admin.channels.form.modelsPlaceholder')"
              class="components-admin-channel-pricing-entry-card__model-tag-input"
            />
          </div>
          <div class="components-admin-channel-pricing-entry-card__panel-8">
            <label class="components-admin-channel-pricing-entry-card__label">
              {{ t('admin.channels.form.billingMode') }}
            </label>
            <Select
              :modelValue="entry.billing_mode"
              @update:modelValue="emit('update', {
                ...entry,
                billing_mode: $event as BillingMode,
                intervals: [],
                time_pricing: { ...entry.time_pricing, periods: [] },
              })"
              :options="billingModeOptions"
              class="components-admin-channel-pricing-entry-card__model-tag-input"
            />
          </div>
        </div>

        <!-- Token mode -->
        <div v-if="entry.billing_mode === 'token'">
          <!-- Default prices (fallback when no interval matches) -->
          <label class="components-admin-channel-pricing-entry-card__label-2">
            {{ t('admin.channels.form.defaultPrices') }}
            <span class="components-admin-channel-pricing-entry-card__text-6">$/MTok</span>
          </label>
          <div class="components-admin-channel-pricing-entry-card__panel-9">
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.inputPrice') }}</label>
              <input :value="entry.input_price" @input="emitField('input_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.outputPrice') }}</label>
              <input :value="entry.output_price" @input="emitField('output_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.cacheWrite5mPrice') }}</label>
              <input :value="entry.cache_write_price" @input="emitField('cache_write_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.cacheWrite1hPrice') }}</label>
              <input :value="entry.cache_write_1h_price" @input="emitField('cache_write_1h_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.cacheWrite12hPrice') }}</label>
              <input :value="entry.cache_write_12h_price" @input="emitField('cache_write_12h_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.cacheReadPrice') }}</label>
              <input :value="entry.cache_read_price" @input="emitField('cache_read_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.imageInputPrice') }}</label>
              <input :value="entry.image_input_price" @input="emitField('image_input_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.imageCacheReadPrice') }}</label>
              <input :value="entry.image_cache_read_price" @input="emitField('image_cache_read_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
            <div>
              <label class="components-admin-channel-pricing-entry-card__label-3">{{ t('admin.channels.form.imageTokenPrice') }}</label>
              <input :value="entry.image_output_price" @input="emitField('image_output_price', ($event.target as HTMLInputElement).value)"
                type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
            </div>
          </div>

          <!-- Token intervals (channel-only; group long-context uses official presets) -->
          <div v-if="!hideTokenIntervals" class="components-admin-channel-pricing-entry-card__panel-10">
            <div class="components-admin-channel-pricing-entry-card__panel-11">
              <label class="components-admin-channel-pricing-entry-card__label">
                {{ t('admin.channels.form.intervals') }}
                <span class="components-admin-channel-pricing-entry-card__text-6">(min, max]</span>
              </label>
              <button type="button" @click="addInterval" class="components-admin-channel-pricing-entry-card__action-2">
                + {{ t('admin.channels.form.addInterval') }}
              </button>
            </div>
            <div v-if="entry.intervals && entry.intervals.length > 0" class="components-admin-channel-pricing-entry-card__panel-12">
              <IntervalRow
                v-for="(iv, idx) in entry.intervals"
                :key="idx"
                :interval="iv"
                :mode="entry.billing_mode"
                @update="updateInterval(idx, $event)"
                @remove="removeInterval(idx)"
              />
            </div>
          </div>

          <TimePricingSection
            v-if="enableTimePricing"
            :model-value="entry.time_pricing"
            @update:model-value="emit('update', { ...entry, time_pricing: $event })"
          />
        </div>

        <!-- Per-request mode -->
        <div v-else-if="entry.billing_mode === 'per_request'">
          <!-- Default per-request price -->
          <label class="components-admin-channel-pricing-entry-card__label-2">
            {{ t('admin.channels.form.defaultPerRequestPrice') }}
            <span class="components-admin-channel-pricing-entry-card__text-6">$</span>
          </label>
          <div class="components-admin-channel-pricing-entry-card__panel-13">
            <input :value="entry.per_request_price" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field-2 input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
          </div>

          <!-- Tiers -->
          <div class="components-admin-channel-pricing-entry-card__panel-14">
            <label class="components-admin-channel-pricing-entry-card__label">
              {{ t('admin.channels.form.requestTiers') }}
            </label>
            <button type="button" @click="addInterval" class="components-admin-channel-pricing-entry-card__action-2">
              + {{ t('admin.channels.form.addTier') }}
            </button>
          </div>
          <div v-if="entry.intervals && entry.intervals.length > 0" class="components-admin-channel-pricing-entry-card__panel-12">
            <IntervalRow
              v-for="(iv, idx) in entry.intervals"
              :key="idx"
              :interval="iv"
              :mode="entry.billing_mode"
              @update="updateInterval(idx, $event)"
              @remove="removeInterval(idx)"
            />
          </div>
          <div v-else class="components-admin-channel-pricing-entry-card__panel-15">
            {{ t('admin.channels.form.noTiersYet') }}
          </div>
        </div>

        <!-- Image/video mode -->
        <div v-else-if="entry.billing_mode === 'image' || entry.billing_mode === 'video'">
          <!-- Default image price (per-request, same as per_request mode) -->
          <label class="components-admin-channel-pricing-entry-card__label-2">
            {{ entry.billing_mode === 'video' ? t('admin.channels.form.defaultVideoPrice') : t('admin.channels.form.defaultImagePrice') }}
            <span class="components-admin-channel-pricing-entry-card__text-6">$</span>
          </label>
          <div class="components-admin-channel-pricing-entry-card__panel-13">
            <input :value="entry.per_request_price" @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
              type="number" step="any" min="0" class="components-admin-channel-pricing-entry-card__field-2 input" :placeholder="t('admin.channels.form.pricePlaceholder')" />
          </div>

          <!-- Image tiers -->
          <div class="components-admin-channel-pricing-entry-card__panel-14">
            <label class="components-admin-channel-pricing-entry-card__label">
              {{ entry.billing_mode === 'video' ? t('admin.channels.form.videoTiers') : t('admin.channels.form.imageTiers') }}
            </label>
            <button type="button" @click="addMediaTier" class="components-admin-channel-pricing-entry-card__action-2">
              + {{ t('admin.channels.form.addTier') }}
            </button>
          </div>
          <div v-if="entry.intervals && entry.intervals.length > 0" class="components-admin-channel-pricing-entry-card__panel-12">
            <IntervalRow
              v-for="(iv, idx) in entry.intervals"
              :key="idx"
              :interval="iv"
              :mode="entry.billing_mode"
              @update="updateInterval(idx, $event)"
              @remove="removeInterval(idx)"
            />
          </div>
        </div>

        <div class="reasoning-pricing" data-testid="reasoning-effort-multipliers">
          <div class="reasoning-pricing__heading">
            <label class="reasoning-pricing__title">
              {{ t('admin.channels.form.reasoningEffortMultipliers') }}
            </label>
            <button
              v-if="Object.keys(entry.reasoning_effort_multipliers || {}).length"
              type="button"
              class="reasoning-pricing__clear"
              @click="emit('update', { ...entry, reasoning_effort_multipliers: {} })"
            >
              {{ t('admin.channels.form.clearReasoningEffortMultipliers') }}
            </button>
          </div>
          <label class="reasoning-pricing__inherit"><input type="checkbox" :checked="entry.reasoning_effort_multipliers == null" @change="emit('update', { ...entry, reasoning_effort_multipliers: ($event.target as HTMLInputElement).checked ? null : {} })" />{{ t('admin.channels.form.inheritReasoningEffortMultipliers') }}</label>
          <div v-if="entry.reasoning_effort_multipliers != null" class="reasoning-pricing__grid">
            <label v-for="effort in REASONING_EFFORT_LEVELS" :key="effort" class="reasoning-pricing__effort">
              {{ effort }}
              <input
                :value="entry.reasoning_effort_multipliers?.[effort]"
                :aria-label="t('admin.channels.form.reasoningEffortMultiplierLabel', { effort })"
                :aria-invalid="!isValidPositiveMultiplier(entry.reasoning_effort_multipliers?.[effort])"
                :data-reasoning-effort="effort"
                @input="updateReasoningEffortMultiplier(effort, ($event.target as HTMLInputElement).value)"
                type="number"
                step="any"
                min="0"
                class="input"
                :placeholder="t('admin.channels.form.reasoningEffortMultiplierDefault')"
              />
            </label>
          </div>
          <p v-if="reasoningEffortMultiplierError" role="alert" class="reasoning-pricing__error">
            {{ reasoningEffortMultiplierError }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import IntervalRow from './IntervalRow.vue'
import ModelTagInput from './ModelTagInput.vue'
import TimePricingSection from './TimePricingSection.vue'
import type { PricingFormEntry, IntervalFormEntry } from './types'
import { perTokenToMTok, getPlatformTagClass, isValidPositiveMultiplier, validateReasoningEffortMultipliers } from './types'
import { REASONING_EFFORT_LEVELS, type ReasoningEffortLevel } from '@/constants/channel'
import type { BillingMode } from '@/api/admin/channels'
import channelsAPI from '@/api/admin/channels'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  entry: PricingFormEntry
  platform?: string
  hideTokenIntervals?: boolean
  enableTimePricing?: boolean
}>(), {
  hideTokenIntervals: false,
  enableTimePricing: false,
})

const emit = defineEmits<{
  update: [entry: PricingFormEntry]
  remove: []
}>()

// Collapse state: entries with existing models default to collapsed
const collapsed = ref(props.entry.models.length > 0)

const billingModeOptions = computed(() => [
  { value: 'token', label: t('admin.channels.billingMode.token') },
  { value: 'per_request', label: t('admin.channels.billingMode.perRequest') },
  { value: 'image', label: t('admin.channels.billingMode.image') },
  { value: 'video', label: t('admin.channels.billingMode.video') }
])

const billingModeLabel = computed(() => {
  const opt = billingModeOptions.value.find(o => o.value === props.entry.billing_mode)
  return opt ? opt.label : props.entry.billing_mode
})

const reasoningEffortMultiplierError = computed(() =>
  validateReasoningEffortMultipliers(props.entry.reasoning_effort_multipliers, t)
)

function updateReasoningEffortMultiplier(effort: ReasoningEffortLevel, value: string) {
  const multipliers = { ...props.entry.reasoning_effort_multipliers }
  if (value === '') delete multipliers[effort]
  else multipliers[effort] = value
  emit('update', {
    ...props.entry,
    reasoning_effort_multipliers: multipliers,
  })
}

function emitField(field: keyof PricingFormEntry, value: string) {
  emit('update', { ...props.entry, [field]: value === '' ? null : value })
}

function addInterval() {
  const intervals = [...(props.entry.intervals || [])]
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    sort_order: intervals.length
  })
  emit('update', { ...props.entry, intervals })
}

function addMediaTier() {
  const intervals = [...(props.entry.intervals || [])]
  const labels = props.entry.billing_mode === 'video'
    ? ['480p', '720p', '1080p']
    : ['1K', '2K', '4K', 'HD']
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: labels[intervals.length] || '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    sort_order: intervals.length
  })
  emit('update', { ...props.entry, intervals })
}

function updateInterval(idx: number, updated: IntervalFormEntry) {
  const intervals = [...(props.entry.intervals || [])]
  intervals[idx] = updated
  emit('update', { ...props.entry, intervals })
}

function removeInterval(idx: number) {
  const intervals = [...(props.entry.intervals || [])]
  intervals.splice(idx, 1)
  emit('update', { ...props.entry, intervals })
}

async function onModelsUpdate(newModels: string[]) {
  const oldModels = props.entry.models
  emit('update', { ...props.entry, models: newModels })

  // 只在新增模型且当前无价格时自动填充
  const addedModels = newModels.filter(m => !oldModels.includes(m))
  if (addedModels.length === 0) return

  // 检查是否所有价格字段都为空
  const e = props.entry
  const hasPrice = e.input_price != null || e.output_price != null ||
                   e.cache_write_price != null || e.cache_write_1h_price != null || e.cache_write_12h_price != null || e.cache_read_price != null
  if (hasPrice) return

  // 查询第一个新增模型的默认价格
  try {
    const result = await channelsAPI.getModelDefaultPricing(addedModels[0])
    if (result.found) {
      emit('update', {
        ...props.entry,
        models: newModels,
        input_price: perTokenToMTok(result.input_price ?? null),
        output_price: perTokenToMTok(result.output_price ?? null),
        cache_write_price: perTokenToMTok(result.cache_write_price ?? null),
        cache_write_1h_price: perTokenToMTok(result.cache_write_1h_price ?? null),
        cache_write_12h_price: perTokenToMTok(result.cache_write_12h_price ?? null),
        cache_read_price: perTokenToMTok(result.cache_read_price ?? null),
        image_input_price: perTokenToMTok(result.image_input_price ?? null),
        image_cache_read_price: perTokenToMTok(result.image_cache_read_price ?? null),
        image_output_price: perTokenToMTok(result.image_output_price ?? null),
      })
    }
  } catch {
    // 查询失败不影响用户操作
  }
}
</script>

<style scoped>
.reasoning-pricing { margin-top: 12px; padding-top: 12px; border-top: 1px solid var(--color-border); }
.reasoning-pricing__heading { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.reasoning-pricing__title { font-size: var(--font-size-xs); font-weight: var(--font-weight-medium); color: var(--color-text-tertiary); }
.reasoning-pricing__clear { padding: 0; border: 0; background: transparent; font-size: var(--font-size-xs); color: var(--color-text-tertiary); cursor: pointer; }
.reasoning-pricing__clear:hover { color: var(--color-text-danger); }
.reasoning-pricing__inherit { display: flex; align-items: center; gap: 8px; margin: 8px 0; font-size: var(--font-size-xs); }
.reasoning-pricing__grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(90px, 1fr)); gap: 8px; }
.reasoning-pricing__grid input { width: 100%; min-width: 0; }
.reasoning-pricing__effort { display: flex; flex-direction: column; gap: 0.25rem; font-size: var(--font-size-xs); color: var(--color-text-tertiary); }
.reasoning-pricing__error { margin: 0.25rem 0 0; font-size: var(--font-size-xs); color: var(--color-text-danger); }
.collapsible-content {
  display: grid;
  grid-template-rows: 1fr;
  transition: grid-template-rows 0.25s ease;
}

.collapsible-content--collapsed {
  grid-template-rows: 0fr;
}

.collapsible-inner {
  overflow: hidden;
}

@media (min-width: 640px) {
  .components-admin-channel-pricing-entry-card__panel-9 {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (min-width: 1280px) {
  .components-admin-channel-pricing-entry-card__panel-9 {
    grid-template-columns: repeat(7, minmax(0, 1fr));
  }
}
</style>
