<template>
  <BaseDialog :show="true" :title="t('admin.accounts.fingerprint.bulk.title')" width="normal"
    :show-close-button="!saving" :close-on-escape="!saving" :close-on-click-outside="!saving" @close="close">
    <div class="bulk-fingerprint">
      <strong>{{ t('admin.accounts.bulkActions.selected', { count: targets.length }) }}</strong>
      <template v-if="!results.length && !saving">
        <div class="modes">
          <label><input v-model="mode" type="radio" value="enable" /> {{ t('admin.accounts.fingerprint.bulk.enable') }}</label>
          <label><input v-model="mode" type="radio" value="disable" /> {{ t('admin.accounts.fingerprint.bulk.disable') }}</label>
        </div>
        <p v-if="mode === 'disable'" class="input-hint">{{ t('admin.accounts.fingerprint.bulk.keepOptions') }}</p>
        <template v-else>
          <p class="input-hint">{{ t('admin.accounts.fingerprint.bulk.hint') }}</p>
          <label class="input-label">{{ t('admin.accounts.fingerprint.bulk.reference') }}</label>
          <Select v-model="reference" :options="targets" value-key="id" label-key="name" searchable />
          <label class="input-label">{{ t('admin.accounts.fingerprint.apiKey') }}</label>
          <Select v-model="keyId" :options="keys" value-key="id" label-key="name" searchable :disabled="loadingKeys" />
          <p v-if="keyError" role="alert">{{ t('admin.accounts.fingerprint.keysFailed') }}</p>
          <p v-else-if="!loadingKeys && !keys.length" class="input-hint">{{ t('admin.accounts.fingerprint.noKeys') }}</p>
          <label class="input-label">{{ t('admin.accounts.fingerprint.protocol') }}</label>
          <Select v-model="protocol" :options="protocols" />
          <label class="input-label">{{ t('admin.accounts.selectTestModel') }}</label>
          <Select v-model="modelId" :options="models" value-key="id" label-key="display_name" searchable
            :disabled="!keyId || loadingModels" :placeholder="loadingModels ? t('common.loading') : t('admin.accounts.selectTestModel')" />
          <p v-if="modelError" role="alert">{{ modelError }}</p>
          <p v-else-if="keyId && !loadingModels && !models.length" class="input-hint">{{ t('admin.accounts.fingerprint.noModels') }}</p>
          <button v-if="modelError || keyError" type="button" class="btn btn-secondary btn-sm" @click="keyError ? keyRetry++ : modelRetry++">{{ t('common.retry') }}</button>
          <label class="input-label">{{ t('admin.accounts.fingerprint.effort') }}</label>
          <Select v-model="effort" :options="efforts" :disabled="!modelId" />
          <FingerprintScheduleWindow v-model:start-hour="startHour" v-model:end-hour="endHour"
            v-model:tests-per-day="testsPerDay" :timezone="timezone" :disabled="false" />
          <p v-if="!validFrequency" role="alert">{{ t('admin.accounts.fingerprint.invalidFrequency', { max: limit }) }}</p>
          <p class="input-hint">{{ t('admin.accounts.fingerprint.samples') }}</p>
        </template>
      </template>
      <template v-else>
        <p role="status">{{ t('admin.accounts.fingerprint.bulk.progress', { success: results.length - failures, failed: failures, total: targets.length }) }}</p>
        <ul class="results">
          <li v-for="row in results" :key="row.id" :class="{ failed: row.error }">
            {{ row.name }} · {{ row.error || t('admin.accounts.fingerprint.bulk.done') }}
          </li>
        </ul>
      </template>
    </div>
    <template #footer>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="close">{{ t('common.close') }}</button>
      <button v-if="!results.length || saving" type="button" class="btn btn-primary" :disabled="!canApply" @click="apply">
        {{ saving ? t('common.loading') : t('admin.accounts.fingerprint.bulk.apply', { count: targets.length }) }}
      </button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import FingerprintScheduleWindow from './FingerprintScheduleWindow.vue'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  fingerprintDailyLimit, getFingerprintKeys, getFingerprintModels, getFingerprintSchedule, setFingerprintSchedule,
  type FingerprintKey, type FingerprintModel, type FingerprintProtocol, type FingerprintSchedule
} from '@/api/admin/modelFingerprint'

