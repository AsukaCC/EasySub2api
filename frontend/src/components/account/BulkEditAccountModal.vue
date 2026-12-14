<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.bulkEdit.title')"
    width="wide"
    @close="handleClose"
  >
    <form id="bulk-edit-account-form" class="components-account-bulk-edit-account-modal__form" @submit.prevent="() => handleSubmit()">
      <!-- Info -->
      <div class="components-account-bulk-edit-account-modal__panel">
        <p class="components-account-bulk-edit-account-modal__description">
          <svg class="components-account-bulk-edit-account-modal__icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
          {{ t('admin.accounts.bulkEdit.selectionInfo', { count: targetMode === 'filtered' ? targetPreviewCount : accountIds.length }) }}
        </p>
      </div>

      <!-- Mixed platform warning -->
      <div v-if="isMixedPlatform" class="components-account-bulk-edit-account-modal__panel-2">
        <p class="components-account-bulk-edit-account-modal__description-2">
          <svg class="components-account-bulk-edit-account-modal__icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          {{ t('admin.accounts.bulkEdit.mixedPlatformWarning', { platforms: targetSelectedPlatforms.join(', ') }) }}
        </p>
      </div>

      <!-- OpenAI passthrough -->
      <div v-if="allOpenAIOAuthOnly" class="components-account-bulk-edit-account-modal__panel-3">
        <label class="input-label">
          <input v-model="applyResetOptions" type="checkbox" />
          {{ t('admin.accounts.openai.bulkResetCredit') }}
        </label>
        <OpenAIResetCreditFields v-if="applyResetOptions" v-model="resetOptions" />
      </div>
      <div v-if="canEditTier" class="components-account-bulk-edit-account-modal__panel-3">
        <label class="input-label">
          <input v-model="applyTier" type="checkbox" />
          {{ t('admin.accounts.openai.bulkDefaultTier') }}
        </label>
        <label v-if="applyTier" class="input-label">
          <input v-model="ignoreDefaultTier" type="checkbox" />
          {{ t('admin.accounts.openai.ignoreDefaultTier') }}
        </label>
        <p class="components-account-bulk-edit-account-modal__description-3">{{ t('admin.accounts.openai.ignoreDefaultTierDesc') }}</p>
      </div>
      <div
        v-if="allOpenAIPassthroughCapable"
        class="components-account-bulk-edit-account-modal__panel-3"
      >
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-openai-passthrough-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-passthrough-enabled"
            >
              {{ t('admin.accounts.openai.oauthPassthrough') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.oauthPassthroughDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAIPassthrough"
            id="bulk-edit-openai-passthrough-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-passthrough-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-passthrough-body"
          :class="!enableOpenAIPassthrough && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-openai-passthrough-label"
        >
          <button
            id="bulk-edit-openai-passthrough-toggle"
            type="button"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              openaiPassthroughEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="openaiPassthroughEnabled = !openaiPassthroughEnabled"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                openaiPassthroughEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>
        </div>
      </div>

      <!-- OpenAI Codex namespace 工具摊平（兼容开关，仅 OAuth） -->
      <div
        v-if="allOpenAIOAuthOnly"
        class="components-account-bulk-edit-account-modal__panel-3"
      >
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-openai-flatten-namespaces-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-flatten-namespaces-enabled"
            >
              {{ t('admin.accounts.openai.flattenNamespaces') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.flattenNamespacesDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAIFlattenNamespaces"
            id="bulk-edit-openai-flatten-namespaces-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-flatten-namespaces-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-flatten-namespaces-body"
          :class="!enableOpenAIFlattenNamespaces && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-openai-flatten-namespaces-label"
        >
          <button
            id="bulk-edit-openai-flatten-namespaces-toggle"
            type="button"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              openaiFlattenNamespacesEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="openaiFlattenNamespacesEnabled = !openaiFlattenNamespacesEnabled"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                openaiFlattenNamespacesEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>
        </div>
      </div>

      <!-- OpenAI API long-context billing -->
      <div
        v-if="allOpenAIPassthroughCapable"
        class="components-account-bulk-edit-account-modal__panel-3"
      >
        <div class="components-account-bulk-edit-account-modal__panel-6">
          <div class="components-account-bulk-edit-account-modal__panel-7">
            <label
              id="bulk-edit-openai-long-context-billing-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-long-context-billing-enabled"
            >
              {{ t('admin.accounts.openai.longContextBilling') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.longContextBillingDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAILongContextBilling"
            id="bulk-edit-openai-long-context-billing-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-long-context-billing-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-long-context-billing-body"
          :class="!enableOpenAILongContextBilling && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-openai-long-context-billing-label"
        >
          <button
            type="button"
            data-testid="bulk-edit-openai-long-context-billing-toggle"
            role="switch"
            :disabled="!enableOpenAILongContextBilling"
            :aria-checked="openAILongContextBillingEnabled"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              openAILongContextBillingEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="openAILongContextBillingEnabled = !openAILongContextBillingEnabled"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                openAILongContextBillingEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>
        </div>
        <p
          class="components-account-bulk-edit-account-modal__description-4"
          data-testid="bulk-edit-openai-long-context-shadow-hint"
        >
          {{ t('admin.accounts.bulkEdit.longContextShadowHint') }}
        </p>
      </div>

      <!-- OpenAI images: size tier routing -->
      <div
        v-if="allOpenAIPassthroughCapable"
        class="bulk-img-tiers"
      >
        <div class="bulk-img-tiers__header">
          <label
            id="bulk-edit-openai-image-size-tiers-label"
            class="input-label bulk-img-tiers__label"
            for="bulk-edit-openai-image-size-tiers-enabled"
          >
            {{ t('admin.accounts.openai.imageSizeTiers') }}
          </label>
          <input
            v-model="enableOpenAIImageSizeTiers"
            id="bulk-edit-openai-image-size-tiers-enabled"
            data-testid="bulk-edit-openai-image-size-tiers-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-image-size-tiers-body"
            class="bulk-img-tiers__check"
          />
        </div>
        <div
          id="bulk-edit-openai-image-size-tiers-body"
          :class="{ 'bulk-img-tiers__body--off': !enableOpenAIImageSizeTiers }"
          role="group"
          aria-labelledby="bulk-edit-openai-image-size-tiers-label"
        >
          <OpenAIImageSizeTiersField
            v-model="openAIImageSizeTiers"
            :disabled="!enableOpenAIImageSizeTiers"
            hide-label
            test-id-prefix="bulk-edit-openai-image-size-tier"
          />
        </div>
      </div>

      <!-- Base URL (API Key only) -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-base-url-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-base-url-enabled"
          >
            {{ t('admin.accounts.baseUrl') }}
          </label>
          <input
            v-model="enableBaseUrl"
            id="bulk-edit-base-url-enabled"
            type="checkbox"
            aria-controls="bulk-edit-base-url"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <input
          v-model="baseUrl"
          id="bulk-edit-base-url"
          type="text"
          :disabled="!enableBaseUrl"
          class="input"
          :class="!enableBaseUrl && 'components-account-bulk-edit-account-modal__field-3'"
          :placeholder="t('admin.accounts.bulkEdit.baseUrlPlaceholder')"
          aria-labelledby="bulk-edit-base-url-label"
        />
        <GrokBaseUrlPresets
          v-if="allTargetsGrok"
          class="components-account-bulk-edit-account-modal__grok-base-url-presets"
          @select="baseUrl = $event; enableBaseUrl = true"
        />
        <p class="input-hint">
          {{ t('admin.accounts.bulkEdit.baseUrlNotice') }}
        </p>
      </div>

      <!-- Model restriction -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-model-restriction-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-model-restriction-enabled"
          >
            {{ t('admin.accounts.modelRestriction') }}
          </label>
          <input
            v-model="enableModelRestriction"
            id="bulk-edit-model-restriction-enabled"
            type="checkbox"
            aria-controls="bulk-edit-model-restriction-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>

        <div
          id="bulk-edit-model-restriction-body"
          :class="!enableModelRestriction && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-model-restriction-label"
        >
          <div
            v-if="isOpenAIModelRestrictionDisabled"
            class="components-account-bulk-edit-account-modal__panel-8"
          >
            <p class="components-account-bulk-edit-account-modal__description-5">
              {{ t('admin.accounts.openai.modelRestrictionDisabledByPassthrough') }}
            </p>
          </div>

          <template v-else>
            <p v-if="isMixedPlatform" class="input-hint">
              {{ t('admin.accounts.bulkEdit.modelRestrictionSinglePlatform') }}
            </p>

            <!-- Mode Toggle -->
            <div
              class="components-account-bulk-edit-account-modal__panel-9"
            >
              <button
                type="button"
                :class="[
                  'components-account-bulk-edit-account-modal__action-8',
                  modelRestrictionMode === 'whitelist'
                    ? 'components-account-bulk-edit-account-modal__action-9'
                    : 'components-account-bulk-edit-account-modal__action-10'
                ]"
                @click="modelRestrictionMode = 'whitelist'"
              >
                <svg
                  class="components-account-bulk-edit-account-modal__icon-2"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
                  />
                </svg>
                {{ t('admin.accounts.modelWhitelist') }}
              </button>
              <button
                type="button"
                :class="[
                  'components-account-bulk-edit-account-modal__action-8',
                  modelRestrictionMode === 'mapping'
                    ? 'components-account-bulk-edit-account-modal__action-11'
                    : 'components-account-bulk-edit-account-modal__action-10'
                ]"
                @click="modelRestrictionMode = 'mapping'"
              >
                <svg
                  class="components-account-bulk-edit-account-modal__icon-2"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4"
                  />
                </svg>
                {{ t('admin.accounts.modelMapping') }}
              </button>
            </div>

            <!-- Whitelist Mode -->
            <div
              v-if="modelRestrictionMode === 'whitelist'"
            >
              <div class="components-account-bulk-edit-account-modal__panel-10">
                <p class="components-account-bulk-edit-account-modal__description-6">
                  <svg
                    class="components-account-bulk-edit-account-modal__icon-3"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                  {{ t('admin.accounts.selectAllowedModels') }}
                </p>
              </div>

              <ModelWhitelistSelector
                :model-value="allowedModels"
                :platforms="targetSelectedPlatforms"
                :account-id="upstreamAccountId"
                :account-type="upstreamAccountType"
                :sync-platform="upstreamAccountPlatform"
                @update:model-value="handleAllowedModelsUpdate"
                @upstream-synced="handleUpstreamModelsSynced"
              />

              <p class="components-account-bulk-edit-account-modal__description-7">
                {{ t('admin.accounts.selectedModels', { count: allowedModels.length }) }}
                <span v-if="allowedModels.length === 0">{{
                  t('admin.accounts.supportsAllModels')
                }}</span>
              </p>
            </div>

            <!-- Mapping Mode -->
            <div v-else>
              <div class="components-account-bulk-edit-account-modal__panel-11">
                <p class="components-account-bulk-edit-account-modal__description-8">
                  <svg
                    class="components-account-bulk-edit-account-modal__icon-3"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                  {{ t('admin.accounts.mapRequestModels') }}
                </p>
              </div>

              <!-- Model Mapping List -->
              <div v-if="modelMappings.length > 0" class="components-account-bulk-edit-account-modal__panel-12">
                <div
                  v-for="(mapping, index) in modelMappings"
                  :key="index"
                  class="components-account-bulk-edit-account-modal__panel-13"
                >
                  <input
                    v-model="mapping.from"
                    type="text"
                    class="components-account-bulk-edit-account-modal__panel-7 input"
                    :placeholder="t('admin.accounts.requestModel')"
                  />
                  <svg
                    class="components-account-bulk-edit-account-modal__icon-4"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M14 5l7 7m0 0l-7 7m7-7H3"
                    />
                  </svg>
                  <input
                    v-model="mapping.to"
                    type="text"
                    class="components-account-bulk-edit-account-modal__panel-7 input"
                    :placeholder="t('admin.accounts.actualModel')"
                  />
                  <Select
                    v-if="modelRestrictionPlatform === 'openai'"
                    v-model="mapping.reasoning_effort"
                    :options="reasoningEffortOptions"
                    :placeholder="t('admin.accounts.reasoningEffortFollowRequest')"
                    :aria-label="t('admin.accounts.reasoningEffort')"
                    :searchable="false"
                    clearable
                    class="components-account-bulk-edit-account-modal__panel-7"
                  />
                  <button
                    type="button"
                    class="components-account-bulk-edit-account-modal__action"
                    @click="removeModelMapping(index)"
                  >
                    <svg class="components-account-bulk-edit-account-modal__icon-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="2"
                        d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                      />
                    </svg>
                  </button>
                </div>
              </div>

              <button
                type="button"
                class="components-account-bulk-edit-account-modal__action-2"
                @click="addModelMapping"
              >
                <svg
                  class="components-account-bulk-edit-account-modal__icon-3"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M12 4v16m8-8H4"
                  />
                </svg>
                {{ t('admin.accounts.addMapping') }}
              </button>

              <!-- Quick Add Buttons -->
              <div class="components-account-bulk-edit-account-modal__panel-14">
                <button
                  v-for="preset in filteredPresets"
                  :key="preset.label"
                  type="button"
                  :class="['components-account-bulk-edit-account-modal__action-12', preset.color]"
                  @click="addPresetMapping(preset.from, preset.to)"
                >
                  + {{ preset.label }}
                </button>
              </div>
            </div>
          </template>
        </div>
      </div>

      <!-- Custom error codes -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div>
            <label
              id="bulk-edit-custom-error-codes-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-custom-error-codes-enabled"
            >
              {{ t('admin.accounts.customErrorCodes') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.customErrorCodesHint') }}
            </p>
          </div>
          <input
            v-model="enableCustomErrorCodes"
            id="bulk-edit-custom-error-codes-enabled"
            type="checkbox"
            aria-controls="bulk-edit-custom-error-codes-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>

        <div v-if="enableCustomErrorCodes" id="bulk-edit-custom-error-codes-body" class="components-account-bulk-edit-account-modal__panel-15">
          <div class="components-account-bulk-edit-account-modal__panel-8">
            <p class="components-account-bulk-edit-account-modal__description-5">
              <Icon name="exclamationTriangle" size="sm" class="components-account-bulk-edit-account-modal__icon-6" :stroke-width="2" />
              {{ t('admin.accounts.customErrorCodesWarning') }}
            </p>
          </div>

          <!-- Error Code Buttons -->
          <div class="components-account-bulk-edit-account-modal__panel-14">
            <button
              v-for="code in commonErrorCodes"
              :key="code.value"
              type="button"
              :class="[
                'components-account-bulk-edit-account-modal__action-13',
                selectedErrorCodes.includes(code.value)
                  ? 'components-account-bulk-edit-account-modal__action-14'
                  : 'components-account-bulk-edit-account-modal__action-10'
              ]"
              @click="toggleErrorCode(code.value)"
            >
              {{ code.value }} {{ code.label }}
            </button>
          </div>

          <!-- Manual input -->
          <div class="components-account-bulk-edit-account-modal__panel-13">
            <input
              v-model="customErrorCodeInput"
              id="bulk-edit-custom-error-code-input"
              type="number"
              min="100"
              max="599"
              class="components-account-bulk-edit-account-modal__panel-7 input"
              :placeholder="t('admin.accounts.enterErrorCode')"
              aria-labelledby="bulk-edit-custom-error-codes-label"
              @keyup.enter="addCustomErrorCode"
            />
            <button type="button" class="components-account-bulk-edit-account-modal__action-3 btn btn-secondary" @click="addCustomErrorCode">
              <svg class="components-account-bulk-edit-account-modal__icon-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 4v16m8-8H4"
                />
              </svg>
            </button>
          </div>

          <!-- Selected codes summary -->
          <div class="components-account-bulk-edit-account-modal__panel-16">
            <span
              v-for="code in selectedErrorCodes.sort((a, b) => a - b)"
              :key="code"
              class="components-account-bulk-edit-account-modal__text"
            >
              {{ code }}
              <button
                type="button"
                class="components-account-bulk-edit-account-modal__action-4"
                @click="removeErrorCode(code)"
              >
                <Icon name="x" size="xs" class="components-account-bulk-edit-account-modal__icon-7" :stroke-width="2" />
              </button>
            </span>
            <span v-if="selectedErrorCodes.length === 0" class="components-account-bulk-edit-account-modal__text-2">
              {{ t('admin.accounts.noneSelectedUsesDefault') }}
            </span>
          </div>
        </div>
      </div>

      <!-- Intercept warmup requests (Anthropic only) -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-17">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-intercept-warmup-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-intercept-warmup-enabled"
            >
              {{ t('admin.accounts.interceptWarmupRequests') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.interceptWarmupRequestsDesc') }}
            </p>
          </div>
          <input
            v-model="enableInterceptWarmup"
            id="bulk-edit-intercept-warmup-enabled"
            type="checkbox"
            aria-controls="bulk-edit-intercept-warmup-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div v-if="enableInterceptWarmup" id="bulk-edit-intercept-warmup-body" class="components-account-bulk-edit-account-modal__panel-18">
          <button
            type="button"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              interceptWarmupRequests ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="interceptWarmupRequests = !interceptWarmupRequests"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                interceptWarmupRequests ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>
        </div>
      </div>

      <!-- Header Override (anthropic/openai apikey only) -->
      <div v-if="allHeaderOverrideCapable" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-17">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-header-override-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-header-override-enabled"
            >
              {{ t('admin.accounts.headerOverride.title') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.headerOverride.hint') }}
            </p>
          </div>
          <input
            v-model="enableHeaderOverride"
            id="bulk-edit-header-override-enabled"
            type="checkbox"
            aria-controls="bulk-edit-header-override-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div v-if="enableHeaderOverride" id="bulk-edit-header-override-body" class="components-account-bulk-edit-account-modal__panel-19">
          <button
            type="button"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              headerOverrideEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="headerOverrideEnabled = !headerOverrideEnabled"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                headerOverrideEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>

          <div v-if="headerOverrideEnabled" class="components-account-bulk-edit-account-modal__panel-15">
            <div class="components-account-bulk-edit-account-modal__panel-20">
              <p class="components-account-bulk-edit-account-modal__description-6">
                <Icon name="exclamationCircle" size="sm" class="components-account-bulk-edit-account-modal__icon-6" :stroke-width="2" />
                {{ t('admin.accounts.headerOverride.info') }}
              </p>
            </div>

            <p class="components-account-bulk-edit-account-modal__description-9">
              {{ t('admin.accounts.headerOverride.bulkReplaceHint') }}
            </p>

            <HeaderOverrideEditor
              :rows="headerOverrideRows"
              @update:rows="headerOverrideRows = $event"
            />
          </div>
          <p v-else class="components-account-bulk-edit-account-modal__description-7">
            {{ t('admin.accounts.headerOverride.bulkDisableHint') }}
          </p>
        </div>
      </div>

      <!-- Proxy -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-proxy-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-proxy-enabled"
          >
            {{ t('admin.accounts.proxy') }}
          </label>
          <input
            v-model="enableProxy"
            id="bulk-edit-proxy-enabled"
            type="checkbox"
            aria-controls="bulk-edit-proxy-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div id="bulk-edit-proxy-body" :class="!enableProxy && 'components-account-bulk-edit-account-modal__panel-27'">
          <ProxySelector
            v-model="proxyId"
            :proxies="proxies"
            aria-labelledby="bulk-edit-proxy-label"
          />
        </div>
      </div>

      <!-- Concurrency & Priority -->
      <div class="components-account-bulk-edit-account-modal__panel-21">
        <div>
          <div class="components-account-bulk-edit-account-modal__panel-4">
            <label
              id="bulk-edit-concurrency-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-concurrency-enabled"
            >
              {{ t('admin.accounts.concurrency') }}
            </label>
            <input
              v-model="enableConcurrency"
              id="bulk-edit-concurrency-enabled"
              type="checkbox"
              aria-controls="bulk-edit-concurrency"
              class="components-account-bulk-edit-account-modal__field"
            />
          </div>
          <input
            v-model.number="concurrency"
            id="bulk-edit-concurrency"
            type="number"
            min="1"
            :disabled="!enableConcurrency"
            class="input"
            :class="!enableConcurrency && 'components-account-bulk-edit-account-modal__field-3'"
            aria-labelledby="bulk-edit-concurrency-label"
            @input="concurrency = Math.max(1, concurrency || 1)"
          />
        </div>
        <div>
          <div class="components-account-bulk-edit-account-modal__panel-4">
            <label
              id="bulk-edit-load-factor-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-load-factor-enabled"
            >
              {{ t('admin.accounts.loadFactor') }}
            </label>
            <input
              v-model="enableLoadFactor"
              id="bulk-edit-load-factor-enabled"
              type="checkbox"
              aria-controls="bulk-edit-load-factor"
              class="components-account-bulk-edit-account-modal__field"
            />
          </div>
          <input
            v-model.number="loadFactor"
            id="bulk-edit-load-factor"
            type="number"
            min="1"
            :disabled="!enableLoadFactor"
            class="input"
            :class="!enableLoadFactor && 'components-account-bulk-edit-account-modal__field-3'"
            aria-labelledby="bulk-edit-load-factor-label"
            @input="loadFactor = (loadFactor &amp;&amp; loadFactor >= 1) ? loadFactor : null"
          />
          <p class="input-hint">{{ t('admin.accounts.loadFactorHint') }}</p>
        </div>
        <div>
          <div class="components-account-bulk-edit-account-modal__panel-4">
            <label
              id="bulk-edit-priority-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-priority-enabled"
            >
              {{ t('admin.accounts.priority') }}
            </label>
            <input
              v-model="enablePriority"
              id="bulk-edit-priority-enabled"
              type="checkbox"
              aria-controls="bulk-edit-priority"
              class="components-account-bulk-edit-account-modal__field"
            />
          </div>
          <input
            v-model.number="priority"
            id="bulk-edit-priority"
            type="number"
            min="1"
            :disabled="!enablePriority"
            class="input"
            :class="!enablePriority && 'components-account-bulk-edit-account-modal__field-3'"
            aria-labelledby="bulk-edit-priority-label"
          />
        </div>
        <div>
          <div class="components-account-bulk-edit-account-modal__panel-4">
            <label
              id="bulk-edit-rate-multiplier-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-rate-multiplier-enabled"
            >
              {{ t('admin.accounts.billingRateMultiplier') }}
            </label>
            <input
              v-model="enableRateMultiplier"
              id="bulk-edit-rate-multiplier-enabled"
              type="checkbox"
              aria-controls="bulk-edit-rate-multiplier"
              class="components-account-bulk-edit-account-modal__field"
            />
          </div>
          <input
            v-model.number="rateMultiplier"
            id="bulk-edit-rate-multiplier"
            type="number"
            min="0"
            step="0.01"
            :disabled="!enableRateMultiplier"
            class="input"
            :class="!enableRateMultiplier && 'components-account-bulk-edit-account-modal__field-3'"
            aria-labelledby="bulk-edit-rate-multiplier-label"
          />
          <p class="input-hint">{{ t('admin.accounts.billingRateMultiplierHint') }}</p>
          <p
            v-if="enableRateMultiplier"
            class="components-account-bulk-edit-account-modal__description-10"
            data-testid="bulk-rate-sync-warning"
          >
            <Icon name="exclamationTriangle" size="xs" class="components-account-bulk-edit-account-modal__icon-8" />
            <span>{{ t('admin.accounts.bulkEdit.rateSyncWarning') }}</span>
          </p>
        </div>
      </div>

      <!-- Status -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-status-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-status-enabled"
          >
            {{ t('common.status') }}
          </label>
          <input
            v-model="enableStatus"
            id="bulk-edit-status-enabled"
            type="checkbox"
            aria-controls="bulk-edit-status"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div id="bulk-edit-status" :class="!enableStatus && 'components-account-bulk-edit-account-modal__panel-27'">
          <Select
            v-model="status"
            :options="statusOptions"
            aria-labelledby="bulk-edit-status-label"
          />
        </div>
      </div>

      <!-- OpenAI OAuth WS mode -->
      <div v-if="allOpenAIOAuth" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-openai-ws-mode-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-openai-ws-mode-enabled"
          >
            {{ t('admin.accounts.openai.wsMode') }}
          </label>
          <input
            v-model="enableOpenAIWSMode"
            id="bulk-edit-openai-ws-mode-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-ws-mode"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-ws-mode"
          :class="!enableOpenAIWSMode && 'components-account-bulk-edit-account-modal__panel-27'"
        >
          <p class="components-account-bulk-edit-account-modal__description-11">
            {{ t('admin.accounts.openai.wsModeDesc') }}
          </p>
          <p class="components-account-bulk-edit-account-modal__description-11">
            {{ t(openAIWSModeConcurrencyHintKey) }}
          </p>
          <Select
            v-model="openaiOAuthResponsesWebSocketV2Mode"
            data-testid="bulk-edit-openai-ws-mode-select"
            :options="openAIWSModeOptions"
            aria-labelledby="bulk-edit-openai-ws-mode-label"
          />
        </div>
      </div>

      <!-- OpenAI OAuth Codex CLI only -->
      <div v-if="allOpenAIOAuth" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-openai-codex-cli-only-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-openai-codex-cli-only-enabled"
          >
            {{ t('admin.accounts.openai.codexCLIOnly') }}
          </label>
          <input
            v-model="enableCodexCLIOnly"
            id="bulk-edit-openai-codex-cli-only-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-codex-cli-only"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-codex-cli-only"
          :class="!enableCodexCLIOnly && 'components-account-bulk-edit-account-modal__panel-27'"
        >
          <p class="components-account-bulk-edit-account-modal__description-11">
            {{ t('admin.accounts.openai.codexCLIOnlyDesc') }}
          </p>
          <button
            id="bulk-edit-openai-codex-cli-only-toggle"
            type="button"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              codexCLIOnlyEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="codexCLIOnlyEnabled = !codexCLIOnlyEnabled"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                codexCLIOnlyEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>
        </div>
      </div>

      <!-- OpenAI OAuth: Codex app-server -->
      <div v-if="allOpenAIOAuth" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-openai-codex-app-server-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-openai-codex-app-server-enabled"
          >
            {{ t('admin.accounts.openai.codexCLIOnlyAppServer') }}
          </label>
          <input
            v-model="enableCodexCLIOnlyAppServer"
            id="bulk-edit-openai-codex-app-server-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-codex-app-server"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-codex-app-server"
          :class="!enableCodexCLIOnlyAppServer && 'components-account-bulk-edit-account-modal__panel-27'"
        >
          <p class="components-account-bulk-edit-account-modal__description-11">
            {{ t('admin.accounts.openai.codexCLIOnlyAppServerDesc') }}
          </p>
          <button
            id="bulk-edit-openai-codex-app-server-toggle"
            type="button"
            :class="[
              'components-account-bulk-edit-account-modal__action-5',
              codexCLIOnlyAppServerEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
            ]"
            @click="codexCLIOnlyAppServerEnabled = !codexCLIOnlyAppServerEnabled"
          >
            <span
              :class="[
                'components-account-bulk-edit-account-modal__text-6',
                codexCLIOnlyAppServerEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
              ]"
            />
          </button>
        </div>
      </div>

      <div
        v-if="allOpenAIPassthroughCapable"
        class="components-account-bulk-edit-account-modal__panel-3"
      >
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label class="components-account-bulk-edit-account-modal__label input-label" for="bulk-edit-strict-mode-enabled">{{ t('admin.accounts.openai.strictMode') }}</label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.strictModeDesc') }}
            </p>
          </div>
          <input
            id="bulk-edit-strict-mode-enabled"
            v-model="applyStrictMode"
            type="checkbox"
            :aria-label="t('admin.accounts.openai.strictMode')"
            class="components-account-bulk-edit-account-modal__field"
          />
          <Toggle
            id="bulk-edit-strict-mode-toggle"
            v-model="strictMode"
            :disabled="!applyStrictMode"
            :aria-label="t('admin.accounts.openai.strictMode')"
          />
        </div>
      </div>

      <!-- Codex 指纹收敛模式（仅 OpenAI OAuth） -->
      <div v-if="allOpenAIOAuth" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label class="components-account-bulk-edit-account-modal__label input-label">{{ t('admin.accounts.openai.codexFingerprintMode') }}</label>
          <input
            v-model="enableCodexFingerprintMode"
            type="checkbox"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div :class="!enableCodexFingerprintMode && 'components-account-bulk-edit-account-modal__panel-27'">
          <p class="components-account-bulk-edit-account-modal__description-12">
            {{ t('admin.accounts.openai.codexFingerprintModeDesc') }}
          </p>
          <Select v-model="codexFingerprintMode" data-testid="bulk-codex-fingerprint-mode-select" :options="codexFingerprintModeOptions" />
        </div>
      </div>

      <!-- Upstream billing auto probe (any API-key platform) -->
      <div v-if="allBillingProbeCapable" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-upstream-billing-auto-probe-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-upstream-billing-auto-probe-enabled"
            >
              {{ t('admin.accounts.upstreamBilling.autoProbe') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.upstreamBilling.autoProbeHint') }}
            </p>
          </div>
          <input
            v-model="enableUpstreamBillingAutoProbe"
            id="bulk-edit-upstream-billing-auto-probe-enabled"
            type="checkbox"
            aria-controls="bulk-edit-upstream-billing-auto-probe"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-upstream-billing-auto-probe"
          :class="!enableUpstreamBillingAutoProbe && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-upstream-billing-auto-probe-label"
        >
          <Select
            v-model="upstreamBillingAutoProbeMode"
            :disabled="!enableUpstreamBillingAutoProbe"
            data-testid="bulk-edit-upstream-billing-auto-probe-select"
            :options="upstreamBillingAutoProbeOptions"
            aria-labelledby="bulk-edit-upstream-billing-auto-probe-label"
          />
        </div>
      </div>

      <!-- OpenAI API Key endpoint capabilities -->
      <div v-if="allOpenAIAPIKey" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-6">
          <div class="components-account-bulk-edit-account-modal__panel-7">
            <label
              id="bulk-edit-openai-endpoint-capabilities-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-endpoint-capabilities-enabled"
            >
              {{ t('admin.accounts.openai.endpointCapabilities') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.endpointCapabilitiesDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAIEndpointCapabilities"
            id="bulk-edit-openai-endpoint-capabilities-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-endpoint-capabilities-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-endpoint-capabilities-body"
          :class="!enableOpenAIEndpointCapabilities && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-openai-endpoint-capabilities-label"
        >
          <div class="components-account-bulk-edit-account-modal__panel-22">
            <label
              v-for="option in openAIEndpointCapabilityOptions"
              :key="option.value"
              class="components-account-bulk-edit-account-modal__label-2"
            >
              <input
                type="checkbox"
                :disabled="!enableOpenAIEndpointCapabilities"
                class="components-account-bulk-edit-account-modal__field-2"
                :data-testid="`bulk-edit-openai-endpoint-capability-${option.value}`"
                :checked="openAIEndpointCapabilities.includes(option.value)"
                @change="toggleOpenAIEndpointCapability(option.value, $event)"
              />
              <span class="components-account-bulk-edit-account-modal__text-3">{{ option.label }}</span>
            </label>
          </div>
        </div>
      </div>

      <!-- OpenAI API Key Responses route -->
      <div v-if="allOpenAIAPIKey" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-6">
          <div class="components-account-bulk-edit-account-modal__panel-7">
            <label
              id="bulk-edit-openai-responses-mode-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-responses-mode-enabled"
            >
              {{ t('admin.accounts.openai.responsesMode') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.responsesModeDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAIResponsesMode"
            id="bulk-edit-openai-responses-mode-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-responses-mode-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-responses-mode-body"
          :class="!enableOpenAIResponsesMode && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-openai-responses-mode-label"
        >
          <Select
            v-model="openAIResponsesMode"
            :disabled="!enableOpenAIResponsesMode || !openAIResponsesModeApplicable"
            data-testid="bulk-edit-openai-responses-mode-select"
            :options="openAIResponsesModeOptions"
            aria-labelledby="bulk-edit-openai-responses-mode-label"
          />
          <p
            v-if="enableOpenAIEndpointCapabilities && !openAITextGenerationCapabilityEnabled"
            class="components-account-bulk-edit-account-modal__description-13"
            data-testid="bulk-edit-openai-responses-mode-not-applicable"
          >
            {{ t('admin.accounts.openai.responsesModeTextDisabledHint') }}
          </p>
        </div>
      </div>

      <!-- OpenAI API Key WS mode -->
      <div v-if="allOpenAIAPIKey" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-openai-apikey-ws-mode-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-openai-apikey-ws-mode-enabled"
          >
            {{ t('admin.accounts.openai.wsMode') }}
          </label>
          <input
            v-model="enableOpenAIAPIKeyWSMode"
            id="bulk-edit-openai-apikey-ws-mode-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-apikey-ws-mode"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-apikey-ws-mode"
          :class="!enableOpenAIAPIKeyWSMode && 'components-account-bulk-edit-account-modal__panel-27'"
        >
          <p class="components-account-bulk-edit-account-modal__description-11">
            {{ t('admin.accounts.openai.wsModeDesc') }}
          </p>
          <p class="components-account-bulk-edit-account-modal__description-11">
            {{ t(openAIAPIKeyWSModeConcurrencyHintKey) }}
          </p>
          <Select
            v-model="openaiAPIKeyResponsesWebSocketV2Mode"
            data-testid="bulk-edit-openai-apikey-ws-mode-select"
            :options="openAIWSModeOptions"
            aria-labelledby="bulk-edit-openai-apikey-ws-mode-label"
          />
        </div>
      </div>

      <!-- OpenAI Compact mode -->
      <div v-if="allOpenAIPassthroughCapable" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-openai-compact-mode-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-compact-mode-enabled"
            >
              {{ t('admin.accounts.openai.compactMode') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.compactModeDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAICompactMode"
            id="bulk-edit-openai-compact-mode-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-compact-mode"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-compact-mode"
          :class="!enableOpenAICompactMode && 'components-account-bulk-edit-account-modal__panel-27'"
        >
          <Select
            v-model="openAICompactMode"
            data-testid="bulk-edit-openai-compact-mode-select"
            :options="openAICompactModeOptions"
            aria-labelledby="bulk-edit-openai-compact-mode-label"
          />
        </div>
      </div>

      <!-- OpenAI Compact model mapping -->
      <div v-if="allOpenAIPassthroughCapable" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <div class="components-account-bulk-edit-account-modal__panel-5">
            <label
              id="bulk-edit-openai-compact-model-mapping-label"
              class="components-account-bulk-edit-account-modal__label input-label"
              for="bulk-edit-openai-compact-model-mapping-enabled"
            >
              {{ t('admin.accounts.openai.compactModelMapping') }}
            </label>
            <p class="components-account-bulk-edit-account-modal__description-3">
              {{ t('admin.accounts.openai.compactModelMappingDesc') }}
            </p>
          </div>
          <input
            v-model="enableOpenAICompactModelMapping"
            id="bulk-edit-openai-compact-model-mapping-enabled"
            type="checkbox"
            aria-controls="bulk-edit-openai-compact-model-mapping"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div
          id="bulk-edit-openai-compact-model-mapping"
          :class="!enableOpenAICompactModelMapping && 'components-account-bulk-edit-account-modal__panel-27'"
        >
          <div v-if="openAICompactModelMappings.length > 0" class="components-account-bulk-edit-account-modal__panel-12">
            <div
              v-for="(mapping, index) in openAICompactModelMappings"
              :key="index"
              class="components-account-bulk-edit-account-modal__panel-13"
            >
              <input
                v-model="mapping.from"
                type="text"
                class="components-account-bulk-edit-account-modal__panel-7 input"
                :placeholder="t('admin.accounts.fromModel')"
                data-testid="bulk-edit-openai-compact-model-mapping-input"
              />
              <span class="components-account-bulk-edit-account-modal__text-4">→</span>
              <input
                v-model="mapping.to"
                type="text"
                class="components-account-bulk-edit-account-modal__panel-7 input"
                :placeholder="t('admin.accounts.toModel')"
                data-testid="bulk-edit-openai-compact-model-mapping-input"
              />
              <button
                type="button"
                class="components-account-bulk-edit-account-modal__action"
                @click="removeOpenAICompactModelMapping(index)"
              >
                <Icon name="trash" size="sm" />
              </button>
            </div>
          </div>
          <button
            type="button"
            class="components-account-bulk-edit-account-modal__action-2"
            data-testid="bulk-edit-openai-compact-model-mapping-add"
            @click="addOpenAICompactModelMapping"
          >
            + {{ t('admin.accounts.addMapping') }}
          </button>
        </div>
      </div>

      <!-- RPM Limit (仅全部为 Anthropic OAuth/SetupToken 时显示) -->
      <div v-if="allAnthropicOAuthOrSetupToken" class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-rpm-limit-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-rpm-limit-enabled"
          >
            {{ t('admin.accounts.quotaControl.rpmLimit.label') }}
          </label>
          <input
            v-model="enableRpmLimit"
            id="bulk-edit-rpm-limit-enabled"
            type="checkbox"
            aria-controls="bulk-edit-rpm-limit-body"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>

        <div
          id="bulk-edit-rpm-limit-body"
          :class="!enableRpmLimit && 'components-account-bulk-edit-account-modal__panel-27'"
          role="group"
          aria-labelledby="bulk-edit-rpm-limit-label"
        >
          <div class="components-account-bulk-edit-account-modal__panel-4">
            <span class="components-account-bulk-edit-account-modal__text-5">{{ t('admin.accounts.quotaControl.rpmLimit.hint') }}</span>
            <button
              type="button"
              @click="rpmLimitEnabled = !rpmLimitEnabled"
              :class="[
                'components-account-bulk-edit-account-modal__action-5',
                rpmLimitEnabled ? 'components-account-bulk-edit-account-modal__action-6' : 'components-account-bulk-edit-account-modal__action-7'
              ]"
            >
              <span
                :class="[
                  'components-account-bulk-edit-account-modal__text-6',
                  rpmLimitEnabled ? 'toggle-thumb--on' : 'components-account-bulk-edit-account-modal__text-7'
                ]"
              />
            </button>
          </div>

          <div v-if="rpmLimitEnabled" class="components-account-bulk-edit-account-modal__panel-15">
            <div>
              <label class="components-account-bulk-edit-account-modal__label-3 input-label">{{ t('admin.accounts.quotaControl.rpmLimit.baseRpm') }}</label>
              <input
                v-model.number="bulkBaseRpm"
                type="number"
                min="1"
                max="1000"
                step="1"
                class="input"
                :placeholder="t('admin.accounts.quotaControl.rpmLimit.baseRpmPlaceholder')"
              />
              <p class="input-hint">{{ t('admin.accounts.quotaControl.rpmLimit.baseRpmHint') }}</p>
            </div>

            <div>
              <label class="components-account-bulk-edit-account-modal__label-3 input-label">{{ t('admin.accounts.quotaControl.rpmLimit.strategy') }}</label>
              <div class="components-account-bulk-edit-account-modal__panel-23">
                <button
                  type="button"
                  @click="bulkRpmStrategy = 'tiered'"
                  :class="[
                    'components-account-bulk-edit-account-modal__action-15',
                    bulkRpmStrategy === 'tiered'
                      ? 'components-account-bulk-edit-account-modal__action-9'
                      : 'components-account-bulk-edit-account-modal__action-10'
                  ]"
                >
                  {{ t('admin.accounts.quotaControl.rpmLimit.strategyTiered') }}
                </button>
                <button
                  type="button"
                  @click="bulkRpmStrategy = 'sticky_exempt'"
                  :class="[
                    'components-account-bulk-edit-account-modal__action-15',
                    bulkRpmStrategy === 'sticky_exempt'
                      ? 'components-account-bulk-edit-account-modal__action-9'
                      : 'components-account-bulk-edit-account-modal__action-10'
                  ]"
                >
                  {{ t('admin.accounts.quotaControl.rpmLimit.strategyStickyExempt') }}
                </button>
              </div>
            </div>

            <div v-if="bulkRpmStrategy === 'tiered'">
              <label class="components-account-bulk-edit-account-modal__label-3 input-label">{{ t('admin.accounts.quotaControl.rpmLimit.stickyBuffer') }}</label>
              <input
                v-model.number="bulkRpmStickyBuffer"
                type="number"
                min="1"
                step="1"
                class="input"
                :placeholder="t('admin.accounts.quotaControl.rpmLimit.stickyBufferPlaceholder')"
              />
              <p class="input-hint">{{ t('admin.accounts.quotaControl.rpmLimit.stickyBufferHint') }}</p>
            </div>

            </div>
          </div>

        <!-- 用户消息限速模式（独立于 RPM 开关，始终可见） -->
        <div class="components-account-bulk-edit-account-modal__panel-24">
          <label class="input-label">{{ t('admin.accounts.quotaControl.rpmLimit.userMsgQueue') }}</label>
          <p class="components-account-bulk-edit-account-modal__description-14">
            {{ t('admin.accounts.quotaControl.rpmLimit.userMsgQueueHint') }}
          </p>
          <div class="components-account-bulk-edit-account-modal__panel-25">
            <button type="button" v-for="opt in umqModeOptions" :key="opt.value"
              @click="userMsgQueueMode = userMsgQueueMode === opt.value ? null : opt.value"
              :class="[
                'components-account-bulk-edit-account-modal__action-16',
                userMsgQueueMode === opt.value
                  ? 'components-account-bulk-edit-account-modal__action-17'
                  : 'components-account-bulk-edit-account-modal__action-18'
              ]">
              {{ opt.label }}
            </button>
          </div>
        </div>
      </div>

      <!-- Groups -->
      <div class="components-account-bulk-edit-account-modal__panel-3">
        <div class="components-account-bulk-edit-account-modal__panel-4">
          <label
            id="bulk-edit-groups-label"
            class="components-account-bulk-edit-account-modal__label input-label"
            for="bulk-edit-groups-enabled"
          >
            {{ t('nav.groups') }}
          </label>
          <input
            v-model="enableGroups"
            id="bulk-edit-groups-enabled"
            type="checkbox"
            aria-controls="bulk-edit-groups"
            class="components-account-bulk-edit-account-modal__field"
          />
        </div>
        <div id="bulk-edit-groups" :class="!enableGroups && 'components-account-bulk-edit-account-modal__panel-27'">
          <GroupSelector
            v-model="groupIds"
            :groups="groups"
            aria-labelledby="bulk-edit-groups-label"
          />
        </div>
      </div>
    </form>

    <template #footer>
      <div class="components-account-bulk-edit-account-modal__panel-26">
        <button type="button" class="btn btn-secondary" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button :aria-busy="submitting"
          type="submit"
          form="bulk-edit-account-form"
          :disabled="submitting"
          class="btn btn-primary"
        >
<LoadingButtonContent :loading="submitting" :loading-text="t('admin.accounts.bulkEdit.updating')">
{{ t('admin.accounts.bulkEdit.submit') }}
</LoadingButtonContent>
        </button>
      </div>
    </template>
  </BaseDialog>

</template>

<script setup lang="ts">
import OpenAIResetCreditFields from './OpenAIResetCreditFields.vue'
import { resetCreditExtra, resetCreditOptions } from './openaiResetCredit'
import { isCustomOpenAIBaseUrl, OPENAI_IGNORE_DEFAULT_SERVICE_TIER_DOWNGRADE_EXTRA_KEY as tierKey } from './openaiServiceTierBilling'
import LoadingButtonContent from '@/components/common/LoadingButtonContent.vue'

import { ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type {
  Proxy as ProxyConfig,
  AdminGroup,
  AccountPlatform,
  AccountType,
  OpenAICompactMode,
  OpenAIEndpointCapability,
  OpenAIResponsesMode
} from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import ProxySelector from '@/components/common/ProxySelector.vue'
import GroupSelector from '@/components/common/GroupSelector.vue'
import ModelWhitelistSelector from '@/components/account/ModelWhitelistSelector.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  buildModelMappingObject as buildModelMappingPayload,
  buildModelReasoningEffortsObject,
  getPresetMappingsByPlatform
} from '@/composables/useModelWhitelist'
import HeaderOverrideEditor from '@/components/account/HeaderOverrideEditor.vue'
import {
  buildHeaderOverridesObject,
  isHeaderOverrideCapable,
  validateHeaderOverrideRows,
  HEADER_OVERRIDE_ENABLED_CREDENTIAL_KEY,
  HEADER_OVERRIDES_CREDENTIAL_KEY,
  type HeaderOverrideRow
} from '@/components/account/credentialsBuilder'
import GrokBaseUrlPresets from '@/components/account/GrokBaseUrlPresets.vue'
import OpenAIImageSizeTiersField from '@/components/account/OpenAIImageSizeTiersField.vue'
import {
  OPENAI_IMAGE_SIZE_TIERS,
  OPENAI_IMAGE_SIZE_TIERS_EXTRA_KEY,
  openAIImageSizeTiersPayload,
  type OpenAIImageSizeTier
} from '@/components/account/openaiImageSizeTiers'
import {
  OPENAI_WS_MODE_CTX_POOL,
  OPENAI_WS_MODE_OFF,
  OPENAI_WS_MODE_PASSTHROUGH,
  OPENAI_WS_MODE_HTTP_BRIDGE,
  isOpenAIWSModeEnabled,
  resolveOpenAIWSModeConcurrencyHintKey
} from '@/utils/openaiWsMode'
import type { OpenAIWSMode } from '@/utils/openaiWsMode'
interface Props {
  show: boolean
  accountIds: string[]
  upstreamAccountId?: string
  upstreamAccountType?: AccountType
  upstreamAccountPlatform?: AccountPlatform
  selectedPlatforms: AccountPlatform[]
  selectedTypes: AccountType[]
  selectedTiers: string[]
  target?: {
    mode: 'selected' | 'filtered'
    filters?: Record<string, unknown>
    previewCount?: number
    selectedPlatforms?: AccountPlatform[]
    selectedTypes?: AccountType[]
    selectedTiers?: string[]
  }
  proxies: ProxyConfig[]
  groups: AdminGroup[]
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  updated: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

// Platform awareness
const targetMode = computed(() => props.target?.mode ?? 'selected')
const targetPreviewCount = computed(() => props.target?.previewCount ?? props.accountIds.length)
const targetSelectedPlatforms = computed(() => props.target?.selectedPlatforms ?? props.selectedPlatforms)
const targetSelectedTypes = computed(() => props.target?.selectedTypes ?? props.selectedTypes)
const modelRestrictionPlatform = computed<AccountPlatform | null>(() =>
  targetSelectedPlatforms.value.length === 1 ? targetSelectedPlatforms.value[0] : null
)
// Grok 快捷端点仅在所选账号全部为 grok 平台时展示（其他平台不显示）
const allTargetsGrok = computed(
  () =>
    targetSelectedPlatforms.value.length > 0 &&
    targetSelectedPlatforms.value.every((p) => p === 'grok')
)
const isMixedPlatform = computed(() => targetSelectedPlatforms.value.length > 1)

const allOpenAIPassthroughCapable = computed(() => {
  return (
    targetSelectedPlatforms.value.length === 1 &&
    targetSelectedPlatforms.value[0] === 'openai' &&
    targetSelectedTypes.value.length > 0 &&
    targetSelectedTypes.value.every(t => t === 'oauth' || t === 'setup-token' || t === 'apikey')
  )
})

const allOpenAIOAuth = computed(() => {
  return (
    targetSelectedPlatforms.value.length === 1 &&
    targetSelectedPlatforms.value[0] === 'openai' &&
    targetSelectedTypes.value.length > 0 &&
    targetSelectedTypes.value.every(t => t === 'oauth' || t === 'setup-token')
  )
})

// 严格 OAuth（不含 setup-token）：namespace 摊平兼容开关只对 OAuth 账号生效
const allOpenAIOAuthOnly = computed(() => {
  return (
    targetSelectedPlatforms.value.length === 1 &&
    targetSelectedPlatforms.value[0] === 'openai' &&
    targetSelectedTypes.value.length > 0 &&
    targetSelectedTypes.value.every(t => t === 'oauth')
  )
})

const allOpenAIAPIKey = computed(() => {
  return (
    targetSelectedPlatforms.value.length === 1 &&
    targetSelectedPlatforms.value[0] === 'openai' &&
    targetSelectedTypes.value.length > 0 &&
    targetSelectedTypes.value.every(t => t === 'apikey')
  )
})

// 上游倍率自动探测已放宽到全部 API-key 平台：只要求所选类型全为 apikey，
// 平台不限（EasySub2api 上游可应答 /v1/easysub2api/billing）。
const allBillingProbeCapable = computed(() => {
  return (
    targetSelectedTypes.value.length > 0 &&
    targetSelectedTypes.value.every(t => t === 'apikey')
  )
})

// 是否全部为 anthropic/openai 平台的 apikey 账号（请求头覆写仅在此条件下显示）
// 所选平台 × 所选类型的全组合均需具备覆写资格（实际选中账号是该组合的子集，
// 按交叉积判定偏保守但绝不放行不合资格的账号）
const allHeaderOverrideCapable = computed(() => {
  return (
    targetSelectedPlatforms.value.length > 0 &&
    targetSelectedTypes.value.length > 0 &&
    targetSelectedPlatforms.value.every(p =>
      targetSelectedTypes.value.every(ty => isHeaderOverrideCapable(p, ty))
    )
  )
})

// 是否全部为 Anthropic OAuth/SetupToken（RPM 配置仅在此条件下显示）
const allAnthropicOAuthOrSetupToken = computed(() => {
  return (
    targetSelectedPlatforms.value.length === 1 &&
    targetSelectedPlatforms.value[0] === 'anthropic' &&
    targetSelectedTypes.value.every(t => t === 'oauth' || t === 'setup-token')
  )
})

const filteredPresets = computed(() => {
  if (targetSelectedPlatforms.value.length === 0) return []

  const dedupedPresets = new Map<string, ReturnType<typeof getPresetMappingsByPlatform>[number]>()
  for (const platform of targetSelectedPlatforms.value) {
    for (const preset of getPresetMappingsByPlatform(platform)) {
      const key = `${preset.from}=>${preset.to}`
      if (!dedupedPresets.has(key)) {
        dedupedPresets.set(key, preset)
      }
    }
  }

  return Array.from(dedupedPresets.values())
})

// Model mapping type
interface ModelMapping {
  from: string
  to: string
  reasoning_effort?: string
}

// State - field enable flags
const enableBaseUrl = ref(false)
const enableModelRestriction = ref(false)
const enableCustomErrorCodes = ref(false)
const enableInterceptWarmup = ref(false)
const enableHeaderOverride = ref(false)
const enableProxy = ref(false)
const enableConcurrency = ref(false)
const enableLoadFactor = ref(false)
const enablePriority = ref(false)
const enableRateMultiplier = ref(false)
const enableStatus = ref(false)
const enableGroups = ref(false)
const enableOpenAIPassthrough = ref(false)
const enableOpenAIFlattenNamespaces = ref(false)
const enableOpenAILongContextBilling = ref(false)
const enableOpenAIImageSizeTiers = ref(false)
const enableOpenAIEndpointCapabilities = ref(false)
const enableOpenAIResponsesMode = ref(false)
const enableOpenAIWSMode = ref(false)
const enableOpenAIAPIKeyWSMode = ref(false)
const enableUpstreamBillingAutoProbe = ref(false)
const enableCodexCLIOnly = ref(false)
const enableCodexCLIOnlyAppServer = ref(false)
const enableOpenAICompactMode = ref(false)
const enableOpenAICompactModelMapping = ref(false)
const enableRpmLimit = ref(false)

// State - field values
const submitting = ref(false)
const baseUrl = ref('')
const modelRestrictionMode = ref<'whitelist' | 'mapping'>('whitelist')
const allowedModels = ref<string[]>([])
const modelMappings = ref<ModelMapping[]>([])
const reasoningEffortOptions = computed(() =>
  ['minimal', 'low', 'medium', 'high', 'xhigh', 'max', 'ultra'].map(value => ({ value, label: value }))
)
const selectedErrorCodes = ref<number[]>([])
const customErrorCodeInput = ref<number | null>(null)
const interceptWarmupRequests = ref(false)
const headerOverrideEnabled = ref(false)
const headerOverrideRows = ref<HeaderOverrideRow[]>([])
const proxyId = ref<string | null>(null)
const concurrency = ref(1)
const loadFactor = ref<number | null>(null)
const priority = ref(1)
const rateMultiplier = ref(1)
const status = ref<'active' | 'inactive'>('active')
const groupIds = ref<string[]>([])
const openaiPassthroughEnabled = ref(false)
// Codex namespace 工具摊平兼容开关（仅 OAuth），缺省关闭即原样保留
const openaiFlattenNamespacesEnabled = ref(false)
const openAILongContextBillingEnabled = ref(false)
const applyResetOptions = ref(false)
const resetOptions = ref(resetCreditOptions())
const applyTier = ref(false)
const ignoreDefaultTier = ref(false)
const canEditTier = computed(() => allOpenAIAPIKey.value && (!enableBaseUrl.value || isCustomOpenAIBaseUrl(baseUrl.value)))
const openAIImageSizeTiers = ref<OpenAIImageSizeTier[]>([...OPENAI_IMAGE_SIZE_TIERS])
const openAIEndpointCapabilities = ref<OpenAIEndpointCapability[]>([
  'chat_completions',
  'embeddings'
])
const openAIResponsesMode = ref<OpenAIResponsesMode>('auto')
const openaiOAuthResponsesWebSocketV2Mode = ref<OpenAIWSMode>(OPENAI_WS_MODE_OFF)
const openaiAPIKeyResponsesWebSocketV2Mode = ref<OpenAIWSMode>(OPENAI_WS_MODE_OFF)
const upstreamBillingAutoProbeMode = ref<'enabled' | 'disabled'>('enabled')
const codexCLIOnlyEnabled = ref(false)
const codexCLIOnlyAppServerEnabled = ref(false)
const strictMode = ref(false)
type CodexFingerprintMode = 'off' | 'device' | 'session' | 'full'
const applyStrictMode = ref(false)
const enableCodexFingerprintMode = ref(false)
const codexFingerprintMode = ref<CodexFingerprintMode>('off')
const codexFingerprintModeOptions = computed(() => [
  { value: 'off' as CodexFingerprintMode, label: t('admin.accounts.openai.codexFingerprintOff') },
  { value: 'device' as CodexFingerprintMode, label: t('admin.accounts.openai.codexFingerprintDevice') },
  { value: 'session' as CodexFingerprintMode, label: t('admin.accounts.openai.codexFingerprintSession') },
  { value: 'full' as CodexFingerprintMode, label: t('admin.accounts.openai.codexFingerprintFull') },
])
const openAICompactMode = ref<OpenAICompactMode>('auto')
const openAICompactModelMappings = ref<ModelMapping[]>([])
const rpmLimitEnabled = ref(false)
const bulkBaseRpm = ref<number | null>(null)
const bulkRpmStrategy = ref<'tiered' | 'sticky_exempt'>('tiered')
const bulkRpmStickyBuffer = ref<number | null>(null)
const userMsgQueueMode = ref<string | null>(null)
const umqModeOptions = computed(() => [
  { value: '', label: t('admin.accounts.quotaControl.rpmLimit.umqModeOff') },
  { value: 'throttle', label: t('admin.accounts.quotaControl.rpmLimit.umqModeThrottle') },
  { value: 'serialize', label: t('admin.accounts.quotaControl.rpmLimit.umqModeSerialize') },
])

// Common HTTP error codes
const commonErrorCodes = [
  { value: 401, label: 'Unauthorized' },
  { value: 403, label: 'Forbidden' },
  { value: 429, label: 'Rate Limit' },
  { value: 500, label: 'Server Error' },
  { value: 502, label: 'Bad Gateway' },
  { value: 503, label: 'Unavailable' },
  { value: 529, label: 'Overloaded' }
]

const statusOptions = computed(() => [
  { value: 'active', label: t('common.active') },
  { value: 'inactive', label: t('common.inactive') }
])
const upstreamBillingAutoProbeOptions = computed(() => [
  { value: 'enabled', label: t('common.enabled') },
  { value: 'disabled', label: t('common.disabled') }
])
const isOpenAIModelRestrictionDisabled = computed(
  () =>
    allOpenAIPassthroughCapable.value &&
    enableOpenAIPassthrough.value &&
    openaiPassthroughEnabled.value
)

const openAIWSModeOptions = computed(() => [
  { value: OPENAI_WS_MODE_OFF, label: t('admin.accounts.openai.wsModeOff') },
  { value: OPENAI_WS_MODE_CTX_POOL, label: t('admin.accounts.openai.wsModeCtxPool') },
  { value: OPENAI_WS_MODE_PASSTHROUGH, label: t('admin.accounts.openai.wsModePassthrough') },
  { value: OPENAI_WS_MODE_HTTP_BRIDGE, label: t('admin.accounts.openai.wsModeHttpBridge') }
])
const openAICompactModeOptions = computed(() => [
  { value: 'auto', label: t('admin.accounts.openai.compactModeAuto') },
  { value: 'force_on', label: t('admin.accounts.openai.compactModeForceOn') },
  { value: 'force_off', label: t('admin.accounts.openai.compactModeForceOff') }
])
const openAIResponsesModeOptions = computed(() => [
  { value: 'auto', label: t('admin.accounts.openai.responsesModeAuto') },
  { value: 'force_responses', label: t('admin.accounts.openai.responsesModeForceResponses') },
  {
    value: 'force_chat_completions',
    label: t('admin.accounts.openai.responsesModeForceChatCompletions')
  }
])
const openAITextEndpointCapabilityLabel = computed(() => {
  if (openAIResponsesMode.value === 'force_responses') {
    return t('admin.accounts.openai.capabilityResponses')
  }
  if (openAIResponsesMode.value === 'force_chat_completions') {
    return t('admin.accounts.openai.capabilityChatCompletions')
  }
  return t('admin.accounts.openai.capabilityTextAuto')
})
const openAIEndpointCapabilityOptions = computed<
  Array<{ value: OpenAIEndpointCapability; label: string }>
>(() => [
  { value: 'chat_completions', label: openAITextEndpointCapabilityLabel.value },
  { value: 'embeddings', label: t('admin.accounts.openai.capabilityEmbeddings') }
])
const openAITextGenerationCapabilityEnabled = computed(() =>
  openAIEndpointCapabilities.value.includes('chat_completions')
)
const openAIResponsesModeApplicable = computed(
  () => !enableOpenAIEndpointCapabilities.value || openAITextGenerationCapabilityEnabled.value
)

const normalizeOpenAIEndpointCapabilities = (values: OpenAIEndpointCapability[]) => {
  const allowed: OpenAIEndpointCapability[] = ['chat_completions', 'embeddings']
  const selected = allowed.filter((value) => values.includes(value))
  return selected.length > 0 ? selected : allowed
}

const toggleOpenAIEndpointCapability = (
  capability: OpenAIEndpointCapability,
  event?: Event
) => {
  if (openAIEndpointCapabilities.value.includes(capability)) {
    if (openAIEndpointCapabilities.value.length <= 1) {
      const input = event?.target as HTMLInputElement | null
      if (input) input.checked = true
      return
    }
    openAIEndpointCapabilities.value = openAIEndpointCapabilities.value.filter(
      (value) => value !== capability
    )
    if (!openAITextGenerationCapabilityEnabled.value) {
      openAIResponsesMode.value = 'auto'
    }
    return
  }
  openAIEndpointCapabilities.value = normalizeOpenAIEndpointCapabilities([
    ...openAIEndpointCapabilities.value,
    capability
  ])
}
const openAIWSModeConcurrencyHintKey = computed(() =>
  resolveOpenAIWSModeConcurrencyHintKey(openaiOAuthResponsesWebSocketV2Mode.value)
)
const openAIAPIKeyWSModeConcurrencyHintKey = computed(() =>
  resolveOpenAIWSModeConcurrencyHintKey(openaiAPIKeyResponsesWebSocketV2Mode.value)
)

// Model mapping helpers
const addModelMapping = () => {
  modelMappings.value.push({ from: '', to: '', reasoning_effort: '' })
}

const removeModelMapping = (index: number) => {
  modelMappings.value.splice(index, 1)
}

const addOpenAICompactModelMapping = () => {
  openAICompactModelMappings.value.push({ from: '', to: '' })
}

const removeOpenAICompactModelMapping = (index: number) => {
  openAICompactModelMappings.value.splice(index, 1)
}

const addPresetMapping = (from: string, to: string) => {
  const exists = modelMappings.value.some((m) => m.from === from)
  if (exists) {
    appStore.showInfo(t('admin.accounts.mappingExists', { model: from }))
    return
  }
  modelMappings.value.push({ from, to, reasoning_effort: '' })
}

// Error code helpers
const toggleErrorCode = (code: number) => {
  const index = selectedErrorCodes.value.indexOf(code)
  if (index === -1) {
    // Adding code - check for 429/529 warning
    if (code === 429) {
      if (!confirm(t('admin.accounts.customErrorCodes429Warning'))) {
        return
      }
    } else if (code === 529) {
      if (!confirm(t('admin.accounts.customErrorCodes529Warning'))) {
        return
      }
    }
    selectedErrorCodes.value.push(code)
  } else {
    selectedErrorCodes.value.splice(index, 1)
  }
}

const addCustomErrorCode = () => {
  const code = customErrorCodeInput.value
  if (code === null || code < 100 || code > 599) {
    appStore.showError(t('admin.accounts.invalidErrorCode'))
    return
  }
  if (selectedErrorCodes.value.includes(code)) {
    appStore.showInfo(t('admin.accounts.errorCodeExists'))
    return
  }
  // Check for 429/529 warning
  if (code === 429) {
    if (!confirm(t('admin.accounts.customErrorCodes429Warning'))) {
      return
    }
  } else if (code === 529) {
    if (!confirm(t('admin.accounts.customErrorCodes529Warning'))) {
      return
    }
  }
  selectedErrorCodes.value.push(code)
  customErrorCodeInput.value = null
}

const removeErrorCode = (code: number) => {
  const index = selectedErrorCodes.value.indexOf(code)
  if (index !== -1) {
    selectedErrorCodes.value.splice(index, 1)
  }
}

const buildModelMappingObject = (): Record<string, string> | null => {
  const mode = allowedModels.value.length > 0 && modelMappings.value.length > 0
    ? 'combined'
    : modelRestrictionMode.value
  return buildModelMappingPayload(
    mode,
    allowedModels.value,
    modelMappings.value
  )
}

const handleAllowedModelsUpdate = (models: string[]) => {
  allowedModels.value = models
  enableModelRestriction.value = true
}

const handleUpstreamModelsSynced = () => {
  enableModelRestriction.value = true
}

const applyModelReasoningEfforts = (
  credentials: Record<string, unknown>,
  modelMapping: Record<string, string>
) => {
  if (modelRestrictionPlatform.value !== 'openai') return

  const configuredEfforts = buildModelReasoningEffortsObject(modelMappings.value)
  const reasoningEfforts = Object.fromEntries(
    Object.entries(configuredEfforts || {}).filter(([model]) => model in modelMapping)
  )
  credentials.model_reasoning_efforts = reasoningEfforts
}

const buildOpenAICompactModelMapping = (): Record<string, string> | null => {
  return buildModelMappingPayload('mapping', [], openAICompactModelMappings.value)
}

const buildUpdatePayload = (): Record<string, unknown> | null => {
  const updates: Record<string, unknown> = {}
  const credentials: Record<string, unknown> = {}
  let credentialsChanged = false
  const applyOpenAILongContextBilling =
    enableOpenAILongContextBilling.value && allOpenAIPassthroughCapable.value
  const applyOpenAIEndpointCapabilities =
    enableOpenAIEndpointCapabilities.value && allOpenAIAPIKey.value
  const applyOpenAIResponsesMode = enableOpenAIResponsesMode.value && allOpenAIAPIKey.value
  const ensureExtra = (): Record<string, unknown> => {
    if (!updates.extra) {
      updates.extra = {}
    }
    return updates.extra as Record<string, unknown>
  }

  if (enableProxy.value) {
    updates.proxy_id = proxyId.value ?? null
  }

  if (enableConcurrency.value) {
    updates.concurrency = concurrency.value
  }

  if (enableLoadFactor.value) {
    // 空值/NaN/0 时发送 0（后端约定 <= 0 表示清除）
    const lf = loadFactor.value
    updates.load_factor = (lf != null && !Number.isNaN(lf) && lf > 0) ? lf : 0
  }

  if (enablePriority.value) {
    updates.priority = priority.value
  }

  if (enableRateMultiplier.value) {
    updates.rate_multiplier = rateMultiplier.value
  }

  if (enableStatus.value) {
    updates.status = status.value
  }

  if (enableGroups.value) {
    updates.group_ids = groupIds.value
  }

  if (enableBaseUrl.value) {
    const baseUrlValue = baseUrl.value.trim()
    if (baseUrlValue) {
      credentials.base_url = baseUrlValue
      credentialsChanged = true
    }
  }

  if (enableOpenAIPassthrough.value) {
    const extra = ensureExtra()
    extra.openai_passthrough = openaiPassthroughEnabled.value
    if (!openaiPassthroughEnabled.value) {
      extra.openai_oauth_passthrough = false
    }
  }

  // 同时校验可见性：勾选后又改了目标筛选条件时，不应把该键写到非 OAuth 账号上
  if (enableOpenAIFlattenNamespaces.value && allOpenAIOAuthOnly.value) {
    const extra = ensureExtra()
    extra.openai_responses_flatten_namespaces = openaiFlattenNamespacesEnabled.value
  }

  if (applyOpenAILongContextBilling) {
    const extra = ensureExtra()
    extra.openai_long_context_billing_enabled = openAILongContextBillingEnabled.value
  }
  if (applyResetOptions.value && allOpenAIOAuthOnly.value) Object.assign(ensureExtra(), resetCreditExtra(resetOptions.value))
  if (applyTier.value && canEditTier.value) ensureExtra()[tierKey] = ignoreDefaultTier.value

  if (enableOpenAIImageSizeTiers.value && allOpenAIPassthroughCapable.value) {
    // extra 按 JSONB 合并写入，不限档位用空列表覆盖旧值。
    ensureExtra()[OPENAI_IMAGE_SIZE_TIERS_EXTRA_KEY] = openAIImageSizeTiersPayload(openAIImageSizeTiers.value) ?? []
  }

  if (applyOpenAIEndpointCapabilities) {
    credentials.openai_capabilities =
      openAIEndpointCapabilities.value.length === 2
        ? null
        : [...openAIEndpointCapabilities.value]
    credentialsChanged = true
  }

  if (
    applyOpenAIResponsesMode ||
    (applyOpenAIEndpointCapabilities && !openAITextGenerationCapabilityEnabled.value)
  ) {
    const extra = ensureExtra()
    extra.openai_responses_mode =
      !openAIResponsesModeApplicable.value || openAIResponsesMode.value === 'auto'
        ? null
        : openAIResponsesMode.value
  }

  if (enableModelRestriction.value && !isOpenAIModelRestrictionDisabled.value) {
    if (isMixedPlatform.value) {
      appStore.showError(t('admin.accounts.bulkEdit.modelRestrictionSinglePlatform'))
      return null
    }
    // 空配置表示“支持所有模型”，需显式发送空对象以覆盖已有限制。
    const modelMapping = buildModelMappingObject() ?? {}
    credentials.model_mapping = modelMapping
    applyModelReasoningEfforts(credentials, modelMapping)
    credentialsChanged = true
  }


  if (enableCustomErrorCodes.value) {
    credentials.custom_error_codes_enabled = true
    credentials.custom_error_codes = [...selectedErrorCodes.value]
    credentialsChanged = true
  }

  if (enableInterceptWarmup.value) {
    credentials.intercept_warmup_requests = interceptWarmupRequests.value
    credentialsChanged = true
  }

  if (enableHeaderOverride.value) {
    // 后端使用 JSONB || merge 语义：关闭时显式写入 false + 空对象以清除旧配置
    credentials[HEADER_OVERRIDE_ENABLED_CREDENTIAL_KEY] = headerOverrideEnabled.value
    credentials[HEADER_OVERRIDES_CREDENTIAL_KEY] = headerOverrideEnabled.value
      ? buildHeaderOverridesObject(headerOverrideRows.value)
      : {}
    credentialsChanged = true
  }

  if (enableOpenAIWSMode.value) {
    const extra = ensureExtra()
    extra.openai_oauth_responses_websockets_v2_mode = openaiOAuthResponsesWebSocketV2Mode.value
    extra.openai_oauth_responses_websockets_v2_enabled = isOpenAIWSModeEnabled(
      openaiOAuthResponsesWebSocketV2Mode.value
    )
  }

  if (enableOpenAIAPIKeyWSMode.value) {
    const extra = ensureExtra()
    extra.openai_apikey_responses_websockets_v2_mode = openaiAPIKeyResponsesWebSocketV2Mode.value
    extra.openai_apikey_responses_websockets_v2_enabled = isOpenAIWSModeEnabled(
      openaiAPIKeyResponsesWebSocketV2Mode.value
    )
  }

  if (enableUpstreamBillingAutoProbe.value) {
    updates.upstream_billing_probe_enabled = upstreamBillingAutoProbeMode.value === 'enabled'
  }

  if (enableCodexCLIOnly.value) {
    const extra = ensureExtra()
    extra.codex_cli_only = codexCLIOnlyEnabled.value
  }

  // 子开关从属于 codex_cli_only：仅当同一次批量编辑也把父开关设为开启时才写入，
  // 与 Create/Edit 语义对齐，避免在父开关关闭的账号上写入无意义的孤立字段。
  if (
    enableCodexCLIOnlyAppServer.value &&
    enableCodexCLIOnly.value &&
    codexCLIOnlyEnabled.value
  ) {
    const extra = ensureExtra()
    extra.codex_cli_only_allow_app_server = codexCLIOnlyAppServerEnabled.value
  }

  if (applyStrictMode.value && allOpenAIPassthroughCapable.value) {
    ensureExtra().request_integrity_mode = strictMode.value ? 'enforce' : 'off'
  }

  if (enableCodexFingerprintMode.value) {
    const extra = ensureExtra()
    // off = 默认值，清键即可；device/session/full 是显式 opt-in，必须落键（#5610）。
    if (codexFingerprintMode.value !== 'off') {
      extra.codex_fingerprint_mode = codexFingerprintMode.value
    } else {
      delete extra.codex_fingerprint_mode
    }
  }

  if (enableOpenAICompactMode.value) {
    const extra = ensureExtra()
    extra.openai_compact_mode = openAICompactMode.value
  }

  if (enableOpenAICompactModelMapping.value) {
    credentials.compact_model_mapping = buildOpenAICompactModelMapping() ?? {}
    credentialsChanged = true
  }

  // RPM limit settings (写入 extra 字段)
  if (enableRpmLimit.value) {
    const extra = ensureExtra()
    if (rpmLimitEnabled.value && bulkBaseRpm.value != null && bulkBaseRpm.value > 0) {
      extra.base_rpm = bulkBaseRpm.value
      extra.rpm_strategy = bulkRpmStrategy.value
      if (bulkRpmStickyBuffer.value != null && bulkRpmStickyBuffer.value > 0) {
        extra.rpm_sticky_buffer = bulkRpmStickyBuffer.value
      }
    } else {
      // 关闭 RPM 限制 - 设置 base_rpm 为 0，并用空值覆盖关联字段
      // 后端使用 JSONB || merge 语义，不会删除已有 key，
      // 所以必须显式发送空值来重置（后端读取时会 fallback 到默认值）
      extra.base_rpm = 0
      extra.rpm_strategy = ''
      extra.rpm_sticky_buffer = 0
    }
    updates.extra = extra
  }

  // UMQ mode（独立于 RPM 保存）
  if (userMsgQueueMode.value !== null) {
    const umqExtra = ensureExtra()
    umqExtra.user_msg_queue_mode = userMsgQueueMode.value  // '' = 清除账号级覆盖
    umqExtra.user_msg_queue_enabled = false  // 清理旧字段（JSONB merge）
  }

  if (credentialsChanged) {
    updates.credentials = credentials
  }

  return Object.keys(updates).length > 0 ? updates : null
}

const handleClose = () => {
  emit('close')
}

const handleSubmit = async () => {
  if (targetMode.value === 'selected' && props.accountIds.length === 0) {
    appStore.showError(t('admin.accounts.bulkEdit.noSelection'))
    return
  }

  const hasAnyFieldEnabled =
    enableBaseUrl.value ||
    enableOpenAIPassthrough.value ||
    enableOpenAIFlattenNamespaces.value ||
    (enableOpenAILongContextBilling.value && allOpenAIPassthroughCapable.value) ||
    (applyResetOptions.value && allOpenAIOAuthOnly.value) ||
    (applyTier.value && canEditTier.value) ||
    (enableOpenAIImageSizeTiers.value && allOpenAIPassthroughCapable.value) ||
    (enableOpenAIEndpointCapabilities.value && allOpenAIAPIKey.value) ||
    (enableOpenAIResponsesMode.value && allOpenAIAPIKey.value) ||
    enableModelRestriction.value ||
    enableCustomErrorCodes.value ||
    enableInterceptWarmup.value ||
    enableHeaderOverride.value ||
    enableProxy.value ||
    enableConcurrency.value ||
    enableLoadFactor.value ||
    enablePriority.value ||
    enableRateMultiplier.value ||
    enableStatus.value ||
    enableGroups.value ||
    enableOpenAIWSMode.value ||
    enableOpenAIAPIKeyWSMode.value ||
    enableUpstreamBillingAutoProbe.value ||
    enableCodexCLIOnly.value ||
    enableCodexCLIOnlyAppServer.value ||
    (applyStrictMode.value && allOpenAIPassthroughCapable.value) ||
    enableCodexFingerprintMode.value ||
    enableOpenAICompactMode.value ||
    enableOpenAICompactModelMapping.value ||
    enableRpmLimit.value ||
    userMsgQueueMode.value !== null

  if (!hasAnyFieldEnabled) {
    appStore.showError(t('admin.accounts.bulkEdit.noFieldsSelected'))
    return
  }

  // base_url 现在也会作用于 Grok OAuth 订阅账号的转发端点；坏值会让请求期
  // 校验失败、账号请求全挂，因此保存前强制格式校验（与单账号编辑一致）。
  if (enableBaseUrl.value) {
    const trimmedBaseUrl = baseUrl.value.trim()
    if (trimmedBaseUrl && !/^https?:\/\//i.test(trimmedBaseUrl)) {
      appStore.showError(t('admin.accounts.grokCustomBaseUrl.invalid'))
      return
    }
  }

  if (enableHeaderOverride.value && headerOverrideEnabled.value) {
    // 批量保存对 header_overrides 是整键替换：开启但没有任何有效行会把所选账号的
    // 既有覆写配置静默清空，必须显式拦截（清空请走关闭开关的路径，有专门提示）
    if (!headerOverrideRows.value.some((row) => row.name.trim())) {
      appStore.showError(t('admin.accounts.headerOverride.bulkEmptyRows'))
      return
    }
    const headerError = validateHeaderOverrideRows(headerOverrideRows.value)
    if (headerError) {
      appStore.showError(t(`admin.accounts.headerOverride.${headerError}`))
      return
    }
  }


  const built = buildUpdatePayload()
  if (!built) {
    appStore.showError(t('admin.accounts.bulkEdit.noFieldsSelected'))
    return
  }

  await submitBulkUpdate(built)
}

const submitBulkUpdate = async (updates: Record<string, unknown>) => {
  submitting.value = true

  try {
    const res = targetMode.value === 'filtered' && props.target?.filters
      ? await adminAPI.accounts.bulkUpdate({
        filters: props.target.filters,
        ...updates
      })
      : await adminAPI.accounts.bulkUpdate(props.accountIds, updates)
    const success = res.success || 0
    const failed = res.failed || 0
    const inherited = res.long_context_inherited_count || 0

    if (success > 0 && failed === 0) {
      if (inherited > 0) {
        appStore.showSuccess(t('admin.accounts.bulkEdit.successWithInherited', {
          count: success,
          inherited
        }))
      } else {
        appStore.showSuccess(t('admin.accounts.bulkEdit.success', { count: success }))
      }
    } else if (success > 0) {
      const key = inherited > 0
        ? 'admin.accounts.bulkEdit.partialSuccessWithInherited'
        : 'admin.accounts.bulkEdit.partialSuccess'
      appStore.showError(t(key, { success, failed, inherited }))
    } else {
      appStore.showError(t('admin.accounts.bulkEdit.failed'))
    }

    if (success > 0) {
      emit('updated')
      handleClose()
    }
  } catch (error: any) {
    if (error.reason === 'UPSTREAM_BILLING_RATE_SYNC_BULK_CONFLICT') {
      appStore.showError(t('admin.accounts.bulkEdit.rateSyncConflict', {
        count: error.metadata?.count ?? 1
      }))
    } else if (error.reason === 'OPENAI_LONG_CONTEXT_PARENT_REQUIRED') {
      appStore.showError(t('admin.accounts.bulkEdit.longContextParentRequired'))
    } else {
      appStore.showError(error.message || t('admin.accounts.bulkEdit.failed'))
      console.error('Error bulk updating accounts:', error)
    }
  } finally {
    submitting.value = false
  }
}

// Reset form when modal closes
watch(
  () => props.show,
  (newShow) => {
    if (!newShow) {
      // Reset all enable flags
      enableBaseUrl.value = false
      enableModelRestriction.value = false
      enableCustomErrorCodes.value = false
      enableInterceptWarmup.value = false
      enableHeaderOverride.value = false
      enableProxy.value = false
      enableConcurrency.value = false
      enableLoadFactor.value = false
      enablePriority.value = false
      enableRateMultiplier.value = false
      enableStatus.value = false
      enableGroups.value = false
      enableOpenAIPassthrough.value = false
      enableOpenAIFlattenNamespaces.value = false
      enableOpenAILongContextBilling.value = false
      applyResetOptions.value = false
      resetOptions.value = resetCreditOptions()
      applyTier.value = false
      ignoreDefaultTier.value = false
      enableOpenAIImageSizeTiers.value = false
      enableOpenAIEndpointCapabilities.value = false
      enableOpenAIResponsesMode.value = false
      enableOpenAIWSMode.value = false
      enableOpenAIAPIKeyWSMode.value = false
      enableUpstreamBillingAutoProbe.value = false
      enableCodexCLIOnly.value = false
      enableCodexCLIOnlyAppServer.value = false
      applyStrictMode.value = false
      strictMode.value = false
      enableCodexFingerprintMode.value = false
      codexFingerprintMode.value = 'off'
      enableOpenAICompactMode.value = false
      enableOpenAICompactModelMapping.value = false
      enableRpmLimit.value = false

      // Reset all values
      baseUrl.value = ''
      openaiPassthroughEnabled.value = false
      openaiFlattenNamespacesEnabled.value = false
      openAILongContextBillingEnabled.value = false
      openAIImageSizeTiers.value = [...OPENAI_IMAGE_SIZE_TIERS]
      openAIEndpointCapabilities.value = ['chat_completions', 'embeddings']
      openAIResponsesMode.value = 'auto'
      modelRestrictionMode.value = 'whitelist'
      allowedModels.value = []
      modelMappings.value = []
      selectedErrorCodes.value = []
      customErrorCodeInput.value = null
      interceptWarmupRequests.value = false
      headerOverrideEnabled.value = false
      headerOverrideRows.value = []
      proxyId.value = null
      concurrency.value = 1
      loadFactor.value = null
      priority.value = 1
      rateMultiplier.value = 1
      status.value = 'active'
      groupIds.value = []
      openaiOAuthResponsesWebSocketV2Mode.value = OPENAI_WS_MODE_OFF
      openaiAPIKeyResponsesWebSocketV2Mode.value = OPENAI_WS_MODE_OFF
      upstreamBillingAutoProbeMode.value = 'enabled'
      codexCLIOnlyEnabled.value = false
      codexCLIOnlyAppServerEnabled.value = false
      openAICompactMode.value = 'auto'
      openAICompactModelMappings.value = []
      rpmLimitEnabled.value = false
      bulkBaseRpm.value = null
      bulkRpmStrategy.value = 'tiered'
      bulkRpmStickyBuffer.value = null
      userMsgQueueMode.value = null

    }
  }
)
</script>

<style scoped lang="scss">
.bulk-img-tiers {
  padding-top: 1rem;
  border-top: 1px solid var(--color-border);
}

.bulk-img-tiers__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.75rem;
}

.bulk-img-tiers__label {
  margin-bottom: 0;
}

.bulk-img-tiers__check {
  width: 1rem;
  height: 1rem;
  accent-color: var(--theme-accent);
}

.bulk-img-tiers__body--off {
  pointer-events: none;
  opacity: 0.5;
}
</style>
