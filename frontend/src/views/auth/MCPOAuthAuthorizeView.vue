<template>
  <main class="mcp-auth">
    <section class="card mcp-auth__card" aria-labelledby="mcp-consent-title" :aria-busy="loading || submitting">
      <div class="mcp-auth__lead">
        <div class="mcp-auth__icon"><Icon name="mcp" size="lg" /></div>
        <div class="mcp-auth__heading">
          <h1 id="mcp-consent-title" class="mcp-auth__title">{{ t('mcp.consentTitle') }}</h1>
          <p class="mcp-auth__desc">{{ t('mcp.consentDescription') }}</p>
        </div>
      </div>
      <p v-if="loading" role="status" class="mcp-auth__loading">{{ t('mcp.consentLoading') }}</p>
      <div v-else-if="previewError" class="mcp-auth__error-box">
        <p role="alert" class="mcp-auth__error">{{ previewError }}</p>
        <p class="mcp-auth__desc">{{ t('mcp.consentRetryHint') }}</p>
        <div>
          <RouterLink to="/settings/mcp" class="btn btn-secondary">{{ t('mcp.backToConnections') }}</RouterLink>
        </div>
      </div>
      <form v-else-if="consent" class="mcp-auth__form" @submit.prevent="decide(true)">
        <div class="mcp-auth__summary">
          <dl class="mcp-auth__dl">
            <div>
              <dt class="mcp-auth__dt">{{ t('mcp.applicationName') }}</dt>
              <dd data-testid="client-name" class="mcp-auth__client-name">{{ consent.client_name }}</dd>
            </div>
            <div>
              <dt class="mcp-auth__dt">{{ t('mcp.clientId') }}</dt>
              <dd class="mcp-auth__mono-trunc" :title="consent.client_id">{{ consent.client_id }}</dd>
            </div>
            <div>
              <dt class="mcp-auth__dt">{{ t('mcp.returnAddress') }}</dt>
              <dd data-testid="redirect-origin" class="mcp-auth__origin">{{ redirectOrigin }}</dd>
              <dd data-testid="redirect-uri" class="mcp-auth__mono-break">{{ consent.redirect_uri }}</dd>
            </div>
            <div>
              <dt class="mcp-auth__dt">{{ t('mcp.requestedAccess') }}</dt>
              <dd class="mcp-auth__dd">{{ t('mcp.requestedAccessDescription') }}</dd>
              <dd class="mcp-auth__mono-break">{{ consent.resource }}</dd>
            </div>
          </dl>
          <p class="mcp-auth__warn-banner">{{ t('mcp.untrustedApplicationHint') }}</p>
        </div>
        <p v-if="authStore.user?.email" class="mcp-auth__user">{{ t('mcp.signedInAs', { email: authStore.user.email }) }}</p>
        <div>
          <label for="mcp-consent-scope" class="input-label">{{ t('mcp.scope') }}</label>
          <select id="mcp-consent-scope" v-model="scope" class="input" :disabled="submitting" aria-describedby="mcp-scope-hint">
            <option value="user">{{ t('mcp.userScope') }}</option>
            <option v-if="authStore.isAdmin" value="admin">{{ t('mcp.adminScope') }}</option>
          </select>
          <p id="mcp-scope-hint" class="mcp-auth__hint">{{ scope === 'admin' ? t('mcp.adminScopeHint') : t('mcp.userScopeHint') }}</p>
        </div>
        <div>
          <label for="mcp-consent-permissions" class="input-label">{{ t('mcp.permissions') }}</label>
          <select id="mcp-consent-permissions" v-model="readOnly" class="input" :disabled="submitting" aria-describedby="mcp-permissions-hint">
            <option :value="true">{{ t('mcp.readOnly') }}</option>
            <option :value="false">{{ t('mcp.readWrite') }}</option>
          </select>
          <p id="mcp-permissions-hint" class="mcp-auth__hint" :class="{ 'mcp-auth__hint--warn': !readOnly }">{{ readOnly ? t('mcp.readOnlyHint') : t('mcp.readWriteHint') }}</p>
          <p v-if="scope === 'admin' && !readOnly" data-testid="admin-write-hint" class="mcp-auth__hint mcp-auth__hint--warn mcp-auth__hint--tight">{{ t('mcp.adminWriteHint') }}</p>
        </div>
        <p v-if="submitError" role="alert" class="mcp-auth__error">{{ submitError }}</p>
        <div class="mcp-auth__actions">
          <button data-testid="deny" type="button" class="btn btn-secondary" :disabled="submitting" @click="decide(false)">{{ t('mcp.deny') }}</button>
          <button data-testid="approve" type="submit" class="btn btn-primary" :disabled="submitting">{{ submitting ? t('common.processing') : t('mcp.approve') }}</button>
        </div>
      </form>
    </section>
    <TotpStepUpDialog :controller="stepUp" />
  </main>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { mcpAPI, type MCPAccessScope, type MCPAuthorization, type MCPConsent } from '@/api/mcp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { Icon } from '@/components/icons'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const route = useRoute()
