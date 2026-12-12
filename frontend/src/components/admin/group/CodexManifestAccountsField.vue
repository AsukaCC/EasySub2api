<template>
  <div class="codex-manifest">
    <div class="codex-manifest__row codex-manifest__row--lead">
      <div class="codex-manifest__info">
        <label class="codex-manifest__title">
          {{ t("admin.groups.codexModelsManifest.title") }}
        </label>
        <p class="codex-manifest__hint">
          {{ t("admin.groups.codexModelsManifest.hint") }}
        </p>
      </div>
      <button
        type="button"
        data-testid="codex-manifest-toggle"
        class="codex-manifest__switch"
        :class="{ 'codex-manifest__switch--on': config.enabled }"
        :aria-label="t('admin.groups.codexModelsManifest.enable')"
        @click="emitUpdate({ enabled: !config.enabled })"
      >
        <span
          class="codex-manifest__thumb"
          :class="{ 'codex-manifest__thumb--on': config.enabled }"
        />
      </button>
    </div>

    <div v-if="config.enabled">
      <p class="codex-manifest__hint codex-manifest__hint--block">
        {{ t("admin.groups.codexModelsManifest.enabledHint") }}
      </p>

      <label class="input-label">
        {{ t("admin.groups.codexModelsManifest.accounts") }}
      </label>

      <!-- 已选账号标签 -->
      <div
        v-if="config.account_ids.length > 0"
        class="codex-manifest__tags"
        data-testid="codex-manifest-selected-tags"
      >
        <span
          v-for="id in config.account_ids"
          :key="id"
          class="codex-manifest__tag"
        >
          {{ accountLabel(id) }}
          <button
            type="button"
            class="codex-manifest__tag-rm"
            :aria-label="`remove account ${id}`"
            @click="removeAccount(id)"
          >
            <Icon name="x" size="xs" />
          </button>
        </span>
      </div>

      <!-- 搜索输入 + 下拉 -->
      <div class="codex-manifest__search" ref="searchContainerRef">
        <input
          v-model="searchKeyword"
          type="text"
          class="input"
          data-testid="codex-manifest-search"
          :placeholder="t('admin.groups.codexModelsManifest.searchPlaceholder')"
          @input="searchAccounts"
          @focus="onSearchFocus"
        />
        <div
          v-if="showDropdown && (searchResults.length > 0 || searchKeyword.trim() !== '')"
          class="codex-manifest__dropdown"
          data-testid="codex-manifest-dropdown"
        >
          <p
            v-if="searchResults.length === 0"
            class="codex-manifest__empty"
            data-testid="codex-manifest-search-empty"
          >
            {{ t("admin.groups.codexModelsManifest.searchEmpty") }}
          </p>
          <button
            v-for="account in searchResults"
            :key="account.id"
            type="button"
            class="codex-manifest__option"
            :class="{
              'codex-manifest__option--dim': config.account_ids.includes(account.id),
            }"
            :disabled="config.account_ids.includes(account.id)"
            @click="selectAccount(account)"
          >
            <span>{{ account.name }}</span>
            <span class="codex-manifest__option-id">#{{ account.id }}</span>
          </button>
        </div>
      </div>

      <!-- 回退子开关 -->
      <div class="codex-manifest__row codex-manifest__row--sub">
        <div class="codex-manifest__info">
          <label class="codex-manifest__sub-label">
            {{ t("admin.groups.codexModelsManifest.fallback") }}
          </label>
          <p class="codex-manifest__hint">
            {{ t("admin.groups.codexModelsManifest.fallbackHint") }}
          </p>
        </div>
        <button
          type="button"
          data-testid="codex-manifest-fallback-toggle"
          class="codex-manifest__switch"
          :class="{ 'codex-manifest__switch--on': config.fallback_to_scheduler }"
          :aria-label="t('admin.groups.codexModelsManifest.fallback')"
          @click="
            emitUpdate({
              fallback_to_scheduler: !config.fallback_to_scheduler,
            })
          "
        >
          <span
            class="codex-manifest__thumb"
            :class="{ 'codex-manifest__thumb--on': config.fallback_to_scheduler }"
          />
        </button>
      </div>

      <p
        v-if="showValidationError"
        class="codex-manifest__error"
        role="alert"
        data-testid="codex-manifest-validation-error"
      >
        {{ t("admin.groups.codexModelsManifest.selectAtLeastOne") }}
      </p>
    </div>
    <p v-else class="codex-manifest__hint">
      {{ t("admin.groups.codexModelsManifest.disabledHint") }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import Icon from "@/components/icons/Icon.vue";
import { useKeyedDebouncedSearch } from "@/composables/useKeyedDebouncedSearch";
import { adminAPI } from "@/api/admin";
import type { CodexModelsManifestConfig } from "@/types";

interface SimpleAccount {
  id: string;
  name: string;
}

const props = defineProps<{
  groupId: string;
  modelValue: CodexModelsManifestConfig;
  /** 已选账号 ID → 名称映射；无法解析的 ID 以 #<id> 展示 */
  accountNames?: Record<string, string>;
}>();

const emit = defineEmits<{
  (event: "update:modelValue", value: CodexModelsManifestConfig): void;
}>();

const { t } = useI18n();

// 本次会话内新选账号的名称缓存：props.accountNames 只覆盖打开对话框时已存的
// ID，搜索新选的账号名称由组件自己记住，避免标签闪现 #<id>。
const localNames = ref<Record<string, string>>({});

const config = computed(() => props.modelValue);

const emitUpdate = (patch: Partial<CodexModelsManifestConfig>) => {
  emit("update:modelValue", { ...props.modelValue, ...patch });
};

const accountLabel = (id: string) =>
  props.accountNames?.[id] ?? localNames.value[id] ?? `#${id}`;

const searchKeyword = ref("");
const searchResults = ref<SimpleAccount[]>([]);
const showDropdown = ref(false);
const showValidationError = ref(false);
const searchContainerRef = ref<HTMLElement | null>(null);

// 点击下拉容器外部时收起（与 GroupsView 模型路由下拉同一模式）。
const handleDocumentClick = (event: MouseEvent) => {
  const target = event.target as HTMLElement;
  if (searchContainerRef.value && !searchContainerRef.value.contains(target)) {
    showDropdown.value = false;
  }
};
onMounted(() => {
  document.addEventListener("click", handleDocumentClick);
});
onUnmounted(() => {
  document.removeEventListener("click", handleDocumentClick);
});

const searchRunner = useKeyedDebouncedSearch<SimpleAccount[]>({
  delay: 300,
  search: async (keyword, { signal }) => {
    const res = await adminAPI.accounts.list(
      1,
      20,
      {
        search: keyword,
        platform: "openai",
        group: String(props.groupId),
      },
      { signal },
    );
    return res.items.map((account) => ({
      id: account.id,
      name: account.name,
    }));
  },
  onSuccess: (_key, result) => {
    searchResults.value = result;
  },
  onError: () => {
    searchResults.value = [];
  },
});

const searchAccounts = () => {
  searchRunner.trigger("codex-manifest", searchKeyword.value);
};

const onSearchFocus = () => {
  showDropdown.value = true;
  if (searchResults.value.length === 0) {
    searchAccounts();
  }
};

const selectAccount = (account: SimpleAccount) => {
  if (props.modelValue.account_ids.includes(account.id)) return;
  localNames.value[account.id] = account.name;
  emitUpdate({
    account_ids: [...props.modelValue.account_ids, account.id],
  });
  searchKeyword.value = "";
  showDropdown.value = false;
  showValidationError.value = false;
};

const removeAccount = (id: string) => {
  emitUpdate({
    account_ids: props.modelValue.account_ids.filter(
      (accountId) => accountId !== id,
    ),
  });
};

/** 校验：开启后至少一个账号。返回是否通过；不通过时展示错误提示。 */
const validate = (): boolean => {
  if (props.modelValue.enabled && props.modelValue.account_ids.length === 0) {
    showValidationError.value = true;
    return false;
  }
  showValidationError.value = false;
  return true;
};

const resetValidation = () => {
  showValidationError.value = false;
};

defineExpose({ validate, resetValidation });
</script>

<style scoped lang="scss">
.codex-manifest {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid var(--color-border);
}

.codex-manifest__row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.75rem;
}