type Target = { id: string; name: string }
const props = defineProps<{ targets: Target[] }>()
const emit = defineEmits<{ close: []; saved: [ids: string[]] }>()
const { t } = useI18n()
const mode = ref<'enable' | 'disable'>('enable')
const reference = ref(props.targets[0]?.id || '')
const keys = ref<FingerprintKey[]>([])
const keyId = ref('')
const loadingKeys = ref(false)
const keyError = ref(false)
const keyRetry = ref(0)
const modelRetry = ref(0)
const models = ref<FingerprintModel[]>([])
const modelId = ref('')
const loadingModels = ref(false)
const modelError = ref('')
const protocol = ref<FingerprintProtocol>('auto')
const protocols = computed(() => [
  { value: 'auto', label: t('admin.accounts.fingerprint.autoProtocol') },
  { value: 'chat', label: 'OpenAI Chat Completions' },
  { value: 'anthropic', label: 'Anthropic Messages' }
])
const effort = ref('')
const efforts = computed(() => [
  { value: '', label: t('admin.accounts.fingerprint.defaultEffort') },
  ...(models.value.find(model => model.id === modelId.value)?.reasoning_levels || []).map(value => ({ value, label: value }))
])
const startHour = ref('0')
const endHour = ref('24')
const timezone = 'Asia/Shanghai'
const testsPerDay = ref(24)
const limit = computed(() => fingerprintDailyLimit(startHour.value, endHour.value))
const validFrequency = computed(() => Number.isInteger(testsPerDay.value) && testsPerDay.value >= 1 && testsPerDay.value <= limit.value)
const saving = ref(false)
const results = ref<(Target & { error?: string })[]>([])
const failures = ref(0)
const canApply = computed(() => !saving.value && !results.value.length && props.targets.length > 0 &&
  (mode.value === 'disable' || (validFrequency.value && keyId.value && modelId.value && !loadingKeys.value && !loadingModels.value)))
const errors = computed(() => ({
  UNSUPPORTED_FINGERPRINT_ACCOUNT: t('admin.accounts.fingerprint.unsupportedAccount'),
  FINGERPRINT_API_KEY_PLATFORM: t('admin.accounts.fingerprint.bulk.groupMismatch'),
  INVALID_MODEL: t('admin.accounts.fingerprint.bulk.modelMismatch'),
  INVALID_REASONING_EFFORT: t('admin.accounts.fingerprint.bulk.effortMismatch'),
  INVALID_PROTOCOL: t('admin.accounts.fingerprint.bulk.protocolMismatch')
}))

watch([reference, keyRetry], async ([id], _, onCleanup) => {
  let stale = false
  onCleanup(() => { stale = true })
  keyId.value = ''
  keys.value = []
  keyError.value = false
  protocol.value = 'auto'
  if (!id) return
  loadingKeys.value = true
  try {
    const items = await getFingerprintKeys(id)
    if (!stale) keys.value = items
  } catch { if (!stale) keyError.value = true }
  finally { if (!stale) loadingKeys.value = false }
}, { immediate: true })

watch([keyId, modelRetry], async ([key], _, onCleanup) => {
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  modelId.value = ''
  models.value = []
  modelError.value = ''
  loadingModels.value = Boolean(key)
  if (!key) return
  try {
    const items = await getFingerprintModels(reference.value, key, controller.signal)
    if (!controller.signal.aborted) models.value = items
  } catch (err) {
    if (!controller.signal.aborted) modelError.value = extractApiErrorMessage(err, t('admin.accounts.fingerprint.loadFailed'), errors.value)
  } finally { if (!controller.signal.aborted) loadingModels.value = false }
})
watch(modelId, () => { effort.value = '' })

function close() {
  if (!saving.value) emit('close')
}

async function apply() {
  if (!canApply.value) return
  saving.value = true
  const schedule: FingerprintSchedule = {
    enabled: mode.value === 'enable', tests_per_day: testsPerDay.value,
    time_window: { start_hour: Number(startHour.value), end_hour: Number(endHour.value), timezone },
    options: { api_key_id: keyId.value, model_id: modelId.value, protocol: protocol.value, reasoning_effort: effort.value }
  }
  // The regular schedule endpoint validates the key, group, protocol and model for each account.
  const queue = props.targets.values()
  const saved: string[] = []
  async function worker() {
    for (const target of queue) {
      try {
        if (schedule.enabled) {
          await setFingerprintSchedule(target.id, schedule)
        } else {
          const current = await getFingerprintSchedule(target.id)
          if (current.enabled) await setFingerprintSchedule(target.id, { ...current, enabled: false })
        }
        saved.push(target.id)
        results.value.push(target)
      } catch (err) {
        failures.value++
        results.value.push({ ...target, error: extractApiErrorMessage(err, t('admin.accounts.fingerprint.scheduleFailed'), errors.value) })
      }
    }
  }
  try {
    await Promise.all(Array.from({ length: Math.min(4, props.targets.length) }, worker))
    emit('saved', saved)
  } finally { saving.value = false }
}
</script>

<style scoped>
.bulk-fingerprint { display: grid; gap: 10px; min-width: 0; }
.bulk-fingerprint .input-label { margin-bottom: -4px; }
.modes { display: flex; flex-wrap: wrap; gap: 8px 20px; }
.modes label { display: flex; align-items: center; gap: 6px; }
.results { max-height: 45vh; overflow: auto; overflow-wrap: anywhere; font-size: var(--font-size-sm); }
.results li { padding: 6px 0; }
.failed, [role="alert"] { color: var(--color-text-danger); }
</style>
