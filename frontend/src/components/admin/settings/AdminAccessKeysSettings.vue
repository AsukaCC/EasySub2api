<template>
  <section class="card access-keys" :aria-label="t('adminAccessKeys.title')">
    <div class="card-header access-keys__header">
      <h2 class="access-keys__title">{{ t('adminAccessKeys.title') }}</h2>
      <p class="access-keys__hint">{{ t('adminAccessKeys.authorizationHint') }}</p>
    </div>
    <div class="card-body access-keys__body">
    <p class="access-keys__banner">{{ t('adminAccessKeys.sharedAccountWarning') }}</p>
    <p v-if="error" role="alert" class="access-keys__error">{{ error }}</p>
    <p v-if="notice" role="status" class="access-keys__notice">{{ notice }}</p>
    <div v-if="secret" class="access-keys__secret">
      <p class="access-keys__secret-text">{{ t('adminAccessKeys.secretWarning') }}</p>
      <code class="access-keys__secret-code">{{ secret }}</code>
      <div class="access-keys__actions">
        <button type="button" class="btn btn-secondary btn-sm" @click="copySecret">{{ t('adminAccessKeys.copySecret') }}</button>
        <button type="button" data-test="dismiss-secret" class="btn btn-secondary btn-sm" @click="secret = ''">{{ t('adminAccessKeys.dismissSecret') }}</button>
      </div>
    </div>
    <div class="access-keys__actions">
      <button type="button" data-test="create" class="btn btn-primary" :disabled="busy || loading || !loaded" @click="edit()">{{ t('adminAccessKeys.create') }}</button>
      <button type="button" class="btn btn-secondary" :disabled="busy || loading" @click="load">{{ t('adminAccessKeys.refresh') }}</button>
    </div>
    <p v-if="loading" class="access-keys__loading">{{ t('adminAccessKeys.loading') }}</p>
    <div v-for="item in items" :key="item.id" class="access-keys__item">
      <p class="access-keys__item-title">{{ item.name }} <code class="access-keys__prefix">{{ item.key_prefix }}…</code> · {{ status(item) }}</p>
      <p class="access-keys__item-meta">{{ item.description || t('adminAccessKeys.noDescription') }} · {{ t('adminAccessKeys.expires', { value: item.expires_at || t('adminAccessKeys.never') }) }}</p>
      <p class="access-keys__item-meta">{{ t('adminAccessKeys.lastUsed', { value: item.last_used_at || t('adminAccessKeys.neverUsed') }) }} {{ item.last_used_ip }}</p>
      <div class="access-keys__summary" :aria-label="t('adminAccessKeys.summaryLabel')">
        <p v-if="item.policy.full_access" class="access-keys__danger-text">{{ t('adminAccessKeys.fullAccessLabel') }}</p>
        <p class="access-keys__item-meta">{{ t('adminAccessKeys.summary', { globals: item.policy.global_permissions.length, rules: item.policy.rules.length }) }}</p>
        <p v-for="(rule, index) in item.policy.rules" :key="index" class="access-keys__item-meta">{{ t('adminAccessKeys.ruleLine', { index: index + 1, summary: ruleSummary(rule) }) }}</p>
      </div>
      <div v-if="!item.revoked_at" class="access-keys__actions">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="edit(item)">{{ t('adminAccessKeys.editPermissions') }}</button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="toggle(item)">{{ item.enabled ? t('adminAccessKeys.disable') : t('adminAccessKeys.enable') }}</button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="busy" @click="rotateKey(item)">{{ t('adminAccessKeys.rotate') }}</button>
        <button type="button" class="btn btn-secondary btn-sm access-keys__danger-btn" :disabled="busy" @click="revokeKey(item)">{{ t('adminAccessKeys.revoke') }}</button>
      </div>
      <div v-else class="access-keys__actions">
        <button type="button" class="btn btn-secondary btn-sm access-keys__danger-btn" :disabled="busy" @click="deleteRecord(item)">{{ t('adminAccessKeys.deleteRecord') }}</button>
      </div>
    </div>
    <div v-if="draft" class="access-keys__draft">
      <h3 class="access-keys__draft-title">{{ editingID ? t('adminAccessKeys.editTitle') : t('adminAccessKeys.createTitle') }}</h3>
      <label class="access-keys__field">{{ t('adminAccessKeys.name') }}<input v-model="draft.name" data-test="name" class="input" maxlength="100" /></label>
      <label class="access-keys__field">{{ t('adminAccessKeys.description') }}<textarea v-model="draft.description" class="input" maxlength="1000" /></label>
      <label class="access-keys__field">{{ t('adminAccessKeys.expiration') }}<input v-model="expiration" type="datetime-local" class="input" /></label>
      <label class="access-keys__field">{{ t('adminAccessKeys.allowedIps') }}<textarea v-model="ips" class="input" placeholder="192.0.2.1&#10;2001:db8::/32" /></label>
      <label class="access-keys__check"><input v-model="draft.enabled" type="checkbox" />{{ t('adminAccessKeys.enabled') }}</label>
      <div class="access-keys__danger-box">
        <label class="access-keys__check"><input data-test="full-access" type="checkbox" :checked="draft.policy.full_access || fullAccessPrompt" :disabled="busy" @change="changeFullAccess" />{{ t('adminAccessKeys.fullAccessLabel') }}</label>
        <p class="access-keys__danger-hint">{{ t('adminAccessKeys.fullAccessWarning') }}</p>
        <p v-if="draft.policy.full_access" class="access-keys__item-meta">{{ t('adminAccessKeys.rulesSuspended') }}</p>
      </div>
      <fieldset :disabled="busy || !!draft.policy.full_access" class="access-keys__fieldset">
      <fieldset v-for="(rule, index) in draft.policy.rules" :key="index" class="access-keys__rule">
        <legend class="access-keys__legend">{{ t('adminAccessKeys.ruleLegend', { index: index + 1 }) }}</legend>
        <label class="access-keys__check"><input v-model="rule.all_groups" type="checkbox" />{{ t('adminAccessKeys.allGroups') }}</label>
        <label class="access-keys__field">{{ t('adminAccessKeys.groups') }}<select v-model="rule.group_ids" :data-test="`groups-${index}`" multiple class="input access-keys__multiselect" :disabled="rule.all_groups"><option v-for="group in groups" :key="group.id" :value="group.id">{{ group.name }}</option></select></label>
        <label class="access-keys__check"><input v-model="rule.include_ungrouped" type="checkbox" />{{ t('adminAccessKeys.includeUngrouped') }}</label>
        <div class="access-keys__group">
          <p class="access-keys__section-label">{{ t('adminAccessKeys.accountTypes') }}</p>
          <div class="access-keys__check-row"><label v-for="type in accountTypes" :key="type" class="access-keys__check"><input v-model="rule.account_types" type="checkbox" :value="type" />{{ type }}</label></div>
        </div>
        <label class="access-keys__field">{{ t('adminAccessKeys.platforms') }}<select v-model="rule.platforms" multiple class="input access-keys__multiselect"><option v-for="platform in CONCRETE_PLATFORM_OPTIONS" :key="platform.value" :value="platform.value">{{ platform.label }}</option></select></label>
        <div class="access-keys__group">
          <p class="access-keys__section-label">{{ t('adminAccessKeys.accountOperations') }}</p>
          <div class="access-keys__perm-grid"><label v-for="permission in accountPermissions" :key="permission.id" class="access-keys__check"><input v-model="rule.permissions" type="checkbox" :value="permission.id" /><span>{{ permissionLabel(permission) }} <span class="access-keys__perm-id">{{ permission.id }}</span></span></label></div>
        </div>
        <div v-if="groupPermissions.length" class="access-keys__warn-box">
          <p class="access-keys__section-label">{{ t('adminAccessKeys.groupOperations') }}</p>
          <p class="access-keys__warn-hint">{{ t('adminAccessKeys.modelAllowlistHint') }}</p>
          <div class="access-keys__perm-grid"><label v-for="permission in groupPermissions" :key="permission.id" class="access-keys__check"><input v-model="rule.permissions" type="checkbox" :value="permission.id" /><span>{{ permissionLabel(permission) }} <span class="access-keys__perm-id">{{ permission.id }}</span></span></label></div>
        </div>
        <div class="access-keys__actions">
          <button type="button" class="btn btn-secondary btn-sm" @click="draft.policy.rules.splice(index, 1)">{{ t('adminAccessKeys.removeRule') }}</button>
        </div>
      </fieldset>
      <div class="access-keys__actions">
        <button type="button" data-test="add-rule" class="btn btn-secondary btn-sm" @click="draft.policy.rules.push(emptyRule())">{{ t('adminAccessKeys.addRule') }}</button>
      </div>
      <fieldset class="access-keys__rule access-keys__rule--warn">
        <legend class="access-keys__legend">{{ t('adminAccessKeys.globalPermissions') }}</legend>
        <fieldset v-for="category in globalCategories" :key="category.name" class="access-keys__category">
          <legend class="access-keys__legend">{{ category.name }}</legend>
          <div class="access-keys__perm-grid">
            <label v-for="permission in category.permissions" :key="permission.id" class="access-keys__check"><input v-model="draft.policy.global_permissions" type="checkbox" :value="permission.id" /><span>{{ permissionLabel(permission) }} <span class="access-keys__perm-id">{{ permission.id }}</span></span></label>
          </div>
        </fieldset>
      </fieldset>
      </fieldset>
      <div class="access-keys__actions"><button type="button" data-test="save" class="btn btn-primary" :disabled="busy || fullAccessPrompt" @click="save">{{ busy ? t('adminAccessKeys.processing') : t('adminAccessKeys.save') }}</button><button type="button" class="btn btn-secondary" :disabled="busy" @click="draft = null">{{ t('adminAccessKeys.cancel') }}</button></div>
    </div>
    <BaseDialog :show="fullAccessPrompt" :title="t('adminAccessKeys.fullAccessConfirmTitle')" width="normal" @close="cancelFullAccess">
      <p class="access-keys__danger-hint">{{ t('adminAccessKeys.fullAccessWarning') }}</p>
      <label class="access-keys__field access-keys__dialog-field">{{ t('adminAccessKeys.fullAccessPhraseHint', { phrase: t('adminAccessKeys.fullAccessPhrase') }) }}<input v-model="fullAccessPhrase" data-test="full-access-phrase" class="input" autocomplete="off" /></label>
      <template #footer>
        <div class="access-keys__actions">
          <button type="button" data-test="full-access-cancel" class="btn btn-secondary" @click="cancelFullAccess">{{ t('adminAccessKeys.cancel') }}</button>
          <button type="button" data-test="full-access-confirm" class="btn btn-danger" :disabled="fullAccessPhrase !== t('adminAccessKeys.fullAccessPhrase')" @click="confirmFullAccess">{{ t('adminAccessKeys.fullAccessConfirmTitle') }}</button>
        </div>
      </template>
    </BaseDialog>
    <TotpStepUpDialog :controller="stepUp" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { useAdminAccessKeyPermissions } from '@/composables/useAdminAccessKeyPermissions'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import * as api from '@/api/admin/adminAccessKeys'