const authStore = useAuthStore()
const stepUp = useStepUp()
const loading = ref(true)
const submitting = ref(false)
const previewError = ref('')
const submitError = ref('')
const consent = ref<MCPConsent | null>(null)
const scope = ref<MCPAccessScope>('user')
const readOnly = ref(true)
let authorization: MCPAuthorization | null = null
let generation = 0
const redirectOrigin = computed(() => consent.value ? new URL(consent.value.redirect_uri).origin : '')

function errorMessage(error: unknown, fallback: string): string {
  const message = (error as { message?: unknown } | null)?.message
  return typeof message === 'string' && message ? message : fallback
}

function parseAuthorization(): MCPAuthorization {
  const required = ['response_type', 'client_id', 'redirect_uri', 'code_challenge', 'code_challenge_method', 'resource'] as const
  const allowed = [...required, 'scope', 'state']
  const values: Record<string, string> = {}
  for (const [key, value] of Object.entries(route.query)) {
    if (!allowed.includes(key) || typeof value !== 'string' || value.length > 4096) {
      throw new Error(t('mcp.invalidRequest'))
    }
    values[key] = value
  }
  if (required.some(key => !values[key]) || values.response_type !== 'code' ||
    values.code_challenge_method !== 'S256' || !/^[A-Za-z0-9_-]{43}$/.test(values.code_challenge) ||
    (values.scope !== undefined && values.scope !== '' && values.scope !== 'mcp')) {
    throw new Error(t('mcp.invalidRequest'))
  }
  return values as unknown as MCPAuthorization
}

function validatePreview(result: MCPConsent, request: MCPAuthorization): void {
  if (result.client_id !== request.client_id || result.redirect_uri !== request.redirect_uri ||
    result.resource !== request.resource || result.scope !== 'mcp' || typeof result.client_name !== 'string') {
    throw new Error(t('mcp.invalidRequest'))
  }
  const redirect = new URL(result.redirect_uri)
  if (!['https:', 'http:'].includes(redirect.protocol) || redirect.username || redirect.password || redirect.hash) {
    throw new Error(t('mcp.invalidRequest'))
  }
}

async function loadConsent(): Promise<void> {
  const current = ++generation
  stepUp.onCancel()
  loading.value = true
  submitting.value = false
  previewError.value = ''
  submitError.value = ''
  consent.value = null
  authorization = null
  scope.value = 'user'
  readOnly.value = true
  try {
    const request = parseAuthorization()
    const result = await mcpAPI.previewAuthorization({ ...request })
    if (current !== generation) return
    validatePreview(result, request)
    authorization = Object.freeze({ ...request })
    consent.value = result
  } catch (error) {
    if (current === generation) previewError.value = errorMessage(error, t('mcp.consentLoadFailed'))
  } finally {
    if (current === generation) loading.value = false
  }
}

