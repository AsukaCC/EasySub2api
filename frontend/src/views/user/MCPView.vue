<template>
  <AppLayout>
    <div class="mcp-view">
      <section class="card mcp-view__section" aria-labelledby="mcp-connection-title" :aria-busy="connectionLoading">
        <div class="mcp-view__lead">
          <div class="mcp-view__icon">
            <Icon name="mcp" size="lg" />
          </div>
          <div class="mcp-view__heading">
            <h2 id="mcp-connection-title" class="mcp-view__title">{{ t('mcp.connectionTitle') }}</h2>
            <p class="mcp-view__desc">{{ t('mcp.connectionDescription') }}</p>
          </div>
        </div>
        <div class="mcp-view__endpoint">
          <label for="mcp-endpoint" class="input-label">{{ t('mcp.endpoint') }}</label>
          <div class="mcp-view__endpoint-row">
            <input id="mcp-endpoint" :value="endpoint" :placeholder="connectionLoading ? t('mcp.connectionLoading') : ''" class="input mcp-view__endpoint-in" readonly />
            <button data-testid="copy-endpoint" class="btn btn-secondary mcp-view__shrink" type="button" :disabled="!endpoint || connectionLoading" @click="copyToClipboard(endpoint)">{{ t('mcp.copyEndpoint') }}</button>
          </div>
          <div v-if="connectionError" class="mcp-view__error-row">
            <p role="alert" class="mcp-view__error">{{ connectionError }}</p>
            <button data-testid="retry-connection" class="btn btn-secondary btn-sm" type="button" :disabled="connectionLoading" @click="loadConnection">{{ t('common.refresh') }}</button>
          </div>
          <ol class="mcp-view__steps">
            <li>{{ t('mcp.connectStep1') }}</li>
            <li>{{ t('mcp.connectStep2') }}</li>
            <li>{{ t('mcp.connectStep3') }}</li>
          </ol>
        </div>
        <p class="mcp-view__capabilities">{{ t('mcp.capabilities') }}</p>
      </section>

      <section class="card" aria-labelledby="mcp-grants-title">
        <div class="mcp-view__grants-head">
          <div class="mcp-view__grants-intro">
            <h2 id="mcp-grants-title" class="mcp-view__title">{{ t('mcp.grantsTitle') }}</h2>
            <p class="mcp-view__desc">{{ t('mcp.grantsDescription') }}</p>
          </div>
          <button data-testid="refresh-grants" type="button" class="btn btn-secondary" :disabled="loading || revoking" @click="loadGrants">{{ t('common.refresh') }}</button>
        </div>
        <div class="mcp-view__grants-body" :aria-busy="loading">
          <p v-if="loadError" role="alert" class="mcp-view__error">{{ loadError }}</p>
          <p v-else-if="loading" role="status" class="mcp-view__loading">{{ t('mcp.loading') }}</p>
          <p v-else-if="grants.length === 0" class="mcp-view__empty">{{ t('mcp.empty') }}</p>
          <ul v-else class="mcp-view__list">
            <li v-for="grant in grants" :key="grant.id" class="mcp-view__grant" :data-grant-id="grant.id">
              <div class="mcp-view__grant-info">
                <div class="mcp-view__grant-head">
                  <span class="mcp-view__grant-name">{{ grant.client_name }}</span>
                  <span class="mcp-view__badge">{{ grant.scope === 'admin' ? t('mcp.adminScope') : t('mcp.userScope') }}</span>
                  <span class="mcp-view__badge mcp-view__badge--brand">{{ grant.read_only ? t('mcp.readOnly') : t('mcp.readWrite') }}</span>
                  <span class="mcp-view__status" :class="{ 'mcp-view__status--active': isActive(grant) }">{{ grantStatus(grant) }}</span>
                </div>
                <p class="mcp-view__client-id" :title="grant.client_id">{{ grant.client_id }}</p>
                <div class="mcp-view__meta">
                  <span>{{ t('mcp.createdAt', { date: formatDate(grant.created_at) }) }}</span>
                  <span>{{ t('mcp.expiresAt', { date: formatDate(grant.expires_at) }) }}</span>
                  <span>{{ grant.last_used_at ? t('mcp.lastUsedAt', { date: formatDate(grant.last_used_at) }) : t('mcp.neverUsed') }}</span>
                </div>
              </div>
              <button v-if="!grant.revoked_at" type="button" class="btn btn-outline-danger btn-sm mcp-view__shrink" :aria-label="`${t('mcp.revoke')} ${grant.client_name}`" @click="revokeTarget = grant">{{ t('mcp.revoke') }}</button>
            </li>
          </ul>
        </div>
      </section>
    </div>

    <BaseDialog :show="!!revokeTarget" :title="t('mcp.revokeTitle')" width="narrow" :close-on-escape="!revoking" :show-close-button="!revoking" @close="closeRevoke">
      <p class="mcp-view__dialog-text">{{ t('mcp.revokeConfirm', { name: revokeTarget?.client_name || '' }) }}</p>
      <p v-if="revokeError" role="alert" class="mcp-view__error mcp-view__dialog-err">{{ revokeError }}</p>
      <template #footer>
        <div class="mcp-view__dialog-foot">
          <button type="button" class="btn btn-secondary" :disabled="revoking" @click="closeRevoke">{{ t('common.cancel') }}</button>
          <button data-testid="confirm-revoke" type="button" class="btn btn-danger" :disabled="revoking || loading" @click="revokeGrant">{{ revoking ? t('common.processing') : t('mcp.revoke') }}</button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAPI, type MCPGrant } from '@/api/mcp'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { formatDate } from '@/utils/format'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const endpoint = ref('')