import type { AccessRule, AdminKey, AdminKeyInput, Permission } from '@/api/admin/adminAccessKeys'
import { getAllIncludingInactive } from '@/api/admin/groups'
import { accountPlatformOptions } from '@/utils/accountPlatforms'
import BaseDialog from '@/components/common/BaseDialog.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'

const { t, locale } = useI18n()
const { permissionLabel, permissionCategory } = useAdminAccessKeyPermissions()
const CONCRETE_PLATFORM_OPTIONS = computed(() => accountPlatformOptions(t))
const stepUp = useStepUp()
const items = ref<AdminKey[]>([])
const permissions = ref<Permission[]>([])
const groups = ref<{ id: string; name: string }[]>([])
const loading = ref(false)
const loaded = ref(false)
const busy = ref(false)
const error = ref('')
const notice = ref('')
const secret = ref('')
const draft = ref<AdminKeyInput | null>(null)
const editingID = ref('')
const expiration = ref('')
const initialExpiration = ref('')
const ips = ref('')
const fullAccessPrompt = ref(false)
const fullAccessPhrase = ref('')
const fullAccessConfirmed = ref(false)
// 切换语言后重新阅读当前语言的风险说明，不能复用尚未保存的扩权确认。
watch(locale, () => {
  if (fullAccessConfirmed.value && draft.value) draft.value.policy.full_access = false
  fullAccessConfirmed.value = false
  cancelFullAccess()
})
const accountTypes = ['oauth', 'setup-token', 'apikey', 'upstream', 'bedrock', 'service_account']
const accountPermissions = computed(() => permissions.value.filter(p => p.scope === 'account'))
const groupPermissions = computed(() => permissions.value.filter(p => p.scope === 'group'))
const globalCategories = computed(() => {
  const categories = new Map<string, Permission[]>()
  for (const permission of permissions.value.filter(p => p.scope === 'global')) {
    const name = permissionCategory(permission)
    categories.set(name, [...(categories.get(name) || []), permission])
  }
  return Array.from(categories, ([name, permissions]) => ({ name, permissions }))
})
// Go 的空切片可能序列化为 null；统一为空数组且不增加任何授权。
function normalizeItem(item: AdminKey): AdminKey {
  return { ...item, allowed_ips: item.allowed_ips ?? [], policy: {
    full_access: item.policy?.full_access ?? false,
    global_permissions: item.policy?.global_permissions ?? [],
    rules: (item.policy?.rules ?? []).map(rule => ({ ...rule,
      permissions: rule.permissions ?? [], group_ids: rule.group_ids ?? [],
      account_types: rule.account_types ?? [], platforms: rule.platforms ?? []
    }))
  } }
}
function ruleSummary(rule: AccessRule): string {
  const selectedGroups = rule.all_groups ? t('adminAccessKeys.allGroupsSummary') : rule.group_ids.map(id => groups.value.find(group => group.id === id)?.name || t('adminAccessKeys.groupFallback', { id })).join(t('adminAccessKeys.listSeparator')) || t('adminAccessKeys.noGroups')
  const groupLabel = selectedGroups + (rule.include_ungrouped ? t('adminAccessKeys.ungroupedSummary') : '')
  const types = rule.account_types.join(t('adminAccessKeys.listSeparator')) || t('adminAccessKeys.noAccountTypes')
  const platforms = rule.platforms.join(t('adminAccessKeys.listSeparator')) || t('adminAccessKeys.anyPlatform')
  return t('adminAccessKeys.ruleSummary', { groups: groupLabel, types, platforms, count: rule.permissions.length })
}
function emptyRule(): AccessRule { return { permissions: [], group_ids: [], all_groups: false, include_ungrouped: false, account_types: [], platforms: [] } }
function report(e: unknown) { if (!isStepUpCancelled(e)) error.value = (e as { message?: string })?.message || t('adminAccessKeys.operationFailed') }
async function load() {
  loading.value = true
  error.value = ''
  try {
    const [result, allGroups] = await Promise.all([api.list(), getAllIncludingInactive()])
    items.value = (result.items ?? []).map(normalizeItem)
    permissions.value = result.permissions ?? []
    groups.value = allGroups ?? []
    loaded.value = true
  } catch (e) { report(e) } finally { loading.value = false }
}
function edit(item?: AdminKey) {
  error.value = ''; notice.value = ''; secret.value = ''
  cancelFullAccess()
  fullAccessConfirmed.value = false
  editingID.value = item?.id || ''
  draft.value = item ? JSON.parse(JSON.stringify({ name: item.name, description: item.description, enabled: item.enabled, expires_at: item.expires_at, allowed_ips: item.allowed_ips, policy: item.policy })) : { name: '', description: '', enabled: true, expires_at: null, allowed_ips: [], policy: { rules: [emptyRule()], global_permissions: [] } }
  const date = item?.expires_at ? new Date(item.expires_at) : null
  expiration.value = date ? new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16) : ''
  initialExpiration.value = expiration.value
  ips.value = item?.allowed_ips.join('\n') || ''
}
function changeFullAccess(event: Event) {
  if (!draft.value || busy.value) return
  if ((event.target as HTMLInputElement).checked) {
    fullAccessPhrase.value = ''
    fullAccessPrompt.value = true
  } else {
    draft.value.policy.full_access = false
    fullAccessConfirmed.value = false
  }
}
function cancelFullAccess() {
  fullAccessPrompt.value = false
  fullAccessPhrase.value = ''
}
function confirmFullAccess() {
  if (!draft.value || fullAccessPhrase.value !== t('adminAccessKeys.fullAccessPhrase')) return
  draft.value.policy.full_access = true
  fullAccessConfirmed.value = true
  cancelFullAccess()
}
async function mutate(action: () => Promise<void>) {
  busy.value = true; error.value = ''; notice.value = ''; secret.value = ''
  try { await stepUp.run(action) } catch (e) { report(e) } finally { busy.value = false }
}
function replace(item: AdminKey) { items.value = [normalizeItem(item), ...items.value.filter(key => key.id !== item.id)] }
async function save() {
  if (!draft.value || busy.value || fullAccessPrompt.value) return
  if (!draft.value.name.trim()) { error.value = t('adminAccessKeys.nameRequired'); return }
  const date = expiration.value ? new Date(expiration.value) : null
  if (date && !Number.isFinite(date.getTime())) { error.value = t('adminAccessKeys.expirationInvalid'); return }
  const input: AdminKeyInput = JSON.parse(JSON.stringify(draft.value))
  input.confirm_full_access = !!input.policy.full_access && fullAccessConfirmed.value
  input.name = input.name.trim()
  // 未修改日期时保留服务端原值，避免丢失秒数、微秒或时区精度。
  if (expiration.value !== initialExpiration.value) input.expires_at = date?.toISOString() || null
  input.allowed_ips = ips.value.split(/[\n,]/).map(ip => ip.trim()).filter(Boolean)
  await mutate(async () => {
    if (editingID.value) replace(await api.update(editingID.value, input))
    else { const result = await api.create(input); replace(result.item); secret.value = result.key }
    draft.value = null
    notice.value = t('adminAccessKeys.saved')
  })
}
async function toggle(item: AdminKey) { await mutate(async () => { replace(await api.update(item.id, { name: item.name, description: item.description, enabled: !item.enabled, expires_at: item.expires_at, allowed_ips: item.allowed_ips, policy: item.policy })); notice.value = t('adminAccessKeys.statusUpdated') }) }
async function rotateKey(item: AdminKey) {
  if (!confirm(t('adminAccessKeys.rotateConfirm', { name: item.name }))) return
  await mutate(async () => { const result = await api.rotate(item.id); replace(result.item); secret.value = result.key; notice.value = t('adminAccessKeys.rotated') })
}
async function revokeKey(item: AdminKey) {
  if (!confirm(t('adminAccessKeys.revokeConfirm', { name: item.name }))) return
  await mutate(async () => { await api.revoke(item.id); replace({ ...item, enabled: false, revoked_at: new Date().toISOString() }); if (editingID.value === item.id) draft.value = null; notice.value = t('adminAccessKeys.revoked') })
}
async function deleteRecord(item: AdminKey) {
  if (busy.value || !item.revoked_at) return
  if (!confirm(t('adminAccessKeys.deleteConfirm', { name: item.name }))) return
  await mutate(async () => {
    await api.deleteRecord(item.id)
    items.value = items.value.filter(key => key.id !== item.id)
    if (editingID.value === item.id) draft.value = null
    notice.value = t('adminAccessKeys.removed')
  })
}
async function copySecret() { try { await navigator.clipboard.writeText(secret.value); notice.value = t('adminAccessKeys.copied') } catch { error.value = t('adminAccessKeys.copyFailed') } }
function status(item: AdminKey) { return item.revoked_at ? t('adminAccessKeys.statusRevoked') : !item.enabled ? t('adminAccessKeys.statusDisabled') : item.expires_at && new Date(item.expires_at).getTime() <= Date.now() ? t('adminAccessKeys.statusExpired') : t('adminAccessKeys.statusEnabled') }
onMounted(load)
</script>