.codex-manifest__row--lead {
  margin-bottom: 0.75rem;
}

.codex-manifest__row--sub {
  margin-top: 0.75rem;
}

.codex-manifest__info {
  min-width: 0;
  flex: 1;
}

.codex-manifest__title {
  display: block;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
}

.codex-manifest__sub-label {
  display: block;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.codex-manifest__hint {
  margin: 0.25rem 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
}

.codex-manifest__hint--block {
  margin: 0 0 0.5rem;
}

.codex-manifest__switch {
  position: relative;
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  width: 2.75rem;
  height: 1.5rem;
  padding: 0;
  border: 0;
  border-radius: var(--radius-full);
  background: var(--color-border-strong);
  cursor: pointer;
  transition: background-color 180ms ease;
}

.codex-manifest__switch--on {
  background: var(--theme-accent);
}

.codex-manifest__thumb {
  display: inline-block;
  width: 1rem;
  height: 1rem;
  border-radius: var(--radius-full);
  background: #fff;
  box-shadow: var(--shadow-sm);
  transform: translateX(0.25rem);
  transition: transform 180ms ease;
}

.codex-manifest__thumb--on {
  transform: translateX(1.5rem);
}

.codex-manifest__tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
  margin-bottom: 0.5rem;
}

.codex-manifest__tag {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.25rem 0.625rem;
  border-radius: var(--radius-full);
  background: var(--glass-tint-brand);
  border: 1px solid var(--color-primary-border);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-brand);
}

.codex-manifest__tag-rm {
  display: inline-flex;
  align-items: center;
  margin-left: 0.125rem;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  opacity: 0.75;

  &:hover {
    opacity: 1;
  }
}

.codex-manifest__search {
  position: relative;
}

.codex-manifest__dropdown {
  position: absolute;
  z-index: var(--z-dropdown);
  margin-top: 0.25rem;
  max-height: 12rem;
  width: 100%;
  overflow-y: auto;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--color-surface-elevated);
  box-shadow: var(--shadow-lg);
  -webkit-backdrop-filter: blur(var(--glass-layer-floating-blur));
  backdrop-filter: blur(var(--glass-layer-floating-blur));
}

.codex-manifest__empty {
  margin: 0;
  padding: 0.5rem 0.75rem;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.codex-manifest__option {
  display: block;
  width: 100%;
  padding: 0.5rem 0.75rem;
  border: 0;
  background: transparent;
  text-align: left;
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  cursor: pointer;

  &:hover:not(:disabled) {
    background: var(--color-surface-hover);
  }
}

.codex-manifest__option--dim {
  opacity: 0.5;
  cursor: not-allowed;
}

.codex-manifest__option-id {
  margin-left: 0.5rem;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.codex-manifest__error {
  margin: 0.5rem 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-danger);
}
</style>