const connectionLoading = ref(false)
const connectionError = ref('')
const grants = ref<MCPGrant[]>([])
const loading = ref(false)
const loadError = ref('')
const revokeTarget = ref<MCPGrant | null>(null)
const revoking = ref(false)
const revokeError = ref('')
let unmounted = false

function errorMessage(error: unknown, fallback: string): string {
  const message = (error as { message?: unknown } | null)?.message
  return typeof message === 'string' && message ? message : fallback
}

async function loadConnection(): Promise<void> {
  if (connectionLoading.value) return
  connectionLoading.value = true
  connectionError.value = ''
  endpoint.value = ''
  try {
    const result = await mcpAPI.getConnectionConfig()
    if (!unmounted) endpoint.value = result.resource
  } catch (error) {
    if (!unmounted) connectionError.value = errorMessage(error, t('mcp.connectionLoadFailed'))
  } finally {
    connectionLoading.value = false
  }
}

function isActive(grant: MCPGrant): boolean {
  return !grant.revoked_at && !grant.invalidated && new Date(grant.expires_at).getTime() > Date.now()
}

function grantStatus(grant: MCPGrant): string {
  if (grant.revoked_at) return t('mcp.revoked')
  if (grant.invalidated) return t('mcp.invalidated')
  return isActive(grant) ? t('mcp.active') : t('mcp.expired')
}

async function loadGrants(): Promise<void> {
  if (loading.value || revoking.value) return
  loading.value = true
  loadError.value = ''
  try {
    const result = await mcpAPI.listGrants()
    if (!unmounted) grants.value = result
  } catch (error) {
    if (!unmounted) loadError.value = errorMessage(error, t('mcp.loadFailed'))
  } finally {
    loading.value = false
  }
}

function closeRevoke(): void {
  if (revoking.value) return
  revokeTarget.value = null
  revokeError.value = ''
}

async function revokeGrant(): Promise<void> {
  if (!revokeTarget.value || revoking.value || loading.value) return
  revoking.value = true
  revokeError.value = ''
  const id = revokeTarget.value.id
  try {
    await mcpAPI.revokeGrant(id)
    if (unmounted) return
    grants.value = grants.value.map(grant => grant.id === id ? { ...grant, revoked_at: new Date().toISOString() } : grant)
    revokeTarget.value = null
    appStore.showSuccess(t('mcp.revokeSuccess'))
  } catch (error) {
    if (!unmounted) revokeError.value = errorMessage(error, t('mcp.revokeFailed'))
  } finally {
    revoking.value = false
  }
}

onMounted(() => {
  void loadConnection()
  void loadGrants()
})
onBeforeUnmount(() => { unmounted = true })
</script>

<style scoped lang="scss">
.mcp-view {
  max-width: 64rem;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.mcp-view__section,
.mcp-view__grants-body {
  padding: 1.25rem;

  @media (min-width: 640px) {
    padding: 1.5rem;
  }
}

.mcp-view__lead {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
}

.mcp-view__icon {
  flex-shrink: 0;
  padding: 0.75rem;
  border-radius: var(--radius-lg);
  background: var(--glass-tint-brand);
  color: var(--color-text-brand);
}

.mcp-view__heading {
  min-width: 0;
}

.mcp-view__title {
  margin: 0;
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.mcp-view__desc {
  margin: 0.25rem 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.mcp-view__endpoint {
  margin-top: 1.25rem;
}

.mcp-view__endpoint-row {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;

  @media (min-width: 640px) {
    flex-direction: row;
  }
}

.mcp-view__endpoint-in {
  min-width: 0;
  flex: 1;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-sm);
}

.mcp-view__shrink {
  flex-shrink: 0;
}

.mcp-view__error-row {
  margin-top: 0.75rem;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
}

.mcp-view__error {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
}

.mcp-view__steps {
  margin: 1.25rem 0 0;
  padding-left: 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  list-style: decimal;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.mcp-view__capabilities {
  margin: 1.25rem 0 0;
  padding-top: 1rem;
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.mcp-view__grants-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.25rem;
  border-bottom: 1px solid var(--color-border-subtle);

  @media (min-width: 640px) {
    padding: 1.5rem;
  }
}

.mcp-view__grants-intro {
  max-width: 36rem;
}

.mcp-view__loading {
  margin: 0;
  padding: 2rem 0;
  text-align: center;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.mcp-view__empty {
  margin: 0;
  padding: 2.5rem 1rem;
  border-radius: var(--radius-lg);
  border: 1px dashed var(--color-border);
  text-align: center;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.mcp-view__list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.mcp-view__grant {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.25rem 0;
  border-top: 1px solid var(--color-border-subtle);

  &:first-child {
    padding-top: 0;
    border-top: 0;
  }

  &:last-child {
    padding-bottom: 0;
  }
}

.mcp-view__grant-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.mcp-view__grant-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.mcp-view__grant-name {
  word-break: break-all;
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.mcp-view__badge {
  padding: 0.125rem 0.5rem;
  border-radius: var(--radius-sm);
  background: var(--glass-bg-subtle);
  border: 1px solid var(--color-border-subtle);
  font-size: var(--font-size-xs);
  color: var(--color-text-secondary);
}

.mcp-view__badge--brand {
  border-color: var(--color-primary-border);
  background: var(--glass-tint-brand);
  color: var(--color-text-brand);
}

.mcp-view__status {
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.mcp-view__status--active {
  color: var(--color-text-success);
}

.mcp-view__client-id {
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.mcp-view__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 1rem;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.mcp-view__dialog-text {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.mcp-view__dialog-err {
  margin-top: 0.75rem;
}

.mcp-view__dialog-foot {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
}
</style>
