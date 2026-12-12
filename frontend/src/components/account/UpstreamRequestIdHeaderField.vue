<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import HelpTooltip from '@/components/common/HelpTooltip.vue'

const props = defineProps<{
  platform?: string
  type?: string
}>()

const model = defineModel<string>({ default: '' })
const { t } = useI18n()

interface HeaderExample {
  label: string
  header: string
  note?: string
}

const OFFICIAL_REQUEST_ID_HEADERS: Record<string, { platform: string; header: string }> = {
  openai: { platform: 'OpenAI', header: 'x-request-id' },
  anthropic: { platform: 'Anthropic', header: 'request-id' },
  gemini: { platform: 'Gemini', header: 'x-goog-request-id' },
  antigravity: { platform: 'Antigravity', header: 'x-goog-request-id' },
  grok: { platform: 'Grok', header: 'xai-request-id' }
}

const examples = computed<HeaderExample[]>(() => {
  const items: HeaderExample[] = []
  if (props.type === 'apikey') {
    items.push({
      label: 'sub2api',
      header: 'X-Client-Request-ID',
      note: t('admin.accounts.upstreamRequestIdHeaderHelp.sub2apiNote')
    })
    items.push({ label: 'new-api / one-api', header: 'X-Oneapi-Request-Id' })
  }
  const official = props.platform ? OFFICIAL_REQUEST_ID_HEADERS[props.platform] : undefined
  if (official) {
    items.push({
      label: t('admin.accounts.upstreamRequestIdHeaderHelp.official', { platform: official.platform }),
      header: official.header
    })
  }
  return items
})
</script>

<template>
  <div class="req-id-hdr">
    <div class="req-id-hdr__label-row">
      <label class="input-label req-id-hdr__label">{{ t('admin.accounts.upstreamRequestIdHeader') }}</label>
      <HelpTooltip width-class="w-80">
        <p class="req-id-hdr__tip-p">{{ t('admin.accounts.upstreamRequestIdHeaderHelp.intro') }}</p>
        <template v-if="examples.length">
          <p class="req-id-hdr__tip-title">{{ t('admin.accounts.upstreamRequestIdHeaderHelp.examplesTitle') }}</p>
          <ul class="req-id-hdr__tip-list">
            <li v-for="item in examples" :key="item.label">
              <div class="req-id-hdr__tip-row">
                <span class="req-id-hdr__tip-label">{{ item.label }}</span>
                <code class="req-id-hdr__tip-code">{{ item.header }}</code>
              </div>
              <p v-if="item.note" class="req-id-hdr__tip-note">{{ item.note }}</p>
            </li>
          </ul>
        </template>
      </HelpTooltip>
    </div>
    <input
      v-model="model"
      data-testid="upstream-request-id-header"
      type="text"
      class="input"
      :placeholder="t('admin.accounts.upstreamRequestIdHeaderPlaceholder')"
    />
  </div>
</template>

<style scoped lang="scss">
.req-id-hdr__label-row {
  display: flex;
  align-items: center;
  margin-bottom: 0.375rem;
}

.req-id-hdr__label {
  margin-bottom: 0;
}

.req-id-hdr__tip-p {
  margin: 0;
}

.req-id-hdr__tip-title {
  margin: 0.5rem 0 0;
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
}

.req-id-hdr__tip-list {
  margin: 0.25rem 0 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
}

.req-id-hdr__tip-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.req-id-hdr__tip-label {
  color: var(--color-text-secondary);
}

.req-id-hdr__tip-code {
  user-select: all;
  padding: 0.125rem 0.375rem;
  border-radius: var(--radius-xs);
  border: 1px solid var(--color-border-subtle);
  background: var(--glass-field-bg);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: var(--font-size-2xs);
  color: var(--color-text-primary);
}

.req-id-hdr__tip-note {
  margin: 0.125rem 0 0;
  color: var(--color-text-tertiary);
}
</style>