<style scoped lang="scss">
.access-keys {
  display: flex;
  flex-direction: column;
}

.access-keys__body {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.access-keys__header {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.access-keys__title {
  margin: 0;
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.access-keys__hint,
.access-keys__loading,
.access-keys__item-meta {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.access-keys__banner {
  margin: 0;
  padding: 0.75rem 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-warning-border);
  background: var(--glass-tint-warning);
  font-size: var(--font-size-sm);
  color: var(--color-text-warning);
}

.access-keys__error {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
}

.access-keys__notice {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-success);
}

.access-keys__secret {
  display: flex;
  flex-direction: column;
  gap: 0.625rem;
  padding: 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-warning-border);
  background: var(--glass-tint-warning);
}

.access-keys__secret-text {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-warning);
}

.access-keys__secret-code {
  display: block;
  padding: 0.5rem 0.75rem;
  border-radius: var(--radius-sm);
  border: 1px solid var(--color-border);
  background: var(--glass-field-bg);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
  color: var(--color-text-primary);
  user-select: all;
  word-break: break-all;
}

.access-keys__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.access-keys__item {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--glass-bg-subtle);
}

.access-keys__item-title {
  margin: 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.access-keys__prefix {
  padding: 0.125rem 0.375rem;
  border-radius: var(--radius-xs);
  background: var(--glass-field-bg);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
}

.access-keys__summary {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.access-keys__danger-text {
  margin: 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-danger);
}

.access-keys__danger-btn {
  color: var(--color-text-danger);
}

.access-keys__draft {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding: 1.25rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--glass-bg-subtle);
}

