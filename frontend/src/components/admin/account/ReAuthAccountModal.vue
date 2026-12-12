<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.reAuthorizeAccount')"
    width="normal"
    @close="handleClose"
  >
    <div v-if="account" class="components-admin-account-re-auth-account-modal__panel">
      <!-- Account Info -->
      <div
        class="components-admin-account-re-auth-account-modal__panel-2"
      >
        <div class="components-admin-account-re-auth-account-modal__panel-3">
          <div
            :class="[
              'components-admin-account-re-auth-account-modal__panel-7',
              isOpenAILike
                ? 'components-admin-account-re-auth-account-modal__panel-8'
                : isGemini
                  ? 'components-admin-account-re-auth-account-modal__panel-8'
                  : isAntigravity
                    ? 'components-admin-account-re-auth-account-modal__panel-11'
                : isGrok
                  ? 'components-admin-account-re-auth-account-modal__panel-11'
                  : 'components-admin-account-re-auth-account-modal__panel-12'
            ]"
          >
            <Icon name="sparkles" size="md" class="components-admin-account-re-auth-account-modal__icon" />
          </div>
          <div>
            <span class="components-admin-account-re-auth-account-modal__text">{{
              account.name
            }}</span>
            <span class="components-admin-account-re-auth-account-modal__text-2">
              {{
                isOpenAI
                  ? t('admin.accounts.openaiAccount')
                  : isGemini
                    ? t('admin.accounts.platforms.gemini')
                    : isAntigravity
                      ? t('admin.accounts.platforms.antigravity')
                  : isGrok
                    ? t('admin.accounts.grokAccount')
                    : t('admin.accounts.claudeCodeAccount')
              }}
            </span>
          </div>
        </div>
      </div>

      <!-- Add Method Selection (Claude only) -->
      <fieldset v-if="isAnthropic" class="components-admin-account-re-auth-account-modal__fieldset">
        <legend class="input-label">{{ t('admin.accounts.oauth.authMethod') }}</legend>
        <div class="components-admin-account-re-auth-account-modal__panel-4">
          <label class="components-admin-account-re-auth-account-modal__label">
            <input
              v-model="addMethod"
              type="radio"
              value="oauth"
              class="components-admin-account-re-auth-account-modal__field"
            />
            <span class="components-admin-account-re-auth-account-modal__text-3">{{
              t('admin.accounts.types.oauth')
            }}</span>
          </label>
          <label class="components-admin-account-re-auth-account-modal__label">
            <input
              v-model="addMethod"
              type="radio"
              value="setup-token"
              class="components-admin-account-re-auth-account-modal__field"
            />
            <span class="components-admin-account-re-auth-account-modal__text-3">{{
              t('admin.accounts.setupTokenLongLived')
            }}</span>
          </label>
        </div>
      </fieldset>

      <OAuthAuthorizationFlow
        ref="oauthFlowRef"
        :add-method="addMethod"
        :auth-url="currentAuthUrl"
        :session-id="currentSessionId"
        :loading="currentLoading"
        :error="currentError"
        :show-help="isAnthropic"
        :show-proxy-warning="isAnthropic"
        :show-cookie-option="isAnthropic"
        :show-refresh-token-option="isOpenAI || isAntigravity || isGrok"
        :show-sso-option="isGrok"
        :show-email-password-option="false"
        :allow-multiple="false"
        reauthorizing
        :method-label="t('admin.accounts.inputMethod')"
        :platform="isOpenAI ? 'openai' : isGemini ? 'gemini' : isAntigravity ? 'antigravity' : isGrok ? 'grok' : 'anthropic'"
        :show-project-id="isGemini && geminiOAuthType === 'code_assist'"
        :initial-input-method="grokInitialInputMethod"
        @generate-url="handleGenerateUrl"
        @cookie-auth="handleCookieAuth"
        @validate-refresh-token="handleValidateRefreshToken"
        @import-sso="handleGrokImportSSO"
      />

    </div>

    <template #footer>
      <div v-if="account" class="components-admin-account-re-auth-account-modal__panel-6">
        <button type="button" class="btn btn-secondary" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button :aria-busy="currentLoading"
          v-if="isManualInputMethod"
          type="button"
          :disabled="!canExchangeCode"
          class="btn btn-primary"
          @click="handleExchangeCode"
        >
