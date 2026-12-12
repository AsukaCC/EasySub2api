<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { OPENAI_IMAGE_SIZE_TIERS, normalizeOpenAIImageSizeTiers, type OpenAIImageSizeTier } from './openaiImageSizeTiers'

const props = defineProps<{
  disabled?: boolean
  hideLabel?: boolean
  testIdPrefix?: string
}>()
const model = defineModel<OpenAIImageSizeTier[]>({ default: () => [...OPENAI_IMAGE_SIZE_TIERS] })
const { t } = useI18n()

const isLastSelected = (tier: OpenAIImageSizeTier) => model.value.length === 1 && model.value[0] === tier

const toggleTier = (tier: OpenAIImageSizeTier, event: Event) => {
  const input = event.target as HTMLInputElement
  if (!input.checked && isLastSelected(tier)) {
    input.checked = true
    return
  }
  const next = input.checked ? [...model.value, tier] : model.value.filter(item => item !== tier)
  model.value = normalizeOpenAIImageSizeTiers(next)
}

const testId = (tier: OpenAIImageSizeTier) => `${props.testIdPrefix ?? 'openai-image-size-tier'}-${tier}`
</script>

<template>
  <div class="img-size-tiers">
    <label v-if="!hideLabel" class="input-label">{{ t('admin.accounts.openai.imageSizeTiers') }}</label>
    <div class="img-size-tiers__grid">
      <label
        v-for="tier in OPENAI_IMAGE_SIZE_TIERS"
        :key="tier"
        class="img-size-tiers__item"
        :class="{ 'img-size-tiers__item--off': disabled }"
        :title="isLastSelected(tier) ? t('admin.accounts.openai.imageSizeTiersAtLeastOne') : undefined"
      >
        <input
          type="checkbox"
          class="img-size-tiers__check"
          :data-testid="testId(tier)"
          :checked="model.includes(tier)"
          :disabled="disabled"
          @change="toggleTier(tier, $event)"
        />
        <span class="img-size-tiers__label">{{ tier }}</span>
      </label>
    </div>
    <p class="input-hint">{{ t('admin.accounts.openai.imageSizeTiersDesc') }}</p>
  </div>
</template>

<style scoped lang="scss">
.img-size-tiers__grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.5rem;
}

.img-size-tiers__item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  font-size: var(--font-size-sm);
  cursor: pointer;
}

.img-size-tiers__item--off {
  cursor: not-allowed;
  opacity: 0.6;
}

.img-size-tiers__check {
  width: 1rem;
  height: 1rem;
  accent-color: var(--theme-accent);
}

.img-size-tiers__label {
  color: var(--color-text-secondary);
}
</style>