.access-keys__draft-title {
  margin: 0;
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.access-keys__field {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
}

.access-keys__multiselect {
  min-height: 6rem;
}

.access-keys__check {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  cursor: pointer;

  input[type='checkbox'] {
    flex-shrink: 0;
    width: 1rem;
    height: 1rem;
    accent-color: var(--theme-accent);
  }
}

.access-keys__danger-box {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.875rem 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-danger-border);
  background: var(--glass-tint-danger);
}

.access-keys__danger-hint {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
}

.access-keys__fieldset {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.access-keys__rule {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  min-width: 0;
  margin: 0;
  padding: 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
}

.access-keys__rule--warn {
  border-color: var(--color-warning-border);
  background: var(--glass-tint-warning);
}

.access-keys__legend {
  padding: 0 0.375rem;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.access-keys__group {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.access-keys__section-label {
  margin: 0;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
}

.access-keys__check-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1rem;
}

.access-keys__perm-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0.5rem;

  @media (min-width: 640px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.access-keys__perm-id {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.access-keys__warn-box {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.875rem 1rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-warning-border);
  background: var(--glass-tint-warning);
}

.access-keys__warn-hint {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-warning);
}

.access-keys__category {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  min-width: 0;
  margin: 0;
  padding: 0.875rem 1rem;
  border-radius: var(--radius-sm);
  border: 1px solid var(--color-border);
}

.access-keys__dialog-field {
  margin-top: 1rem;
}
</style>