<LoadingButtonContent :loading="currentLoading" :loading-text="t('admin.accounts.oauth.verifying')">
{{ t('admin.accounts.oauth.completeAuth') }}
</LoadingButtonContent>
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import LoadingButtonContent from '@/components/common/LoadingButtonContent.vue'

import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { extractApiErrorMessage } from '@/utils/apiError'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import {
  useAccountOAuth,
  type AddMethod,
  type AuthInputMethod
} from '@/composables/useAccountOAuth'
import { useOpenAIOAuth } from '@/composables/useOpenAIOAuth'
import { useGeminiOAuth } from '@/composables/useGeminiOAuth'
import { useAntigravityOAuth } from '@/composables/useAntigravityOAuth'
import { useGrokOAuth } from '@/composables/useGrokOAuth'
import type { Account } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import OAuthAuthorizationFlow from '@/components/account/OAuthAuthorizationFlow.vue'

// Type for exposed OAuthAuthorizationFlow component
// Note: defineExpose automatically unwraps refs, so we use the unwrapped types
interface OAuthFlowExposed {
  authCode: string
  oauthState: string
  projectId: string
  sessionKey: string
  inputMethod: AuthInputMethod
  reset: () => void
}

interface Props {
  show: boolean
  account: Account | null
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  reauthorized: [account: Account]
}>()

const appStore = useAppStore()
const { t } = useI18n()

// OAuth composables
const claudeOAuth = useAccountOAuth()
const openaiOAuth = useOpenAIOAuth()
const geminiOAuth = useGeminiOAuth()
const antigravityOAuth = useAntigravityOAuth()
const grokOAuth = useGrokOAuth()

// Refs
const oauthFlowRef = ref<OAuthFlowExposed | null>(null)

// State
const addMethod = ref<AddMethod>('oauth')
const geminiOAuthType = ref<'code_assist' | 'google_one' | 'ai_studio'>('code_assist')

// Computed - check platform
const isOpenAI = computed(() => props.account?.platform === 'openai')
const isOpenAILike = computed(() => isOpenAI.value)
const isGemini = computed(() => props.account?.platform === 'gemini')
const isAnthropic = computed(() => props.account?.platform === 'anthropic')
const isAntigravity = computed(() => props.account?.platform === 'antigravity')
const isGrok = computed(() => props.account?.platform === 'grok')

/**
 * Grok reauth default tab (password auth is hidden):
 * - refresh_token when RT may still work
 * - SSO cookie otherwise
 */
const grokInitialInputMethod = computed<AuthInputMethod>(() => {
  if (!isGrok.value) return 'manual'
  const creds = (props.account?.credentials || {}) as Record<string, unknown>
  const hasRT =
    (typeof creds.refresh_token === 'string' && creds.refresh_token.trim() !== '') ||
    (typeof creds.has_refresh_token === 'boolean' && creds.has_refresh_token)
  if (hasRT) return 'refresh_token'
  return 'sso_cookie'
})

// Computed - current OAuth state based on platform
const currentAuthUrl = computed(() => {
  if (isOpenAILike.value) return openaiOAuth.authUrl.value
  if (isGemini.value) return geminiOAuth.authUrl.value
  if (isAntigravity.value) return antigravityOAuth.authUrl.value
  if (isGrok.value) return grokOAuth.authUrl.value
  return claudeOAuth.authUrl.value
})
const currentSessionId = computed(() => {
  if (isOpenAILike.value) return openaiOAuth.sessionId.value
  if (isGemini.value) return geminiOAuth.sessionId.value
  if (isAntigravity.value) return antigravityOAuth.sessionId.value
  if (isGrok.value) return grokOAuth.sessionId.value
  return claudeOAuth.sessionId.value
})
const submitting = ref(false)
const currentLoading = computed(() => {
  if (submitting.value) return true
  if (isOpenAILike.value) return openaiOAuth.loading.value
  if (isGemini.value) return geminiOAuth.loading.value
  if (isAntigravity.value) return antigravityOAuth.loading.value
  if (isGrok.value) return grokOAuth.loading.value
  return claudeOAuth.loading.value
})
const submitError = ref('')
const currentError = computed(() => {
  if (submitError.value) return submitError.value
  if (isOpenAILike.value) return openaiOAuth.error.value
  if (isGemini.value) return geminiOAuth.error.value
  if (isAntigravity.value) return antigravityOAuth.error.value
  if (isGrok.value) return grokOAuth.error.value
  return claudeOAuth.error.value
})

