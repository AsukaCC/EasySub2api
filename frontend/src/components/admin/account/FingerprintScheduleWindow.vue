<template>
  <fieldset class="fingerprint-window" :disabled="disabled">
    <legend class="fingerprint-label">{{ t('admin.accounts.fingerprint.dailyWindow', { timezone }) }}</legend>
    <div class="fingerprint-window-fields">
      <div>
        <label for="fingerprint-tests-per-day" class="fingerprint-label">{{ t('admin.accounts.fingerprint.testsPerDay') }}</label>
        <input id="fingerprint-tests-per-day" v-model.number="testsPerDay" class="input" type="number" min="1" :max="maxTestsPerDay" step="1" />
      </div>
      <div>
        <label for="fingerprint-start-hour" class="fingerprint-label">{{ t('admin.accounts.fingerprint.startHour') }}</label>
        <Select id="fingerprint-start-hour" v-model="startHour" :options="startHourOptions" :disabled="disabled" />
      </div>
      <div>
        <label for="fingerprint-end-hour" class="fingerprint-label">{{ t('admin.accounts.fingerprint.endHour') }}</label>
        <Select id="fingerprint-end-hour" v-model="endHour" :options="endHourOptions" :disabled="disabled" />
      </div>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import { fingerprintDailyLimit } from '@/api/admin/modelFingerprint'

defineProps<{ timezone: string; disabled: boolean }>()
const startHour = defineModel<string>('startHour', { required: true })
const endHour = defineModel<string>('endHour', { required: true })
const testsPerDay = defineModel<number>('testsPerDay', { required: true })
const { t } = useI18n()
const maxTestsPerDay = computed(() => fingerprintDailyLimit(startHour.value, endHour.value))
const hourOption = (hour: number) => ({ value: String(hour), label: `${String(hour).padStart(2, '0')}:00` })
const startHourOptions = Array.from({ length: 24 }, (_, hour) => hourOption(hour))
const endHourOptions = computed(() => Array.from({ length: 24 - Number(startHour.value) }, (_, index) => hourOption(Number(startHour.value) + index + 1)))
watch(startHour, value => {
  if (Number(endHour.value) <= Number(value)) endHour.value = String(Number(value) + 1)
}, { flush: 'sync' })
</script>

<style scoped>
.fingerprint-label { font-size: var(--font-size-sm); margin-bottom: -6px; }
.fingerprint-window { border: 0; padding: 0; margin: 0; min-width: 0; }
.fingerprint-window legend { margin-bottom: 8px; overflow-wrap: anywhere; }
.fingerprint-window-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.fingerprint-window-fields > div { display: grid; gap: 8px; min-width: 0; }
</style>
