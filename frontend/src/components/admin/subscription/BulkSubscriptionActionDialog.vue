<template>
  <BaseDialog
    :show="show"
    :title="t('admin.subscriptions.bulk.' + currentAction)"
    width="normal"
    :close-on-escape="canClose"
    :show-close-button="canClose"
    @close="handleClose"
  >
    <form id="bulk-subscription-action-form" class="bulk-sub__form" novalidate @submit.prevent="submit">
      <div>
        <p class="bulk-sub__heading">
          {{ t('admin.subscriptions.bulk.confirmTargets', { count: targets.length }) }}
        </p>
        <ul class="bulk-sub__targets">
          <li v-for="subscription in targets" :key="subscription.id" class="bulk-sub__target">
            <div class="bulk-sub__email">
              {{ subscription.email || '#' + subscription.id }}
            </div>
            <div class="bulk-sub__meta">
              {{ subscription.group || t('admin.subscriptions.bulk.groupFallback', { id: subscription.groupId }) }}
              <span v-if="subscription.email" class="bulk-sub__id">#{{ subscription.id }}</span>
            </div>
          </li>
        </ul>
      </div>

      <fieldset :disabled="parametersLocked" class="bulk-sub__fieldset">
        <div v-if="currentAction === 'extend'">
          <label for="bulk-subscription-days" class="input-label">
            {{ t('admin.subscriptions.form.adjustDays') }}
          </label>
          <input
            id="bulk-subscription-days"
            v-model.number="days"
            type="number"
            min="-36500"
            max="36500"
            step="1"
            class="input"
            :placeholder="t('admin.subscriptions.adjustDaysPlaceholder')"
          />
          <p class="bulk-sub__hint">
            {{ t('admin.subscriptions.bulk.extendHint') }}
          </p>
        </div>

        <template v-else-if="currentAction === 'reset_quota'">
          <legend class="bulk-sub__legend">
            {{ t('admin.subscriptions.bulk.resetWindows') }}
          </legend>
          <div class="bulk-sub__windows">
            <label v-for="window in quotaWindows" :key="window" class="bulk-sub__check">
              <input
                v-model="windows[window]"
                :name="window"
                type="checkbox"
                class="bulk-sub__checkbox"
              />
              {{ t('admin.subscriptions.' + window) }}
            </label>
          </div>
          <p class="bulk-sub__hint">
            {{ t('admin.subscriptions.bulk.resetHint') }}
          </p>
        </template>

        <p v-else class="bulk-sub__warn">
          {{ t('admin.subscriptions.bulk.' + currentAction + 'Hint') }}
        </p>
      </fieldset>

      <p v-if="validationError && !parametersLocked" role="alert" class="bulk-sub__error">
        {{ validationError }}
      </p>

      <div v-if="requestError" role="alert" class="bulk-sub__alert">
        <p>{{ requestError }}</p>
        <p v-if="pendingOperation">{{ t('admin.subscriptions.bulk.retryHint') }}</p>
      </div>

      <div v-if="result" aria-live="polite" class="bulk-sub__result">
        <p class="bulk-sub__summary">
          {{ t('admin.subscriptions.bulk.result', { success: result.success_count, failed: result.failed_count }) }}
        </p>
        <ul v-if="failedResults.length" class="bulk-sub__failures">
          <li v-for="item in failedResults" :key="item.subscription_id" class="bulk-sub__alert">
            <p class="bulk-sub__fail-label">{{ failedTargetLabel(item.subscription_id) }}</p>
            <p class="bulk-sub__fail-msg">{{ item.error || t('admin.subscriptions.bulk.itemFailed') }}</p>
          </li>
        </ul>
      </div>
    </form>

    <template #footer>
      <div class="bulk-sub__footer">
        <button type="button" class="btn btn-secondary" :disabled="!canClose" @click="handleClose">
          {{ result ? t('common.close') : t('common.cancel') }}
        </button>
        <button
          v-if="!result"
          type="submit"
          form="bulk-subscription-action-form"
          :class="['btn', currentAction === 'revoke' ? 'btn-danger' : 'btn-primary']"
          :disabled="submitting || (!pendingOperation && !!validationError)"
        >
          {{ submitting ? t('common.processing') : pendingOperation ? t('admin.subscriptions.bulk.retry') : t('admin.subscriptions.bulk.confirm') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { SubscriptionBulkAction, SubscriptionBulkActionRequest, SubscriptionBulkActionResult } from '@/api/admin/subscriptions'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { UserSubscription } from '@/types'
import { completeBulkSubscriptionOperation, prepareBulkSubscriptionOperation, type BulkSubscriptionOperation } from './bulkSubscriptionOperation'

const props = defineProps<{
  show: boolean
  action: SubscriptionBulkAction
  subscriptions: UserSubscription[]
}>()

const emit = defineEmits<{
  close: []
  completed: [result: SubscriptionBulkActionResult]
}>()

const { t } = useI18n()
const quotaWindows = ['daily', 'weekly', 'monthly'] as const
const days = ref<number | string>(30)
const windows = reactive({ daily: true, weekly: true, monthly: true })
const submitting = ref(false)
const requestError = ref('')
const result = shallowRef<SubscriptionBulkActionResult | null>(null)
const pendingOperation = shallowRef<BulkSubscriptionOperation | null>(null)
const targets = ref<{ id: string; email?: string; group?: string; groupId: string }[]>([])
const submittedAction = ref<SubscriptionBulkAction | null>(null)

const currentAction = computed(() => submittedAction.value ?? props.action)
const parametersLocked = computed(() => submitting.value || !!pendingOperation.value || !!result.value)
const canClose = computed(() => !submitting.value)
const failedResults = computed(() => result.value?.results.filter(item => !item.success) ?? [])
const validationError = computed(() => {
  if (targets.value.length === 0) return t('admin.subscriptions.bulk.selectionRequired')
  if (targets.value.length > 100) return t('admin.subscriptions.bulk.selectionLimit')
  if (currentAction.value === 'extend') {
    const value = Number(days.value)
    if (!Number.isInteger(value) || value === 0 || Math.abs(value) > 36500) {
      return t('admin.subscriptions.bulk.invalidDays')
    }
  }
  if (currentAction.value === 'reset_quota' && !quotaWindows.some(window => windows[window])) {
    return t('admin.subscriptions.bulk.selectWindow')
  }
  return ''
})

watch(() => props.subscriptions, subscriptions => {
  if (parametersLocked.value) return
  targets.value = subscriptions.map(subscription => ({
    id: subscription.id,
    email: subscription.user?.email,
    group: subscription.group?.name,
    groupId: subscription.group_id
  }))
}, { immediate: true })

function handleClose() {
  if (canClose.value) emit('close')
}

function failedTargetLabel(id: string) {
  const target = targets.value.find(item => item.id === id)
  return target?.email ? target.email + ' · #' + id : '#' + id
}

async function submit() {
  if (submitting.value || result.value) return
  if (!pendingOperation.value) {
    if (validationError.value) return
    const request: SubscriptionBulkActionRequest = {
      subscription_ids: targets.value.map(subscription => subscription.id),
      action: props.action
    }
    if (request.action === 'extend') request.days = Number(days.value)
    if (request.action === 'reset_quota') Object.assign(request, { ...windows })
    pendingOperation.value = prepareBulkSubscriptionOperation(request)
    submittedAction.value = request.action
  }

  const operation = pendingOperation.value
  submitting.value = true
  requestError.value = ''
  try {
    result.value = await adminAPI.subscriptions.bulkAction(operation.request, operation.key)
    completeBulkSubscriptionOperation(operation)
    pendingOperation.value = null
    emit('completed', result.value)
  } catch (error: unknown) {
    const failure = error as { status?: number; message?: string; response?: { status?: number; data?: { message?: string } } }
    requestError.value = failure?.message || failure?.response?.data?.message || t('admin.subscriptions.bulk.requestFailed')
    const status = failure?.status ?? failure?.response?.status
    if (!operation.outcomeUncertain && status && status >= 400 && status < 500 && status !== 408 && status !== 409) {
      completeBulkSubscriptionOperation(operation)
      pendingOperation.value = null
      submittedAction.value = null
    } else {
      operation.outcomeUncertain = true
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped lang="scss">
.bulk-sub__form {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.bulk-sub__heading {
  margin: 0 0 0.5rem;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.bulk-sub__targets {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 12rem;
  overflow-y: auto;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
}

.bulk-sub__target {
  padding: 0.5rem 0.75rem;
  font-size: var(--font-size-sm);
  border-top: 1px solid var(--color-border-subtle);

  &:first-child {
    border-top: 0;
  }
}

.bulk-sub__email {
  word-break: break-all;
  color: var(--color-text-primary);
}

.bulk-sub__meta {
  word-break: break-word;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.bulk-sub__id {
  margin-left: 0.5rem;
}

.bulk-sub__fieldset {
  margin: 0;
  padding: 0;
  border: 0;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;

  &:disabled {
    opacity: 0.7;
  }
}

.bulk-sub__legend {
  padding: 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
}

.bulk-sub__windows {
  display: flex;
  flex-wrap: wrap;
  gap: 1.25rem;
}

.bulk-sub__check {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}

.bulk-sub__checkbox {
  width: 1rem;
  height: 1rem;
  accent-color: var(--theme-accent);
}

.bulk-sub__hint {
  margin: 0.25rem 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.bulk-sub__warn {
  margin: 0;
  padding: 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-warning-border);
  background: var(--glass-tint-warning);
  font-size: var(--font-size-sm);
  color: var(--color-text-warning);
}

.bulk-sub__error {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
}

.bulk-sub__alert {
  padding: 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-danger-border);
  background: var(--glass-tint-danger);
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
  display: flex;
  flex-direction: column;
  gap: 0.375rem;

  p {
    margin: 0;
  }
}

.bulk-sub__result {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.bulk-sub__summary {
  margin: 0;
  padding: 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--glass-bg-subtle);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.bulk-sub__failures {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 12rem;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.bulk-sub__fail-label {
  word-break: break-all;
  font-weight: var(--font-weight-medium);
}

.bulk-sub__fail-msg {
  word-break: break-word;
}

.bulk-sub__footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}
</style>
