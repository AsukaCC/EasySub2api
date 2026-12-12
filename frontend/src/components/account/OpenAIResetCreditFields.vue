<template>
  <div class="reset-options">
    <label class="input-label">
      <input v-model="options.enabled" type="checkbox" />
      {{ t('admin.accounts.openai.autoResetCredit') }}
    </label>
    <template v-if="options.enabled">
      <p>{{ t('admin.accounts.openai.autoResetCreditDesc') }}</p>
      <div v-for="item in windows" :key="item.key" class="reset-window">
        <label>
          <input v-model="options[item.key]" type="checkbox" :disabled="!options[item.other]" />
          {{ t(`admin.accounts.openai.${item.label}`) }}
        </label>
        <input
          v-model.number="options[item.threshold]"
          class="input"
          type="number"
          min="0.1"
          max="100"
          step="0.1"
          required
          :disabled="!options[item.key]"
          :aria-label="t(`admin.accounts.openai.${item.label}`)"
          @change="normalize(item.threshold)"
        />
        <span>%</span>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ResetCreditOptions } from './openaiResetCredit'

const { t } = useI18n()
const options = defineModel<ResetCreditOptions>({ required: true })
const windows = [
  { key: 'use5h', other: 'use7d', threshold: 'threshold5h', label: 'resetCredit5h' },
  { key: 'use7d', other: 'use5h', threshold: 'threshold7d', label: 'resetCredit7d' }
] as const

function normalize(key: 'threshold5h' | 'threshold7d') {
  const value = options.value[key]
  options.value[key] = Number.isFinite(value) ? Math.min(100, Math.max(0.1, value)) : 100
}
</script>

<style scoped>
.reset-options { display: grid; gap: 0.625rem; }
.reset-options label { display: flex; align-items: center; gap: 0.5rem; margin: 0; }
.reset-options p { font-size: var(--font-size-sm); color: var(--color-text-secondary); }
.reset-window { display: grid; align-items: center; grid-template-columns: 1fr 6rem auto; gap: 0.5rem; }
</style>
