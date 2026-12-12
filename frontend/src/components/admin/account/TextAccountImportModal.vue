<template>
  <BaseDialog :show="true" :title="t('admin.accounts.textImport.title')" width="normal" @close="close">
    <form id="text-account-import" class="text-import" @submit.prevent="submit">
      <div>
        <span class="input-label">{{ t('admin.accounts.platform') }}</span>
        <Select v-model="platform" :options="platforms" :aria-label="t('admin.accounts.platform')" :disabled="saving" />
      </div>
      <div>
        <label class="input-label" for="text-account-lines">{{ t('admin.accounts.textImport.lines') }}</label>
        <textarea
          id="text-account-lines" v-model="text" class="input" rows="8" wrap="off"
          :placeholder="t('admin.accounts.textImport.example')" :disabled="saving"
          autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false"
        />
        <p class="input-hint">{{ t('admin.accounts.textImport.hint') }}</p>
      </div>
      <div v-if="count > 100 || errors.length || failed" role="alert" class="issues">
        <p v-if="count > 100">{{ t('admin.accounts.textImport.limit') }}</p>
        <p v-if="failed">{{ t('admin.accounts.textImport.failed') }}</p>
        <p v-if="partial">{{ t('admin.accounts.textImport.partial') }}</p>
        <p v-for="error in errors" :key="error.line">
          {{ t('admin.accounts.textImport.line', { line: error.line }) }}
          {{ t(`admin.accounts.textImport.${error.reason}`) }}
        </p>
      </div>
    </form>
    <template #footer>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="close">{{ t('common.cancel') }}</button>
      <button type="submit" form="text-account-import" class="btn btn-primary" :disabled="!canSubmit">
        {{ saving ? t('admin.accounts.dataImporting') : t('admin.accounts.textImport.submit', { count }) }}
      </button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import { importLoginCredentials, type LoginImportResult } from '@/api/admin/accountLogin'
import { accountPlatformOptions, isAccountPlatform } from '@/utils/accountPlatforms'
import { useAppStore } from '@/stores/app'
import type { AccountPlatform } from '@/types'

const emit = defineEmits<{ close: []; imported: [] }>()
const { t } = useI18n()
const app = useAppStore()
const platforms = computed(() => accountPlatformOptions(t))
const platform = ref<AccountPlatform | null>(null)
const text = ref('')
const saving = ref(false)
const errors = ref<LoginImportResult['errors']>([])
const partial = ref(false)
const failed = ref(false)
const count = computed(() => text.value.split('\n').filter(line => line.trim()).length)
const canSubmit = computed(() => !saving.value && platform.value && count.value > 0 && count.value <= 100)
let retryKey = ''

watch([text, platform], () => {
  retryKey = ''
  errors.value = []
  partial.value = failed.value = false
}, { flush: 'sync' })

function close() {
  if (!saving.value) emit('close')
}

async function submit() {
  if (!canSubmit.value || !isAccountPlatform(platform.value)) return
  saving.value = true
  failed.value = false
  retryKey ||= globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`
  try {
    const result = await importLoginCredentials(platform.value, text.value, retryKey)
    retryKey = ''
    if (result.created) {
      app.showSuccess(t('admin.accounts.textImport.success', { count: result.created }))
      emit('imported')
    }
    if (!result.errors.length) {
      emit('close')
      return
    }
    if (result.created) {
      const lines = text.value.split('\n')
      text.value = result.errors.map(error => lines[error.line - 1]).join('\n')
      partial.value = true
    }
    errors.value = result.errors
  } catch {
    failed.value = true
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.text-import { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1rem; }
textarea { font-family: monospace; resize: vertical; }
.issues { max-height: 9rem; overflow: auto; color: var(--color-text-danger); font-size: var(--font-size-sm); }
</style>