// Computed — footer "complete auth" only for code-exchange flows, not SSO/password/RT.
const isManualInputMethod = computed(() => {
  const method = oauthFlowRef.value?.inputMethod
  if (method === 'sso_cookie' || method === 'email_password' || method === 'refresh_token') {
    return false
  }
  // OAuth platforms use manual code paste by default (no cookie auth).
  return (
    isOpenAILike.value ||
    isGemini.value ||
    isAntigravity.value ||
    isGrok.value ||
    method === 'manual'
  )
})

const canExchangeCode = computed(() => {
  const authCode = oauthFlowRef.value?.authCode || ''
  const sessionId = currentSessionId.value
  const loading = currentLoading.value
  return authCode.trim() && sessionId && !loading
})

let attempt = 0
onBeforeUnmount(() => { attempt++ })
watch(
  [() => props.show, () => props.account?.id],
  ([newVal]) => {
    attempt++
    submitting.value = false
    submitError.value = ''
    resetState()
    if (newVal && props.account) {
      // Initialize addMethod based on current account type (Claude only)
      if (
        isAnthropic.value &&
        (props.account.type === 'oauth' || props.account.type === 'setup-token')
      ) {
        addMethod.value = props.account.type as AddMethod
      }
      if (isGemini.value) {
        const credentials = (props.account.credentials || {}) as Record<string, unknown>
        geminiOAuthType.value = credentials.oauth_type === 'google_one'
          ? 'google_one'
          : credentials.oauth_type === 'ai_studio'
            ? 'ai_studio'
            : 'code_assist'
      }
    }
  },
  { immediate: true }
)

// Methods
function resetState() {
  addMethod.value = 'oauth'
  geminiOAuthType.value = 'code_assist'
  claudeOAuth.resetState()
  openaiOAuth.resetState()
  geminiOAuth.resetState()
  antigravityOAuth.resetState()
  grokOAuth.resetState()
  oauthFlowRef.value?.reset()
}

const handleClose = () => {
  attempt++
  emit('close')
}

const handleGenerateUrl = async () => {
  if (!props.account || currentLoading.value) return
  submitError.value = ''

  if (isOpenAILike.value) {
    await openaiOAuth.generateAuthUrl(props.account.proxy_id)
  } else if (isGemini.value) {
    const credentials = (props.account.credentials || {}) as Record<string, unknown>
    const tierID = typeof credentials.tier_id === 'string' ? credentials.tier_id : undefined
    const projectID = geminiOAuthType.value === 'code_assist' ? oauthFlowRef.value?.projectId : undefined
    await geminiOAuth.generateAuthUrl(props.account.proxy_id, projectID, geminiOAuthType.value, tierID)
  } else if (isAntigravity.value) {
    await antigravityOAuth.generateAuthUrl(props.account.proxy_id)
  } else if (isGrok.value) {
    await grokOAuth.generateAuthUrl(props.account.proxy_id)
  } else {
    await claudeOAuth.generateAuthUrl(addMethod.value, props.account.proxy_id)
  }
}

type AuthUpdate = Parameters<typeof adminAPI.accounts.applyOAuthCredentials>[1]

// Capture the target before exchange and discard results after closing or switching accounts.
async function authorize(exchange: (account: Account) => Promise<AuthUpdate | null>) {
  const account = props.account
  if (!account || !props.show || currentLoading.value) return
  const request = ++attempt
  submitting.value = true
  submitError.value = ''
  try {
    const update = await exchange(account)
    if (!update || request !== attempt) return
    const updatedAccount = await adminAPI.accounts.applyOAuthCredentials(account.id, update)
    if (request !== attempt) return
    appStore.showSuccess(t('admin.accounts.reAuthorizedSuccess'))
    emit('reauthorized', updatedAccount)
    handleClose()
  } catch (error) {
    if (request !== attempt) return
    submitError.value = extractApiErrorMessage(error, t('admin.accounts.oauth.authFailed'))
    appStore.showError(submitError.value)
  } finally {
    if (request === attempt) submitting.value = false
  }
}