async function decide(approved: boolean): Promise<void> {
  if (loading.value || submitting.value || !consent.value || !authorization) return
  const current = generation
  const expectedRedirect = new URL(consent.value.redirect_uri)
  const input = {
    authorization: { ...authorization },
    approved,
    scope: approved && authStore.isAdmin ? scope.value : 'user' as const,
    read_only: approved ? readOnly.value : true
  }
  submitting.value = true
  submitError.value = ''
  try {
    const action = async () => {
      // A changed route or unmounted page must not retry a previous consent.
      if (current !== generation) throw new Error(t('mcp.invalidRequest'))
      try {
        return await mcpAPI.authorize(input)
      } catch (error) {
        // Do not open a step-up prompt for a request that is no longer shown.
        if (current !== generation) throw new Error(t('mcp.invalidRequest'))
        throw error
      }
    }
    const result = approved && input.scope === 'admin' ? await stepUp.run(action) : await action()
    if (current !== generation) return
    const destination = new URL(result.redirect_url)
    if (destination.origin !== expectedRedirect.origin || destination.pathname !== expectedRedirect.pathname ||
      destination.username || destination.password || destination.hash) {
      throw new Error(t('mcp.invalidRedirect'))
    }
    window.location.assign(result.redirect_url)
  } catch (error) {
    if (current !== generation) return
    if (!isStepUpCancelled(error)) {
      submitError.value = isStepUpBlocked(error)
        ? stepUpBlockReason(error) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN' ? t('stepUp.adminApiKeyForbidden') : t('stepUp.notEnabled')
        : errorMessage(error, t('mcp.consentSubmitFailed'))
    }
    submitting.value = false
  }
}

watch(() => route.fullPath, loadConsent, { immediate: true })
onBeforeUnmount(() => {
  generation++
  authorization = null
  stepUp.onCancel()
})
</script>

<style scoped lang="scss">
.mcp-auth {
  min-height: 100vh;
  padding: 2rem 1rem;
  background: var(--color-page);

  @media (min-width: 640px) {
    padding: 3rem 1rem;
  }
}

.mcp-auth__card {
  max-width: 42rem;
  margin: 0 auto;
  padding: 1.25rem;

  @media (min-width: 640px) {
    padding: 2rem;
  }
}

.mcp-auth__lead {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  margin-bottom: 1.5rem;
}

.mcp-auth__icon {
  flex-shrink: 0;
  padding: 0.75rem;
  border-radius: var(--radius-lg);
  background: var(--glass-tint-brand);
  color: var(--color-text-brand);
}

.mcp-auth__heading {
  min-width: 0;
}

.mcp-auth__title {
  margin: 0;
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.mcp-auth__desc {
  margin: 0.25rem 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.mcp-auth__loading {
  margin: 0;
  padding: 2rem 0;
  text-align: center;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.mcp-auth__error-box {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.mcp-auth__error {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-danger);
}

.mcp-auth__form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.mcp-auth__summary {
  padding: 1rem;
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border);
  background: var(--glass-bg-subtle);
}

.mcp-auth__dl {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 1rem;
  font-size: var(--font-size-sm);
}

.mcp-auth__dt {
  color: var(--color-text-tertiary);
}

.mcp-auth__dd {
  margin: 0.25rem 0 0;
  color: var(--color-text-secondary);
}

.mcp-auth__client-name {
  margin: 0.25rem 0 0;
  word-break: break-all;
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.mcp-auth__origin {
  margin: 0.25rem 0 0;
  word-break: break-all;
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.mcp-auth__mono-trunc {
  margin: 0.25rem 0 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
  color: var(--color-text-secondary);
}

.mcp-auth__mono-break {
  margin: 0.25rem 0 0;
  word-break: break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.mcp-auth__warn-banner {
  margin: 1rem 0 0;
  padding-top: 1rem;
  border-top: 1px solid var(--color-border);
  font-size: var(--font-size-sm);
  color: var(--color-text-warning);
}

.mcp-auth__user {
  margin: 0;
  word-break: break-all;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.mcp-auth__hint {
  margin: 0.5rem 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.mcp-auth__hint--warn {
  color: var(--color-text-warning);
}

.mcp-auth__hint--tight {
  margin-top: 0.25rem;
}

.mcp-auth__actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--color-border-subtle);
}
</style>
