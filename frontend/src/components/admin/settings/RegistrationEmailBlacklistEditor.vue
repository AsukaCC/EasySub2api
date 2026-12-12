<template>
  <div class="email-blacklist" data-testid="email-blacklist-editor">
    <div class="email-blacklist__header">
      <div class="email-blacklist__info">
        <label class="email-blacklist__title">
          {{ t('admin.settings.registration.emailBlacklist.title') }}
        </label>
        <p class="email-blacklist__hint">
          {{ t('admin.settings.registration.emailBlacklist.hint') }}
        </p>
        <p class="email-blacklist__summary" data-testid="email-blacklist-summary">
          <span v-if="loading" class="email-blacklist__muted">{{ t('common.loading') }}</span>
          <span v-else-if="loadError" class="email-blacklist__error">
            {{ t('admin.settings.registration.emailBlacklist.loadFailed') }}
            <button type="button" class="email-blacklist__retry" @click="load">{{ t('admin.settings.registration.emailBlacklist.retry') }}</button>
          </span>
          <span v-else class="email-blacklist__count">
            {{ t('admin.settings.registration.emailBlacklist.count', { count: formatCount(savedEmails.length) }) }}
          </span>
        </p>
      </div>
      <div class="email-blacklist__actions">
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="loading || loadError || savedEmails.length === 0 || checking"
          data-testid="email-blacklist-check"
          @click="checkRegisteredUsers(savedEmails)"
        >
          <Icon name="search" size="sm" />
          {{ t('admin.settings.registration.emailBlacklist.checkUsers') }}
        </button>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="loading || loadError || checking"
          data-testid="email-blacklist-edit"
          @click="openEditor"
        >
          {{ t('admin.settings.registration.emailBlacklist.edit') }}
        </button>
      </div>
    </div>

    <BaseDialog
      :show="editorOpen"
      :title="t('admin.settings.registration.emailBlacklist.editorTitle')"
      width="wide"
      :close-on-escape="false"
      @close="closeEditor"
    >
      <div class="email-blacklist__body">
        <section>
          <label class="email-blacklist__label" for="email-blacklist-bulk">
            {{ t('admin.settings.registration.emailBlacklist.bulkLabel') }}
          </label>
          <textarea
            id="email-blacklist-bulk"
            v-model="bulkInput"
            rows="5"
            class="input email-blacklist__textarea"
            :placeholder="t('admin.settings.registration.emailBlacklist.bulkPlaceholder')"
            data-testid="email-blacklist-bulk-input"
          />
          <div class="email-blacklist__bulk-bar">
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="!bulkInput.trim()"
              data-testid="email-blacklist-bulk-add"
              @click="addBulk"
            >
              <Icon name="plus" size="sm" />
              {{ t('admin.settings.registration.emailBlacklist.bulkAdd') }}
            </button>
            <span v-if="addResult" class="email-blacklist__add-res" data-testid="email-blacklist-add-result">
              {{
                t('admin.settings.registration.emailBlacklist.addResult', {
                  added: formatCount(addResult.added),
                  duplicates: formatCount(addResult.duplicates)
                })
              }}
            </span>
          </div>
          <p
            v-if="addResult && addResult.invalid.length > 0"
            class="email-blacklist__invalid"
            data-testid="email-blacklist-invalid"
          >
            {{
              t('admin.settings.registration.emailBlacklist.invalidResult', {
                count: formatCount(addResult.invalid.length),
                sample: invalidSample
              })
            }}
          </p>
        </section>

        <section>
          <div class="email-blacklist__toolbar">
            <div class="email-blacklist__label">
              {{ t('admin.settings.registration.emailBlacklist.listLabel', { count: formatCount(draft.length) }) }}
              <span
                v-if="pendingAdded > 0 || pendingRemoved > 0"
                class="email-blacklist__pending"
                data-testid="email-blacklist-pending"
              >
                {{
                  t('admin.settings.registration.emailBlacklist.pending', {
                    added: formatCount(pendingAdded),
                    removed: formatCount(pendingRemoved)
                  })
                }}
              </span>
            </div>
            <div class="email-blacklist__search">
              <input
                v-model="search"
                type="search"
                class="input email-blacklist__search-in"
                :placeholder="t('admin.settings.registration.emailBlacklist.searchPlaceholder')"
                data-testid="email-blacklist-search"
              />
              <button
                type="button"
                class="btn btn-secondary btn-sm email-blacklist__clear"
                :disabled="draft.length === 0"
                data-testid="email-blacklist-clear"
                @click="clearDraft"
              >
                {{ t('admin.settings.registration.emailBlacklist.clear') }}
              </button>
            </div>
          </div>

          <div class="email-blacklist__list-box">
            <p v-if="draft.length === 0" class="email-blacklist__empty">
              {{ t('admin.settings.registration.emailBlacklist.empty') }}
            </p>
            <p v-else-if="filtered.length === 0" class="email-blacklist__empty">
              {{ t('admin.settings.registration.emailBlacklist.noMatch') }}
            </p>
            <ul v-else class="email-blacklist__list">
              <li
                v-for="email in visible"
                :key="email"
                class="email-blacklist__row"
                data-testid="email-blacklist-row"
              >
                <span class="email-blacklist__email" :title="email">
                  {{ email }}
                  <span v-if="!savedSet.has(email)" class="email-blacklist__tag">
                    {{ t('admin.settings.registration.emailBlacklist.newTag') }}
                  </span>
                </span>
                <button
                  type="button"
                  class="email-blacklist__remove"
                  :title="t('admin.settings.registration.emailBlacklist.remove')"
                  :aria-label="t('admin.settings.registration.emailBlacklist.remove')"
                  @click="removeEmail(email)"
                >
                  <Icon name="x" size="sm" />
                </button>
              </li>
            </ul>
          </div>
          <p v-if="filtered.length > VISIBLE_LIMIT" class="email-blacklist__note">
            {{ t('admin.settings.registration.emailBlacklist.truncated', { limit: VISIBLE_LIMIT, total: formatCount(filtered.length) }) }}
          </p>
          <p v-if="draft.length > maxEntries" class="email-blacklist__too-many" data-testid="email-blacklist-too-many">
            {{ t('admin.settings.registration.emailBlacklist.tooMany', { max: formatCount(maxEntries) }) }}
          </p>
        </section>
      </div>

      <template #footer>
        <div class="email-blacklist__footer">
          <button type="button" class="btn btn-secondary" :disabled="saving" @click="closeEditor">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            :disabled="saving || !dirty || draft.length > maxEntries"
            data-testid="email-blacklist-save"
            @click="save"
          >
            {{ saving ? t('common.saving') : t('admin.settings.registration.emailBlacklist.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <ConfirmDialog
      :show="discardConfirmOpen"
      :title="t('admin.settings.registration.emailBlacklist.discardTitle')"
      :message="
        t('admin.settings.registration.emailBlacklist.discardMessage', {
          added: formatCount(pendingAdded),
          removed: formatCount(pendingRemoved)
        })
      "
      :confirm-text="t('admin.settings.registration.emailBlacklist.discardConfirm')"
      :cancel-text="t('admin.settings.registration.emailBlacklist.discardCancel')"
      danger
      @confirm="discardDraft"
      @cancel="discardConfirmOpen = false"
    />

    <BaseDialog
      :show="disableDialogOpen"
      :title="t('admin.settings.registration.emailBlacklist.disableTitle')"
      width="normal"
      :z-index="60"
      @close="closeDisableDialog"
    >
      <div class="email-blacklist__disable">
        <p class="email-blacklist__hint">
          {{ t('admin.settings.registration.emailBlacklist.disableMessage', { count: formatCount(matchedUsers.length) }) }}
        </p>
        <ul
          class="email-blacklist__users"
          data-testid="email-blacklist-matched-users"
        >
          <li v-for="user in matchedUsers" :key="user.id" class="email-blacklist__row">
            <span class="email-blacklist__email" :title="user.email">{{ user.email }}</span>
            <span class="email-blacklist__user-meta">
              <template v-if="user.username">{{ user.username }} · </template>#{{ user.id }}
            </span>
          </li>
        </ul>
      </div>
      <template #footer>
        <div class="email-blacklist__footer">
          <button type="button" class="btn btn-secondary" :disabled="disabling" @click="closeDisableDialog">
            {{ t('admin.settings.registration.emailBlacklist.disableLater') }}
          </button>
          <button
            type="button"
            class="btn btn-danger"
            :disabled="disabling"
            data-testid="email-blacklist-disable-confirm"
            @click="disableMatchedUsers"
          >
            {{ t('admin.settings.registration.emailBlacklist.disableConfirm', { count: formatCount(matchedUsers.length) }) }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api'
import type { BlacklistedEmailUser } from '@/api/admin/users'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { mergeIntoBlacklist, parseBlacklistInput } from '@/utils/registrationEmailBlacklist'

const VISIBLE_LIMIT = 200
const INVALID_SAMPLE_LIMIT = 10
const DISABLE_BATCH_SIZE = 1000

const { t, locale } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const loadError = ref(false)
const savedEmails = ref<string[]>([])
const maxEntries = ref(20000)

const editorOpen = ref(false)
const draft = ref<string[]>([])
const bulkInput = ref('')
const search = ref('')
const saving = ref(false)
const discardConfirmOpen = ref(false)
const addResult = ref<{ added: number; duplicates: number; invalid: string[] } | null>(null)

const checking = ref(false)
const disableDialogOpen = ref(false)
const disabling = ref(false)
const matchedUsers = ref<BlacklistedEmailUser[]>([])

const savedSet = computed(() => new Set(savedEmails.value))
const draftSet = computed(() => new Set(draft.value))
const pendingAdded = computed(() => draft.value.filter((email) => !savedSet.value.has(email)).length)
const pendingRemoved = computed(() => savedEmails.value.filter((email) => !draftSet.value.has(email)).length)
const dirty = computed(() => pendingAdded.value > 0 || pendingRemoved.value > 0)

const filtered = computed(() => {
  const keyword = search.value.trim().toLowerCase()
  if (!keyword) {
    return draft.value
  }
  return draft.value.filter((email) => email.includes(keyword))
})
const visible = computed(() => filtered.value.slice(0, VISIBLE_LIMIT))
const invalidSample = computed(() => {
  const invalid = addResult.value?.invalid ?? []
  const sample = invalid.slice(0, INVALID_SAMPLE_LIMIT).join(', ')
  return invalid.length > INVALID_SAMPLE_LIMIT ? `${sample} …` : sample
})

function formatCount(value: number): string {
  return value.toLocaleString(locale.value)
}

async function load() {
  loading.value = true
  loadError.value = false
  try {
    const result = await adminAPI.settings.getRegistrationEmailBlacklist()
    savedEmails.value = result.emails ?? []
    if (result.max > 0) {
      maxEntries.value = result.max
    }
  } catch (error) {
    loadError.value = true
    console.error('Failed to load registration email blacklist:', error)
  } finally {
    loading.value = false
  }
}

function openEditor() {
  draft.value = [...savedEmails.value]
  bulkInput.value = ''
  search.value = ''
  addResult.value = null
  editorOpen.value = true
}

function closeEditor() {
  if (saving.value) {
    return
  }
  if (dirty.value) {
    discardConfirmOpen.value = true
    return
  }
  editorOpen.value = false
}

function discardDraft() {
  discardConfirmOpen.value = false
  editorOpen.value = false
}

function addBulk() {
  const parsed = parseBlacklistInput(bulkInput.value)
  const merged = mergeIntoBlacklist(draft.value, parsed.valid)
  draft.value = merged.list
  addResult.value = {
    added: merged.added.length,
    duplicates: parsed.duplicates + merged.duplicates,
    invalid: parsed.invalid
  }
  bulkInput.value = parsed.invalid.join('\n')
  search.value = ''
}

function removeEmail(email: string) {
  draft.value = draft.value.filter((item) => item !== email)
}

function clearDraft() {
  draft.value = []
  search.value = ''
}

async function save() {
  saving.value = true
  let added: string[] = []
  try {
    const result = await adminAPI.settings.updateRegistrationEmailBlacklist(draft.value)
    savedEmails.value = result.emails ?? []
    added = result.added ?? []
    appStore.showSuccess(
      t('admin.settings.registration.emailBlacklist.saved', { count: formatCount(savedEmails.value.length) })
    )
    editorOpen.value = false
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
    return
  } finally {
    saving.value = false
  }
  if (added.length > 0) {
    await checkRegisteredUsers(added, { silentWhenNone: true })
  }
}

async function checkRegisteredUsers(emails: string[], options: { silentWhenNone?: boolean } = {}) {
  if (emails.length === 0) {
    return
  }
  checking.value = true
  try {
    const result = await adminAPI.users.findBlacklistedEmailUsers(emails)
    matchedUsers.value = result.items ?? []
    if (matchedUsers.value.length > 0) {
      disableDialogOpen.value = true
    } else if (!options.silentWhenNone) {
      appStore.showInfo(t('admin.settings.registration.emailBlacklist.noActiveMatches'))
    }
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    checking.value = false
  }
}

function closeDisableDialog() {
  if (disabling.value) {
    return
  }
  disableDialogOpen.value = false
}

// 分批提交；失败时弹窗只保留尚未提交的用户，重试从断点继续（已禁用的用户后端会跳过）。
async function disableMatchedUsers() {
  disabling.value = true
  let affected = 0
  try {
    while (matchedUsers.value.length > 0) {
      const batch = matchedUsers.value.slice(0, DISABLE_BATCH_SIZE)
      const result = await adminAPI.users.batchDisable(batch.map((user) => user.id))
      affected += result.affected
      matchedUsers.value = matchedUsers.value.slice(batch.length)
    }
    appStore.showSuccess(
      t('admin.settings.registration.emailBlacklist.disabled', { count: formatCount(affected) })
    )
    disableDialogOpen.value = false
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    disabling.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.email-blacklist {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: 1rem;
}

.email-blacklist__header {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;

  @media (min-width: 640px) {
    flex-direction: row;
    align-items: flex-start;
    justify-content: space-between;
  }
}

.email-blacklist__info {
  min-width: 0;
  flex: 1;
}

.email-blacklist__title {
  display: block;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.email-blacklist__hint {
  margin: 0.25rem 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.email-blacklist__summary {
  margin: 0.5rem 0 0;
  font-size: var(--font-size-sm);
}

.email-blacklist__muted {
  color: var(--color-text-tertiary);
}

.email-blacklist__count {
  color: var(--color-text-secondary);
}

.email-blacklist__error {
  color: var(--color-text-danger);
}

.email-blacklist__retry {
  margin-left: 0.5rem;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  text-decoration: underline;
  cursor: pointer;
}

.email-blacklist__actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.5rem;
}

.email-blacklist__body {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.email-blacklist__label {
  display: block;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
}

.email-blacklist__textarea {
  margin-top: 0.5rem;
  width: 100%;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-sm);
}

.email-blacklist__bulk-bar {
  margin-top: 0.5rem;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}

.email-blacklist__add-res {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.email-blacklist__invalid {
  margin: 0.5rem 0 0;
  word-break: break-all;
  font-size: var(--font-size-sm);
  color: var(--color-text-warning);
}

.email-blacklist__toolbar {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;

  @media (min-width: 640px) {
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
  }
}

.email-blacklist__pending {
  margin-left: 0.5rem;
  font-weight: var(--font-weight-normal);
  color: var(--color-text-brand);
}

.email-blacklist__search {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.email-blacklist__search-in {
  width: 100%;
  font-size: var(--font-size-sm);

  @media (min-width: 640px) {
    width: 16rem;
  }
}

.email-blacklist__clear {
  flex-shrink: 0;
}

.email-blacklist__list-box {
  margin-top: 0.5rem;
  max-height: 20rem;
  overflow-y: auto;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
}

.email-blacklist__empty {
  margin: 0;
  padding: 1rem;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.email-blacklist__list,
.email-blacklist__users {
  margin: 0;
  padding: 0;
  list-style: none;
}

.email-blacklist__users {
  max-height: 18rem;
  overflow-y: auto;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
}

.email-blacklist__row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.375rem 0.75rem;
  border-top: 1px solid var(--color-border-subtle);

  &:first-child {
    border-top: 0;
  }
}

.email-blacklist__email {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.email-blacklist__tag {
  margin-left: 0.5rem;
  padding: 0.125rem 0.375rem;
  border-radius: var(--radius-xs);
  background: var(--glass-tint-brand);
  font-family: inherit;
  font-size: var(--font-size-xs);
  color: var(--color-text-brand);
}

.email-blacklist__remove {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  padding: 0.25rem;
  border: 0;
  border-radius: var(--radius-xs);
  background: transparent;
  color: var(--color-icon-muted);
  cursor: pointer;

  &:hover {
    background: var(--glass-tint-danger);
    color: var(--color-text-danger);
  }
}

.email-blacklist__note {
  margin: 0.5rem 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.email-blacklist__too-many {
  margin: 0.5rem 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
}

.email-blacklist__footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}

.email-blacklist__disable {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.email-blacklist__user-meta {
  flex-shrink: 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}
</style>