const handleExchangeCode = () => authorize(async account => {
  const code = oauthFlowRef.value?.authCode.trim()
  const sessionId = currentSessionId.value
  if (!code || !sessionId) return null
  const proxyId = account.proxy_id
  const callbackState = oauthFlowRef.value?.oauthState
  if (isOpenAI.value) {
    const state = callbackState || openaiOAuth.oauthState.value
    const info = await openaiOAuth.exchangeAuthCode(code, sessionId, state, proxyId)
    return info && { type: 'oauth', credentials: openaiOAuth.buildCredentials(info), extra: openaiOAuth.buildExtraInfo(info) }
  }
  if (isGemini.value) {
    const tier = account.credentials?.tier_id
    const info = await geminiOAuth.exchangeAuthCode({
      code, sessionId, proxyId, state: callbackState || geminiOAuth.state.value,
      oauthType: geminiOAuthType.value, tierId: typeof tier === 'string' ? tier : undefined
    })
    return info && { type: 'oauth', credentials: geminiOAuth.buildCredentials(info), extra: geminiOAuth.buildExtraInfo(info) }
  }
  if (isAntigravity.value) {
    const info = await antigravityOAuth.exchangeAuthCode({
      code, sessionId, proxyId, state: callbackState || antigravityOAuth.state.value
    })
    return info && { type: 'oauth', credentials: antigravityOAuth.buildCredentials(info) }
  }
  if (isGrok.value) {
    const info = await grokOAuth.exchangeAuthCode({
      code, sessionId, proxyId, state: callbackState || grokOAuth.state.value
    })
    return info && { type: 'oauth', credentials: grokOAuth.buildCredentials(info), extra: grokOAuth.buildExtraInfo(info) }
  }
  const type = addMethod.value
  const endpoint = type === 'oauth' ? '/admin/accounts/exchange-code' : '/admin/accounts/exchange-setup-token-code'
  const credentials = await adminAPI.accounts.exchangeCode(endpoint, {
    session_id: sessionId, code, ...(proxyId ? { proxy_id: proxyId } : {})
  })
  return { type, credentials, extra: claudeOAuth.buildExtraInfo(credentials) }
})

const handleCookieAuth = (sessionKey: string) => authorize(async account => {
  if (!isAnthropic.value) return null
  const type = addMethod.value
  const endpoint = type === 'oauth' ? '/admin/accounts/cookie-auth' : '/admin/accounts/setup-token-cookie-auth'
  const credentials = await adminAPI.accounts.exchangeCode(endpoint, {
    session_id: '', code: sessionKey.trim(), ...(account.proxy_id ? { proxy_id: account.proxy_id } : {})
  })
  return { type, credentials, extra: claudeOAuth.buildExtraInfo(credentials) }
})

const handleValidateRefreshToken = (input: string) => authorize(async account => {
  const token = input.trim().split('\n')[0].trim()
  if (!token) return null
  if (isOpenAI.value) {
    const clientId = account.credentials?.client_id
    const info = await openaiOAuth.validateRefreshToken(token, account.proxy_id, typeof clientId === 'string' ? clientId : undefined)
    return info && {
      type: 'oauth', credentials: { refresh_token: token, ...openaiOAuth.buildCredentials(info) },
      extra: openaiOAuth.buildExtraInfo(info)
    }
  }
  if (isAntigravity.value) {
    const info = await antigravityOAuth.validateRefreshToken(token, account.proxy_id)
    return info && { type: 'oauth', credentials: antigravityOAuth.buildCredentials(info, token) }
  }
  if (!isGrok.value) return null
  const info = await grokOAuth.validateRefreshToken(token, account.proxy_id)
  return info && { type: 'oauth', credentials: grokOAuth.buildCredentials(info), extra: grokOAuth.buildExtraInfo(info) }
})

const handleGrokImportSSO = (input: string) => authorize(async account => {
  const token = input.trim().split('\n')[0].trim()
  if (!isGrok.value || !token) return null
  const info = await grokOAuth.validateSSOToken(token, account.proxy_id)
  return info && { type: 'oauth', credentials: grokOAuth.buildCredentials(info), extra: grokOAuth.buildExtraInfo(info) }
})
</script>
