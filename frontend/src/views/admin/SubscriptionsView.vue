<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <!-- Top Toolbar: Left (search + filters) / Right (actions) -->
        <div class="views-admin-subscriptions-view__panel">
          <!-- Left: Fuzzy user search + filters (wrap to multiple lines) -->
          <div class="views-admin-subscriptions-view__panel-2">
            <!-- User Search -->
            <div
              class="views-admin-subscriptions-view__panel-3"
              data-filter-user-search
            >
              <Icon
                name="search"
                size="md"
                class="views-admin-subscriptions-view__icon"
              />
              <input
                v-model="filterUserKeyword"
                type="text"
                :placeholder="t('admin.users.searchUsers')"
                class="views-admin-subscriptions-view__field input"
                @input="debounceSearchFilterUsers"
                @focus="showFilterUserDropdown = true"
              />
              <button
                v-if="selectedFilterUser"
                @click="clearFilterUser"
                type="button"
                class="views-admin-subscriptions-view__action"
                :title="t('common.clear')"
              >
                <Icon name="x" size="sm" :stroke-width="2" />
              </button>

              <!-- User Dropdown -->
              <div
                v-if="showFilterUserDropdown && (filterUserResults.length > 0 || filterUserKeyword)"
                class="views-admin-subscriptions-view__panel-4"
              >
                <div
                  v-if="filterUserLoading"
                  class="views-admin-subscriptions-view__panel-5"
                >
                  {{ t('common.loading') }}
                </div>
                <div
                  v-else-if="filterUserResults.length === 0 && filterUserKeyword"
                  class="views-admin-subscriptions-view__panel-5"
                >
                  {{ t('common.noOptionsFound') }}
                </div>
                <button
                  v-for="user in filterUserResults"
                  :key="user.id"
                  type="button"
                  @click="selectFilterUser(user)"
                  class="views-admin-subscriptions-view__action-2"
                >
                  <span class="views-admin-subscriptions-view__text">{{ user.email }}</span>
                  <span class="views-admin-subscriptions-view__text-2">#{{ user.id }}</span>
                </button>
              </div>
            </div>

            <!-- Filters -->
            <div class="views-admin-subscriptions-view__panel-6">
              <Select
                v-model="filters.status"
                :options="statusOptions"
                :placeholder="t('admin.subscriptions.allStatus')"
                @change="applyFilters"
              />
            </div>
            <div class="views-admin-subscriptions-view__panel-7">
              <Select
                v-model="filters.group_id"
                :options="groupOptions"
                :placeholder="t('admin.subscriptions.allGroups')"
                @change="applyFilters"
              />
            </div>
            <div class="views-admin-subscriptions-view__panel-6">
              <Select
                v-model="filters.platform"
                :options="platformFilterOptions"
                :placeholder="t('admin.subscriptions.allPlatforms')"
                @change="applyFilters"
              />
            </div>
          </div>

          <!-- Right: Actions -->
          <div class="views-admin-subscriptions-view__panel-8">
            <div v-if="selectedCount > 0" class="sub-bulk-actions">
              <span class="sub-bulk-actions__count">{{ t('admin.subscriptions.selectedCount', { count: selectedCount }) }}</span>
              <button
                v-for="action in bulkActions"
                :key="action"
                type="button"
                :class="action === 'revoke' ? 'btn btn-danger btn-sm' : 'btn btn-secondary btn-sm'"
                :disabled="loading || bulkTargets[action].length === 0"
                @click="openBulkAction(action)"
              >
                {{ t('admin.subscriptions.bulk.' + action) }} ({{ bulkTargets[action].length }})
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="showIssueCardsModal = true">
                <Icon name="plus" size="sm" />
                {{ t('admin.subscriptions.issueResetCards') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="openBulkResetWeekly">
                <Icon name="refresh" size="sm" />
                {{ t('admin.subscriptions.resetWeekly') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="clearSelection">
                {{ t('admin.subscriptions.bulk.clearSelection') }}
              </button>
            </div>
            <button
              @click="loadSubscriptions"
              :disabled="loading"
              class="btn btn-secondary"
              :title="t('common.refresh')"
            >
              <Icon name="refresh" size="md" :class="loading ? 'views-admin-subscriptions-view__icon-8' : ''" />
            </button>
            <!-- Column Settings Dropdown -->
            <div class="views-admin-subscriptions-view__panel-9 filter-toolbar" ref="columnDropdownRef">
              <button
                @click="showColumnDropdown = !showColumnDropdown"
                class="views-admin-subscriptions-view__action-3 btn btn-secondary"
                :title="t('admin.users.columnSettings')"
              >
                <svg class="views-admin-subscriptions-view__icon-2" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="1.5">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M9 4.5v15m6-15v15m-10.875 0h15.75c.621 0 1.125-.504 1.125-1.125V5.625c0-.621-.504-1.125-1.125-1.125H4.125C3.504 4.5 3 5.004 3 5.625v12.75c0 .621.504 1.125 1.125 1.125z" />
                </svg>
                <span class="views-admin-subscriptions-view__text-3">{{ t('admin.users.columnSettings') }}</span>
              </button>
              <!-- Dropdown menu -->
              <div
                v-if="showColumnDropdown"
                class="views-admin-subscriptions-view__panel-10 dropdown dropdown--menu"
              >
                <div class="views-admin-subscriptions-view__panel-11">
                  <!-- User column mode selection -->
                  <div class="views-admin-subscriptions-view__panel-12">
                    <div class="views-admin-subscriptions-view__panel-13">
                      {{ t('admin.subscriptions.columns.user') }}
                    </div>
                    <button
                      @click="setUserColumnMode('email')"
                      class="views-admin-subscriptions-view__action-4 dropdown-item"
                    >
                      <span>{{ t('admin.users.columns.email') }}</span>
                      <Icon v-if="userColumnMode === 'email'" name="check" size="sm" class="views-admin-subscriptions-view__icon-3" />
                    </button>
                    <button
                      @click="setUserColumnMode('username')"
                      class="views-admin-subscriptions-view__action-4 dropdown-item"
                    >
                      <span>{{ t('admin.users.columns.username') }}</span>
                      <Icon v-if="userColumnMode === 'username'" name="check" size="sm" class="views-admin-subscriptions-view__icon-3" />
                    </button>
                  </div>
                  <!-- Other columns toggle -->
                  <button
                    v-for="col in toggleableColumns"
                    :key="col.key"
                    @click="toggleColumn(col.key)"
                    class="views-admin-subscriptions-view__action-4 dropdown-item"
                  >
                    <span>{{ col.label }}</span>
                    <Icon v-if="isColumnVisible(col.key)" name="check" size="sm" class="views-admin-subscriptions-view__icon-3" />
                  </button>
                </div>
              </div>
            </div>
            <button
              @click="showGuideModal = true"
              class="btn btn-secondary"
              :title="t('admin.subscriptions.guide.showGuide')"
            >
              <Icon name="questionCircle" size="md" />
            </button>
            <button @click="showAssignModal = true" class="btn btn-primary">
              <Icon name="plus" size="md" class="views-admin-subscriptions-view__icon-4" />
              {{ t('admin.subscriptions.assignSubscription') }}
            </button>
          </div>
        </div>
      </template>

      <!-- Subscriptions Table -->
      <template #table>
        <DataTable
          :columns="columns"
          :data="subscriptions"
          :loading="loading"
          selectable
          row-key="id"
          :selected-keys="selectedIds"
          :selection-label="(row: UserSubscription) => row.user?.email || row.id"
          @update:selected-keys="handleSelectedKeysUpdate"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #cell-user="{ row }">
            <div class="views-admin-subscriptions-view__panel-14">
              <div
                class="views-admin-subscriptions-view__panel-15"
              >
                <span class="views-admin-subscriptions-view__text-4">
                  {{ userColumnMode === 'email'
                    ? (row.user?.email?.charAt(0).toUpperCase() || '?')
                    : (row.user?.username?.charAt(0).toUpperCase() || '?')
                  }}
                </span>
              </div>
              <span class="views-admin-subscriptions-view__text">
                {{ userColumnMode === 'email'
                  ? (row.user?.email || t('admin.redeem.userPrefix', { id: row.user_id }))
                  : (row.user?.username || '-')
                }}
              </span>
            </div>
          </template>

          <template #cell-group="{ row }">
            <GroupBadge
              v-if="row.group"
              :name="row.group.name"
              :platform="row.group.platform"
              :subscription-type="row.group.subscription_type"
              :rate-multiplier="row.group.rate_multiplier"
              :show-rate="false"
            />
            <span v-else class="views-admin-subscriptions-view__text-5">-</span>
          </template>

          <template #cell-usage="{ row }">
              <div class="views-admin-subscriptions-view__panel-16">
              <!-- Daily Usage -->
              <div v-if="subscriptionLimitPoints(row, 'daily')" class="usage-row">
                <div class="views-admin-subscriptions-view__panel-14">
                  <span class="usage-label">{{ t('admin.subscriptions.daily') }}</span>
                  <div class="views-admin-subscriptions-view__panel-17">
                    <div
                      class="views-admin-subscriptions-view__panel-18"
                      :class="getProgressClass(subscriptionUsagePoints(row, 'daily'), subscriptionLimitPoints(row, 'daily'))"
                      :style="{
                        width: getProgressWidth(subscriptionUsagePoints(row, 'daily'), subscriptionLimitPoints(row, 'daily'))
                      }"
                    ></div>
                  </div>
                  <span class="usage-amount">
                    {{ formatPointRange(subscriptionUsagePoints(row, 'daily'), subscriptionLimitPoints(row, 'daily')) }}
                  </span>
                </div>
                <div class="reset-info" v-if="row.daily_window_start">
                  <svg
                    class="views-admin-subscriptions-view__icon-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                  <span>{{ formatDailyUsageWindow(row) }}</span>
                </div>
              </div>
              <div v-if="row.reset_cards" class="reset-card-summary">
                <span>{{ t('admin.subscriptions.resetCardsAvailable', { count: row.reset_cards.available_count }) }}</span>
                <span>{{ t('admin.subscriptions.resetCardsExpired', { count: row.reset_cards.expired_count }) }}</span>
                <span v-if="row.reset_cards.next_expiry_at">{{ t('admin.subscriptions.resetCardsNextExpiry', { time: formatDateTimeToMinute(row.reset_cards.next_expiry_at) }) }}</span>
              </div>

              <!-- Weekly Usage -->
              <div v-if="subscriptionLimitPoints(row, 'weekly')" class="usage-row">
                <div class="views-admin-subscriptions-view__panel-14">
                  <span class="usage-label">{{ t('admin.subscriptions.weekly') }}</span>
                  <div class="views-admin-subscriptions-view__panel-17">
                    <div
                      class="views-admin-subscriptions-view__panel-18"
                      :class="getProgressClass(subscriptionUsagePoints(row, 'weekly'), subscriptionLimitPoints(row, 'weekly'))"
                      :style="{
                        width: getProgressWidth(subscriptionUsagePoints(row, 'weekly'), subscriptionLimitPoints(row, 'weekly'))
                      }"
                    ></div>
                  </div>
                  <span class="usage-amount">
                    {{ formatPointRange(subscriptionUsagePoints(row, 'weekly'), subscriptionLimitPoints(row, 'weekly')) }}
                  </span>
                </div>
                <div class="reset-info" v-if="row.weekly_window_start">
                  <svg
                    class="views-admin-subscriptions-view__icon-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                  <span>{{ formatResetTime(row.weekly_window_start, 'weekly') }}</span>
                </div>
              </div>

              <!-- Monthly Usage -->
              <div v-if="subscriptionLimitPoints(row, 'monthly')" class="usage-row">
                <div class="views-admin-subscriptions-view__panel-14">
                  <span class="usage-label">{{ t('admin.subscriptions.monthly') }}</span>
                  <div class="views-admin-subscriptions-view__panel-17">
                    <div
                      class="views-admin-subscriptions-view__panel-18"
                      :class="getProgressClass(subscriptionUsagePoints(row, 'monthly'), subscriptionLimitPoints(row, 'monthly'))"
                      :style="{
                        width: getProgressWidth(subscriptionUsagePoints(row, 'monthly'), subscriptionLimitPoints(row, 'monthly'))
                      }"
                    ></div>
                  </div>
                  <span class="usage-amount">
                    {{ formatPointRange(subscriptionUsagePoints(row, 'monthly'), subscriptionLimitPoints(row, 'monthly')) }}
                  </span>
                </div>
                <div class="reset-info" v-if="row.monthly_window_start">
                  <svg
                    class="views-admin-subscriptions-view__icon-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                  <span>{{ formatResetTime(row.monthly_window_start, 'monthly') }}</span>
                </div>
              </div>

              <!-- No Limits - Unlimited badge -->
              <div
                v-if="
                  !subscriptionLimitPoints(row, 'daily') &&
                  !subscriptionLimitPoints(row, 'weekly') &&
                  !subscriptionLimitPoints(row, 'monthly')
                "
                class="views-admin-subscriptions-view__panel-19"
              >
                <span class="views-admin-subscriptions-view__text-7">∞</span>
                <span class="views-admin-subscriptions-view__text-8">
                  {{ t('admin.subscriptions.unlimited') }}
                </span>
              </div>
            </div>
          </template>

          <template #cell-expires_at="{ value }">
            <div v-if="value">
              <span
                class="views-admin-subscriptions-view__text-9"
                :class="
                  isExpiringSoon(value)
                    ? 'views-admin-subscriptions-view__text-13'
                    : 'views-admin-subscriptions-view__text-14'
                "
              >
                {{ formatDateTimeToMinute(value) }}
              </span>
              <template
                v-for="remainingExpiry in [formatRemainingExpiry(value)]"
                :key="remainingExpiry ?? 'expired'"
              >
                <div v-if="remainingExpiry" class="views-admin-subscriptions-view__panel-20">
                  {{ remainingExpiry }}
                </div>
              </template>
            </div>
            <span v-else class="views-admin-subscriptions-view__text-10">{{
              t('admin.subscriptions.noExpiration')
            }}</span>
          </template>

          <template #cell-status="{ value }">
            <span
              :class="[
                'badge',
                value === 'active'
                  ? 'badge-success'
                  : value === 'expired'
                    ? 'badge-warning'
                    : 'badge-danger'
              ]"
            >
              {{ t(`admin.subscriptions.status.${value}`) }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div class="views-admin-subscriptions-view__panel-21">
              <button
                v-if="row.status === 'active' || row.status === 'expired'"
                @click="handleExtend(row)"
                class="views-admin-subscriptions-view__action-5"
              >
                <Icon name="calendar" size="sm" />
                <span class="views-admin-subscriptions-view__text-11">{{ t('admin.subscriptions.adjust') }}</span>
              </button>
              <button
                v-if="row.status === 'active'"
                @click="handleResetQuota(row)"
                :disabled="resettingQuota && resettingSubscription?.id === row.id"
                class="views-admin-subscriptions-view__action-6"
              >
                <Icon name="refresh" size="sm" />
                <span class="views-admin-subscriptions-view__text-11">{{ t('admin.subscriptions.resetWeekly') }}</span>
              </button>
              <button
                v-if="row.status === 'active'"
                @click="handleRevoke(row)"
                class="views-admin-subscriptions-view__action-7"
              >
                <Icon name="ban" size="sm" />
                <span class="views-admin-subscriptions-view__text-11">{{ t('admin.subscriptions.revoke') }}</span>
              </button>
              <button
                v-if="row.status === 'revoked'"
                @click="handleRestore(row)"
                class="views-admin-subscriptions-view__action-8"
              >
                <Icon name="refresh" size="sm" />
                <span class="views-admin-subscriptions-view__text-11">{{ t('admin.subscriptions.restore') }}</span>
              </button>
            </div>
          </template>

          <template #empty>
            <EmptyState
              :title="t('admin.subscriptions.noSubscriptionsYet')"
              :description="t('admin.subscriptions.assignFirstSubscription')"
              :action-text="t('admin.subscriptions.assignSubscription')"
              @action="showAssignModal = true"
            />
          </template>
        </DataTable>
      </template>

      <!-- Pagination -->
      <template #pagination>
      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
      </template>
    </TablePageLayout>

    <BulkSubscriptionActionDialog
      v-if="bulkAction !== null"
      :show="true"
      :action="bulkAction"
      :subscriptions="bulkSubscriptions"
      @close="bulkAction = null"
      @completed="handleBulkCompleted"
    />

    <section v-if="pendingSubscriptions.length > 0" class="admin-pending-list card">
      <div class="admin-pending-list__header">
        <div>
          <h2>{{ t('admin.subscriptions.pendingSubscriptions') }}</h2>
          <p>{{ t('admin.subscriptions.pendingSubscriptionsDesc') }}</p>
        </div>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="pendingLoading" @click="loadPendingSubscriptions">
          <Icon name="refresh" size="sm" />
          {{ t('common.refresh') }}
        </button>
      </div>
      <div class="admin-pending-list__items">
        <article v-for="pending in pendingSubscriptions" :key="pending.id" class="admin-pending-item">
          <div>
            <strong>{{ pending.group?.name || `Group #${pending.group_id}` }}</strong>
            <span class="badge badge-warning">{{ pending.platform }}</span>
          </div>
          <dl>
            <div><dt>{{ t('admin.subscriptions.form.user') }}</dt><dd>#{{ pending.user_id }}</dd></div>
            <div><dt>{{ t('admin.subscriptions.pendingSource') }}</dt><dd>{{ pending.source_type }}</dd></div>
            <div><dt>{{ t('admin.subscriptions.expectedActivation') }}</dt><dd>{{ pending.expected_activation_at ? formatDateTimeToMinute(pending.expected_activation_at) : t('common.unknown') }}</dd></div>
          </dl>
        </article>
      </div>
    </section>

    <!-- Assign Subscription Modal -->
    <BaseDialog
      :show="showAssignModal"
      :title="t('admin.subscriptions.assignSubscription')"
      width="normal"
      :show-close-button="!submitting"
      :close-on-escape="!submitting"
      @close="closeAssignModal"
    >
      <form
        id="assign-subscription-form"
        @submit.prevent="handleAssignSubscription"
        class="views-admin-subscriptions-view__form"
      >
        <label class="batch-assign__toggle">
          <input v-model="batchAssignEnabled" type="checkbox" :disabled="submitting" @change="resetAssignUsers" />
          {{ t('admin.subscriptions.batchAssign.enable') }}
        </label>
        <p v-if="batchAssignEnabled" class="input-hint">{{ t('admin.subscriptions.batchAssign.hint') }}</p>
        <div>
          <label class="input-label">{{ t('admin.subscriptions.form.user') }}</label>
          <div class="views-admin-subscriptions-view__panel-9" data-assign-user-search>
            <input
              v-model="userSearchKeyword"
              type="text"
              :disabled="submitting || (batchAssignEnabled && assignUsers.length >= 100)"
              class="views-admin-subscriptions-view__field-2 input"
              :placeholder="t('admin.usage.searchUserPlaceholder')"
              @input="debounceSearchUsers"
              @focus="showUserDropdown = true"
            />
            <button
              v-if="selectedUser"
              @click="clearUserSelection"
              type="button"
              class="views-admin-subscriptions-view__action"
            >
              <Icon name="x" size="sm" :stroke-width="2" />
            </button>
            <!-- User Dropdown -->
            <div
              v-if="showUserDropdown && (userSearchResults.length > 0 || userSearchKeyword)"
              class="views-admin-subscriptions-view__panel-4"
            >
              <div
                v-if="userSearchLoading"
                class="views-admin-subscriptions-view__panel-5"
              >
                {{ t('common.loading') }}
              </div>
              <div
                v-else-if="userSearchResults.length === 0 && userSearchKeyword"
                class="views-admin-subscriptions-view__panel-5"
              >
                {{ t('common.noOptionsFound') }}
              </div>
              <button
                v-for="user in userSearchResults"
                :key="user.id"
                type="button"
                :disabled="submitting || (batchAssignEnabled && assignUsers.some(selected => selected.id === user.id))"
                @click="selectUser(user)"
                class="views-admin-subscriptions-view__action-2 batch-assign__option"
              >
                <span class="views-admin-subscriptions-view__text">{{ user.email }}</span>
                <span class="views-admin-subscriptions-view__text-2">#{{ user.id }}</span>
              </button>
            </div>
          </div>
          <div v-if="batchAssignEnabled && assignUsers.length > 0" class="batch-assign__selected">
            <p class="batch-assign__count">
              {{ t('admin.subscriptions.batchAssign.selected', { count: assignUsers.length }) }}
            </p>
            <ul class="batch-assign__list">
              <li v-for="user in assignUsers" :key="user.id" class="batch-assign__item">
                <span class="batch-assign__user">{{ user.email }} <span class="batch-assign__uid">#{{ user.id }}</span></span>
                <button
                  type="button"
                  class="batch-assign__remove"
                  :disabled="submitting"
                  :aria-label="t('admin.subscriptions.batchAssign.removeUser', { email: user.email })"
                  @click="assignUsers = assignUsers.filter(selected => selected.id !== user.id)"
                >
                  <Icon name="x" size="sm" />
                </button>
              </li>
            </ul>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('admin.subscriptions.form.group') }}</label>
          <Select
            v-model="assignForm.group_id"
            :disabled="submitting"
            :options="subscriptionGroupOptions"
            :placeholder="t('admin.subscriptions.selectGroup')"
          >
            <template #selected="{ option }">
              <GroupBadge
                v-if="option"
                :name="(option as unknown as GroupOption).label"
                :platform="(option as unknown as GroupOption).platform"
                :subscription-type="(option as unknown as GroupOption).subscriptionType"
                :rate-multiplier="(option as unknown as GroupOption).rate"
              />
              <span v-else class="views-admin-subscriptions-view__text-6">{{ t('admin.subscriptions.selectGroup') }}</span>
            </template>
            <template #option="{ option, selected }">
              <GroupOptionItem
                :name="(option as unknown as GroupOption).label"
                :platform="(option as unknown as GroupOption).platform"
                :subscription-type="(option as unknown as GroupOption).subscriptionType"
                :rate-multiplier="(option as unknown as GroupOption).rate"
                :description="(option as unknown as GroupOption).description"
                :selected="selected"
              />
            </template>
          </Select>
          <p class="input-hint">{{ t('admin.subscriptions.groupHint') }}</p>
        </div>
        <div>
          <label class="input-label">{{ t('admin.subscriptions.form.validityDays') }}</label>
          <input v-model.number="assignForm.validity_days" type="number" min="1" max="36500" step="1" :disabled="submitting" class="input" />
          <p class="input-hint">{{ t('admin.subscriptions.validityHint') }}</p>
        </div>
        <div v-if="batchAssignResult" class="batch-assign__result" role="status">
          <p>{{ t('admin.subscriptions.batchAssign.result', { success: batchAssignResult.success_count, failed: batchAssignResult.failed_count }) }}</p>
          <ul v-if="batchAssignResult.errors.length" class="batch-assign__errors">
            <li v-for="(error, index) in batchAssignResult.errors" :key="index">{{ error }}</li>
          </ul>
          <p v-if="batchAssignResult.failed_count > 0" class="input-hint">{{ t('admin.subscriptions.batchAssign.retryHint') }}</p>
        </div>
      </form>
      <template #footer>
        <div class="views-admin-subscriptions-view__panel-22">
          <button @click="closeAssignModal" type="button" :disabled="submitting" class="btn btn-secondary">
            {{ batchAssignResult ? t('common.close') : t('common.cancel') }}
          </button>
          <button :aria-busy="submitting"
            type="submit"
            form="assign-subscription-form"
            :disabled="submitting || (batchAssignEnabled && assignUsers.length === 0)"
            class="btn btn-primary"
          >
            <LoadingButtonContent :loading="submitting" :loading-text="t('admin.subscriptions.assigning')">
            {{ t('admin.subscriptions.assign') }}
            </LoadingButtonContent>
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Issue reset cards -->
    <BaseDialog
      :show="showIssueCardsModal"
      :title="t('admin.subscriptions.issueResetCards')"
      width="narrow"
      @close="closeIssueCardsModal"
    >
      <form id="issue-reset-cards-form" class="views-admin-subscriptions-view__form" @submit.prevent="issueResetCards">
        <p class="views-admin-subscriptions-view__description">
          {{ t('admin.subscriptions.issueResetCardsSelected', { count: selectedCount }) }}
        </p>
        <div>
          <label class="input-label">{{ t('admin.subscriptions.resetCardQuantity') }}</label>
          <input v-model.number="issueCardsForm.quantity" type="number" min="1" max="1000" step="1" class="input" required />
        </div>
        <div>
          <label class="input-label">{{ t('admin.subscriptions.resetCardValidityDays') }}</label>
          <input v-model.number="issueCardsForm.validity_days" type="number" min="1" max="3650" step="1" class="input" required />
        </div>
        <p class="input-hint">{{ t('admin.subscriptions.issueResetCardsTotal', { count: selectedCount * issueCardsForm.quantity }) }}</p>
      </form>
      <template #footer>
        <div class="views-admin-subscriptions-view__panel-22">
          <button type="button" class="btn btn-secondary" @click="closeIssueCardsModal">{{ t('common.cancel') }}</button>
          <button type="submit" form="issue-reset-cards-form" class="btn btn-primary" :disabled="issuingCards">
            {{ issuingCards ? t('common.saving') : t('admin.subscriptions.issueResetCards') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Adjust Subscription Modal -->
    <BaseDialog
      :show="showExtendModal"
      :title="t('admin.subscriptions.adjustSubscription')"
      width="narrow"
      @close="closeExtendModal"
    >
      <form
        v-if="extendingSubscription"
        id="extend-subscription-form"
        @submit.prevent="handleExtendSubscription"
        class="views-admin-subscriptions-view__form"
      >
        <div class="views-admin-subscriptions-view__panel-23">
          <p class="views-admin-subscriptions-view__description">
            {{ t('admin.subscriptions.adjustingFor') }}
            <span class="views-admin-subscriptions-view__text">{{
              extendingSubscription.user?.email
            }}</span>
          </p>
          <p class="views-admin-subscriptions-view__description-2">
            {{ t('admin.subscriptions.currentExpiration') }}:
            <span class="views-admin-subscriptions-view__text">
              {{
                extendingSubscription.expires_at
                  ? formatDateTimeToMinute(extendingSubscription.expires_at)
                  : t('admin.subscriptions.noExpiration')
              }}
            </span>
          </p>
          <p v-if="extendingSubscription.expires_at" class="views-admin-subscriptions-view__description-2">
            {{ t('admin.subscriptions.remainingDays') }}:
            <span class="views-admin-subscriptions-view__text">
              {{ getDaysRemaining(extendingSubscription.expires_at) ?? 0 }}
            </span>
          </p>
        </div>
        <div>
          <label class="input-label">{{ t('admin.subscriptions.form.adjustDays') }}</label>
          <div class="views-admin-subscriptions-view__panel-14">
            <input
              v-model.number="extendForm.days"
              type="number"
              required
              class="views-admin-subscriptions-view__field-3 input"
              :placeholder="t('admin.subscriptions.adjustDaysPlaceholder')"
            />
          </div>
          <p class="input-hint">{{ t('admin.subscriptions.adjustHint') }}</p>
        </div>
      </form>
      <template #footer>
        <div v-if="extendingSubscription" class="views-admin-subscriptions-view__panel-22">
          <button @click="closeExtendModal" type="button" class="btn btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button
            type="submit"
            form="extend-subscription-form"
            :disabled="submitting"
            class="btn btn-primary"
          >
            {{ submitting ? t('admin.subscriptions.adjusting') : t('admin.subscriptions.adjust') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Revoke Confirmation Dialog -->
    <ConfirmDialog
      :show="showRevokeDialog"
      :title="t('admin.subscriptions.revokeSubscription')"
      :message="t('admin.subscriptions.revokeConfirm', { user: revokingSubscription?.user?.email })"
      :confirm-text="t('admin.subscriptions.revoke')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="confirmRevoke"
      @cancel="showRevokeDialog = false"
    />

    <!-- Restore Confirmation Dialog -->
    <ConfirmDialog
      :show="showRestoreDialog"
      :title="t('admin.subscriptions.restoreSubscription')"
      :message="t('admin.subscriptions.restoreConfirm', { user: restoringSubscription?.user?.email })"
      :confirm-text="t('admin.subscriptions.restore')"
      :cancel-text="t('common.cancel')"
      @confirm="confirmRestore"
      @cancel="showRestoreDialog = false"
    />

    <!-- Reset Quota Confirmation Dialog -->
    <ConfirmDialog
      :show="showResetQuotaConfirm"
      :title="t('admin.subscriptions.resetWeeklyTitle')"
      :message="resetWeeklyConfirmMessage"
      :confirm-text="t('admin.subscriptions.resetWeekly')"
      :cancel-text="t('common.cancel')"
      @confirm="confirmResetQuota"
      @cancel="showResetQuotaConfirm = false"
    />

    <!-- Batch operation result -->
    <BaseDialog
      :show="operationResult !== null"
      :title="operationResultTitle"
      width="normal"
      @close="closeOperationResult"
    >
      <div class="sub-op-result">
        <div class="sub-op-result__summary">
          {{ operationResultSummary }}
          <span v-if="operationResult?.kind === 'issue'">
            {{ t('admin.subscriptions.operationResultTotalIssued', { count: operationResult.total_issued }) }}
          </span>
        </div>
        <div
          v-for="item in operationResult?.items || []"
          :key="`${item.subscription_id}-${item.success ? 'ok' : 'error'}`"
          class="sub-op-result__item"
        >
          <div class="sub-op-result__item-header">
            <span class="sub-op-result__label">{{ item.label }}</span>
            <span :class="['badge', item.success ? 'badge-success' : 'badge-danger']">
              {{ item.success ? t('admin.subscriptions.operationResultSuccess') : t('admin.subscriptions.operationResultFailed') }}
            </span>
          </div>
          <p v-if="item.detail" class="sub-op-result__detail">{{ item.detail }}</p>
          <p v-if="item.error" class="sub-op-result__error">
            {{ t('admin.subscriptions.operationResultError', { reason: item.error }) }}
          </p>
        </div>
        <p v-if="operationResult && operationResult.items.length === 0" class="input-hint">
          {{ t('common.noData') }}
        </p>
      </div>
      <template #footer>
        <div class="views-admin-subscriptions-view__panel-22">
          <button type="button" class="btn btn-primary" @click="closeOperationResult">
            {{ t('common.close') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Subscription Guide Modal -->
    <teleport to="body">
      <transition name="modal">
        <div v-if="showGuideModal" class="views-admin-subscriptions-view__panel-24" @mousedown.self="showGuideModal = false">
          <div class="views-admin-subscriptions-view__panel-25" @click="showGuideModal = false"></div>
          <div class="views-admin-subscriptions-view__panel-26 card-body">
            <button type="button" class="views-admin-subscriptions-view__action-9" @click="showGuideModal = false">
              <svg class="views-admin-subscriptions-view__icon-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>

            <h2 class="views-admin-subscriptions-view__heading">{{ t('admin.subscriptions.guide.title') }}</h2>
            <p class="views-admin-subscriptions-view__description-3">{{ t('admin.subscriptions.guide.subtitle') }}</p>

            <!-- Step 1 -->
            <div class="views-admin-subscriptions-view__panel-27">
              <h3 class="views-admin-subscriptions-view__heading-2">
                <span class="views-admin-subscriptions-view__text-12">1</span>
                {{ t('admin.subscriptions.guide.step1.title') }}
              </h3>
              <ol class="views-admin-subscriptions-view__list">
                <li>{{ t('admin.subscriptions.guide.step1.line1') }}</li>
                <li>{{ t('admin.subscriptions.guide.step1.line2') }}</li>
                <li>{{ t('admin.subscriptions.guide.step1.line3') }}</li>
              </ol>
              <div class="views-admin-subscriptions-view__panel-28">
                <router-link
                  to="/admin/groups"
                  @click="showGuideModal = false"
                  class="views-admin-subscriptions-view__router-link"
                >
                  {{ t('admin.subscriptions.guide.step1.link') }}
                  <Icon name="arrowRight" size="xs" />
                </router-link>
              </div>
            </div>

            <!-- Step 2 -->
            <div class="views-admin-subscriptions-view__panel-27">
              <h3 class="views-admin-subscriptions-view__heading-2">
                <span class="views-admin-subscriptions-view__text-12">2</span>
                {{ t('admin.subscriptions.guide.step2.title') }}
              </h3>
              <ol class="views-admin-subscriptions-view__list">
                <li>{{ t('admin.subscriptions.guide.step2.line1') }}</li>
                <li>{{ t('admin.subscriptions.guide.step2.line2') }}</li>
                <li>{{ t('admin.subscriptions.guide.step2.line3') }}</li>
              </ol>
            </div>

            <!-- Step 3 -->
            <div class="views-admin-subscriptions-view__panel-27">
              <h3 class="views-admin-subscriptions-view__heading-2">
                <span class="views-admin-subscriptions-view__text-12">3</span>
                {{ t('admin.subscriptions.guide.step3.title') }}
              </h3>
              <div class="views-admin-subscriptions-view__panel-29">
                <table class="views-admin-subscriptions-view__table">
                  <tbody>
                    <tr v-for="(row, i) in guideActionRows" :key="i" class="views-admin-subscriptions-view__row">
                      <td class="views-admin-subscriptions-view__cell">{{ row.action }}</td>
                      <td class="views-admin-subscriptions-view__cell-2">{{ row.desc }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Tip -->
            <div class="views-admin-subscriptions-view__panel-30">
              {{ t('admin.subscriptions.guide.tip') }}
            </div>

            <div class="views-admin-subscriptions-view__panel-31">
              <button type="button" class="btn btn-primary btn-sm" @click="showGuideModal = false">{{ t('common.close') }}</button>
            </div>
          </div>
        </div>
      </transition>
    </teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import LoadingButtonContent from '@/components/common/LoadingButtonContent.vue'

import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type {
  BulkAssignSubscriptionResult,
  ResetCardIssueResult,
  SubscriptionBulkAction,
  SubscriptionBulkActionResult,
  WeeklyResetResult,
} from '@/api/admin/subscriptions'
import type { PendingSubscription, UserSubscription, Group, GroupPlatform, SubscriptionType } from '@/types'
import type { SimpleUser } from '@/api/admin/usage'
import type { Column } from '@/components/common/types'
import { formatDateTimeToMinute, formatPointAmount, formatPoints } from '@/utils/format'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { useTableSelection } from '@/composables/useTableSelection'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Select from '@/components/common/Select.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import BulkSubscriptionActionDialog from '@/components/admin/subscription/BulkSubscriptionActionDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  getRemainingDurationParts,
  getRemainingExpiryDuration,
  isOneTimeDailyQuota,
  type RemainingDurationParts
} from '@/utils/subscriptionQuota'

const { t } = useI18n()

type PointQuotaWindow = 'daily' | 'weekly' | 'monthly'

function subscriptionUsagePoints(subscription: UserSubscription, window: PointQuotaWindow): number {
  return subscription[`${window}_usage_points`] ?? subscription[`${window}_usage_usd`] ?? 0
}

function subscriptionLimitPoints(subscription: UserSubscription, window: PointQuotaWindow): number | null {
  return subscription.group?.[`${window}_limit_points`] ?? subscription.group?.[`${window}_limit_usd`] ?? null
}

function formatPointRange(used: number, limit: number | null): string {
  return limit == null ? `${formatPointAmount(used)} / —` : `${formatPointAmount(used)} / ${formatPoints(limit)}`
}
const appStore = useAppStore()

interface GroupOption {
  value: string
  label: string
  description: string | null
  platform: GroupPlatform
  subscriptionType: SubscriptionType
  rate: number
}

// Guide modal state
const showGuideModal = ref(false)

const guideActionRows = computed(() => [
  { action: t('admin.subscriptions.guide.actions.adjust'), desc: t('admin.subscriptions.guide.actions.adjustDesc') },
  { action: t('admin.subscriptions.guide.actions.resetWeekly'), desc: t('admin.subscriptions.guide.actions.resetWeeklyDesc') },
  { action: t('admin.subscriptions.guide.actions.revoke'), desc: t('admin.subscriptions.guide.actions.revokeDesc') }
])

// User column display mode: 'email' or 'username'
const userColumnMode = ref<'email' | 'username'>('email')
const USER_COLUMN_MODE_KEY = 'subscription-user-column-mode'

const loadUserColumnMode = () => {
  try {
    const saved = localStorage.getItem(USER_COLUMN_MODE_KEY)
    if (saved === 'email' || saved === 'username') {
      userColumnMode.value = saved
    }
  } catch (e) {
    console.error('Failed to load user column mode:', e)
  }
}

const saveUserColumnMode = () => {
  try {
    localStorage.setItem(USER_COLUMN_MODE_KEY, userColumnMode.value)
  } catch (e) {
    console.error('Failed to save user column mode:', e)
  }
}

const setUserColumnMode = (mode: 'email' | 'username') => {
  userColumnMode.value = mode
  saveUserColumnMode()
}

// All available columns
const allColumns = computed<Column[]>(() => [
  {
    key: 'user',
    label: userColumnMode.value === 'email'
      ? t('admin.subscriptions.columns.user')
      : t('admin.users.columns.username'),
    sortable: false
  },
  { key: 'group', label: t('admin.subscriptions.columns.group'), sortable: false },
  { key: 'usage', label: t('admin.subscriptions.columns.usage'), sortable: false },
  { key: 'expires_at', label: t('admin.subscriptions.columns.expires'), sortable: true },
  { key: 'status', label: t('admin.subscriptions.columns.status'), sortable: true },
  { key: 'actions', label: t('admin.subscriptions.columns.actions'), sortable: false }
])

// Columns that can be toggled (exclude user and actions which are always visible)
const toggleableColumns = computed(() =>
  allColumns.value.filter(col => col.key !== 'user' && col.key !== 'actions')
)

// Hidden columns set
const hiddenColumns = reactive<Set<string>>(new Set())

// Default hidden columns
const DEFAULT_HIDDEN_COLUMNS: string[] = []

// localStorage key
const HIDDEN_COLUMNS_KEY = 'subscription-hidden-columns'

// Load saved column settings
const loadSavedColumns = () => {
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    if (saved) {
      const parsed = JSON.parse(saved) as string[]
      parsed.forEach(key => hiddenColumns.add(key))
    } else {
      DEFAULT_HIDDEN_COLUMNS.forEach(key => hiddenColumns.add(key))
    }
  } catch (e) {
    console.error('Failed to load saved columns:', e)
    DEFAULT_HIDDEN_COLUMNS.forEach(key => hiddenColumns.add(key))
  }
}

// Save column settings to localStorage
const saveColumnsToStorage = () => {
  try {
    localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
  } catch (e) {
    console.error('Failed to save columns:', e)
  }
}

// Toggle column visibility
const toggleColumn = (key: string) => {
  if (hiddenColumns.has(key)) {
    hiddenColumns.delete(key)
  } else {
    hiddenColumns.add(key)
  }
  saveColumnsToStorage()
}

// Check if column is visible
const isColumnVisible = (key: string) => !hiddenColumns.has(key)

// Filtered columns for display
const columns = computed<Column[]>(() =>
  allColumns.value.filter(col =>
    col.key === 'user' || col.key === 'actions' || !hiddenColumns.has(col.key)
  )
)

// Column dropdown state
const showColumnDropdown = ref(false)
const columnDropdownRef = ref<HTMLElement | null>(null)

// Filter options
const statusOptions = computed(() => [
  { value: '', label: t('admin.subscriptions.allStatus') },
  { value: 'active', label: t('admin.subscriptions.status.active') },
  { value: 'expired', label: t('admin.subscriptions.status.expired') },
  { value: 'revoked', label: t('admin.subscriptions.status.revoked') }
])

const subscriptions = ref<UserSubscription[]>([])
const pendingSubscriptions = ref<PendingSubscription[]>([])
const pendingLoading = ref(false)
const groups = ref<Group[]>([])
const loading = ref(true)
let abortController: AbortController | null = null

const {
  selectedIds,
  selectedCount,
  setSelectedIds,
  clear: clearSelection,
  removeMany: removeSelectedIds,
} = useTableSelection<UserSubscription>({
  rows: subscriptions,
  getId: (subscription) => subscription.id,
})

const handleSelectedKeysUpdate = (keys: Array<string | number>) => {
  const visibleIds = new Set(subscriptions.value.map(subscription => subscription.id))
  setSelectedIds(keys.filter((key): key is string => typeof key === 'string' && visibleIds.has(key)))
}

const bulkActions: SubscriptionBulkAction[] = ['extend', 'reset_quota', 'revoke', 'restore']
const bulkAction = ref<SubscriptionBulkAction | null>(null)
const bulkSubscriptions = ref<UserSubscription[]>([])
const bulkTargets = computed(() => {
  const selected = subscriptions.value.filter(subscription => selectedIds.value.includes(subscription.id))
  return {
    extend: selected.filter(subscription => ['active', 'expired'].includes(subscription.status)),
    reset_quota: selected.filter(subscription => subscription.status === 'active'),
    revoke: selected.filter(subscription => subscription.status === 'active'),
    restore: selected.filter(subscription => subscription.status === 'revoked'),
  }
})

const openBulkAction = (action: SubscriptionBulkAction) => {
  if (loading.value || bulkTargets.value[action].length === 0) return
  bulkSubscriptions.value = [...bulkTargets.value[action]]
  bulkAction.value = action
}

const handleBulkCompleted = async (result: SubscriptionBulkActionResult) => {
  removeSelectedIds(result.results.filter(item => item.success).map(item => item.subscription_id))
  if (result.failed_count > 0) {
    appStore.showError(t('admin.subscriptions.bulk.result', { success: result.success_count, failed: result.failed_count }))
  } else {
    appStore.showSuccess(t('admin.subscriptions.bulk.result', { success: result.success_count, failed: result.failed_count }))
  }
  await Promise.all([loadSubscriptions(), loadPendingSubscriptions()])
}

// Toolbar user filter (fuzzy search -> select user_id)
const filterUserKeyword = ref('')
const filterUserResults = ref<SimpleUser[]>([])
const filterUserLoading = ref(false)
const showFilterUserDropdown = ref(false)
const selectedFilterUser = ref<SimpleUser | null>(null)
let filterUserSearchTimeout: ReturnType<typeof setTimeout> | null = null

// User search state
const userSearchKeyword = ref('')
const userSearchResults = ref<SimpleUser[]>([])
const userSearchLoading = ref(false)
const showUserDropdown = ref(false)
const selectedUser = ref<SimpleUser | null>(null)
let userSearchTimeout: ReturnType<typeof setTimeout> | null = null

const filters = reactive({
  status: 'active',
  group_id: '',
  platform: '',
  user_id: null as string | null
})

// Sorting state
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc'
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const showAssignModal = ref(false)
const showExtendModal = ref(false)
const showRevokeDialog = ref(false)
const showRestoreDialog = ref(false)
const showResetQuotaConfirm = ref(false)
const showIssueCardsModal = ref(false)
const submitting = ref(false)
const batchAssignEnabled = ref(false)
const assignUsers = ref<SimpleUser[]>([])
const batchAssignResult = ref<BulkAssignSubscriptionResult | null>(null)
const issuingCards = ref(false)
const resettingSubscription = ref<UserSubscription | null>(null)
const resettingQuota = ref(false)
const extendingSubscription = ref<UserSubscription | null>(null)
const revokingSubscription = ref<UserSubscription | null>(null)
const restoringSubscription = ref<UserSubscription | null>(null)

interface OperationResultItem {
  subscription_id: string
  label: string
  success: boolean
  detail?: string
  error?: string
}

interface OperationResultState {
  kind: 'issue' | 'weekly'
  success_count: number
  failed_count: number
  total_issued: number
  items: OperationResultItem[]
}

const operationResult = ref<OperationResultState | null>(null)

const operationResultTitle = computed(() => {
  if (!operationResult.value) return t('admin.subscriptions.operationResultTitle')
  return operationResult.value.kind === 'issue'
    ? t('admin.subscriptions.operationResultIssueTitle')
    : t('admin.subscriptions.operationResultWeeklyTitle')
})

const operationResultSummary = computed(() => {
  const result = operationResult.value
  if (!result) return ''
  return t('admin.subscriptions.operationResultSummary', {
    success: result.success_count,
    failed: result.failed_count,
  })
})

const issueCardsForm = reactive({
  quantity: 1,
  validity_days: 30,
})

const assignForm = reactive({
  user_id: null as string | null,
  group_id: null as string | null,
  validity_days: 30
})

const extendForm = reactive({
  days: 30
})

// Group options for filter (all groups)
const groupOptions = computed(() => [
  { value: '', label: t('admin.subscriptions.allGroups') },
  ...groups.value.map((g) => ({ value: g.id.toString(), label: g.name }))
])

const platformFilterOptions = computed(() => [
  { value: '', label: t('admin.subscriptions.allPlatforms') },
  { value: 'anthropic', label: 'Anthropic' },
  { value: 'openai', label: 'OpenAI' },
])

// Group options for assign (only subscription type groups)
const subscriptionGroupOptions = computed(() =>
  groups.value
    .filter((g) => g.subscription_type === 'subscription' && g.status === 'active')
    .map((g) => ({
      value: g.id,
      label: g.name,
      description: g.description,
      platform: g.platform,
      subscriptionType: g.subscription_type,
      rate: g.rate_multiplier
    }))
)

const applyFilters = () => {
  clearSelection()
  pagination.page = 1
  loadSubscriptions()
  loadPendingSubscriptions()
}

const loadSubscriptions = async () => {
  if (abortController) {
    abortController.abort()
  }
  const requestController = new AbortController()
  abortController = requestController
  const { signal } = requestController

  loading.value = true
  try {
    const response = await adminAPI.subscriptions.list(
      pagination.page,
      pagination.page_size,
      {
        status: (filters.status as any) || undefined,
        group_id: filters.group_id || undefined,
        platform: filters.platform || undefined,
        user_id: filters.user_id || undefined,
        sort_by: sortState.sort_by,
        sort_order: sortState.sort_order
      },
      {
        signal
      }
    )
    if (signal.aborted || abortController !== requestController) return
    subscriptions.value = response.items
    const visibleIds = new Set(response.items.map(subscription => subscription.id))
    setSelectedIds(selectedIds.value.filter(id => visibleIds.has(id)))
    pagination.total = response.total
    pagination.pages = response.pages
  } catch (error: any) {
    if (signal.aborted || error?.name === 'AbortError' || error?.code === 'ERR_CANCELED') {
      return
    }
    appStore.showError(t('admin.subscriptions.failedToLoad'))
    console.error('Error loading subscriptions:', error)
  } finally {
    if (abortController === requestController) {
      loading.value = false
      abortController = null
    }
  }
}

const loadPendingSubscriptions = async () => {
  pendingLoading.value = true
  try {
    pendingSubscriptions.value = await adminAPI.subscriptions.listPending({
      user_id: filters.user_id || undefined,
      platform: filters.platform || undefined,
      group_id: filters.group_id || undefined,
    })
  } catch (error) {
    console.error('Error loading pending subscriptions:', error)
    appStore.showError(t('admin.subscriptions.failedToLoad'))
  } finally {
    pendingLoading.value = false
  }
}

const loadGroups = async () => {
  try {
    groups.value = await adminAPI.groups.getAll()
  } catch (error) {
    console.error('Error loading groups:', error)
  }
}

// Toolbar user filter search with debounce
const debounceSearchFilterUsers = () => {
  if (filterUserSearchTimeout) {
    clearTimeout(filterUserSearchTimeout)
  }
  filterUserSearchTimeout = setTimeout(searchFilterUsers, 300)
}

const searchFilterUsers = async () => {
  const keyword = filterUserKeyword.value.trim()

  // Clear active user filter if user modified the search keyword
  if (selectedFilterUser.value && keyword !== selectedFilterUser.value.email) {
    selectedFilterUser.value = null
    filters.user_id = null
    applyFilters()
  }

  if (!keyword) {
    filterUserResults.value = []
    return
  }

  filterUserLoading.value = true
  try {
    filterUserResults.value = await adminAPI.usage.searchUsers(keyword)
  } catch (error) {
    console.error('Failed to search users:', error)
    filterUserResults.value = []
  } finally {
    filterUserLoading.value = false
  }
}

const selectFilterUser = (user: SimpleUser) => {
  selectedFilterUser.value = user
  filterUserKeyword.value = user.email
  showFilterUserDropdown.value = false
  filters.user_id = user.id
  applyFilters()
}

const clearFilterUser = () => {
  selectedFilterUser.value = null
  filterUserKeyword.value = ''
  filterUserResults.value = []
  showFilterUserDropdown.value = false
  filters.user_id = null
  applyFilters()
}

// User search with debounce
const debounceSearchUsers = () => {
  // Invalidate the assignment target before the debounced search runs.
  if (selectedUser.value && userSearchKeyword.value.trim() !== selectedUser.value.email) {
    selectedUser.value = null
    assignForm.user_id = null
  }
  if (userSearchTimeout) {
    clearTimeout(userSearchTimeout)
  }
  userSearchTimeout = setTimeout(searchUsers, 300)
}

const searchUsers = async () => {
  const keyword = userSearchKeyword.value.trim()

  if (!keyword) {
    userSearchResults.value = []
    return
  }

  userSearchLoading.value = true
  try {
    const response = await adminAPI.users.list(1, 30, {
      search: keyword, sort_by: 'email', sort_order: 'asc'
    })
    userSearchResults.value = response.items.map(user => ({ id: user.id, email: user.email, deleted: false }))
  } catch (error) {
    console.error('Failed to search users:', error)
    userSearchResults.value = []
  } finally {
    userSearchLoading.value = false
  }
}

const selectUser = (user: SimpleUser) => {
  if (submitting.value) return
  if (batchAssignEnabled.value) {
    if (assignUsers.value.length < 100 && !assignUsers.value.some(selected => selected.id === user.id)) {
      assignUsers.value = [...assignUsers.value, user]
    }
    userSearchKeyword.value = ''
    userSearchResults.value = []
    showUserDropdown.value = false
    return
  }
  selectedUser.value = user
  userSearchKeyword.value = user.email
  showUserDropdown.value = false
  assignForm.user_id = user.id
}

const clearUserSelection = () => {
  selectedUser.value = null
  userSearchKeyword.value = ''
  userSearchResults.value = []
  assignForm.user_id = null
}

const resetAssignUsers = () => {
  clearUserSelection()
  assignUsers.value = []
  batchAssignResult.value = null
}

const handlePageChange = (page: number) => {
  clearSelection()
  pagination.page = page
  loadSubscriptions()
  loadPendingSubscriptions()
}

const handlePageSizeChange = (pageSize: number) => {
  clearSelection()
  pagination.page_size = pageSize
  pagination.page = 1
  loadSubscriptions()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  clearSelection()
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  loadSubscriptions()
}

const closeAssignModal = () => {
  if (submitting.value) return
  showAssignModal.value = false
  batchAssignEnabled.value = false
  assignUsers.value = []
  batchAssignResult.value = null
  assignForm.user_id = null
  assignForm.group_id = null
  assignForm.validity_days = 30
  // Clear user search state
  selectedUser.value = null
  userSearchKeyword.value = ''
  userSearchResults.value = []
  showUserDropdown.value = false
}

const handleAssignSubscription = async () => {
  if (submitting.value) return
  if (batchAssignEnabled.value ? assignUsers.value.length === 0 : !assignForm.user_id) {
    appStore.showError(t('admin.subscriptions.pleaseSelectUser'))
    return
  }
  if (!assignForm.group_id) {
    appStore.showError(t('admin.subscriptions.pleaseSelectGroup'))
    return
  }
  if (!Number.isInteger(assignForm.validity_days) || assignForm.validity_days < 1 || assignForm.validity_days > 36500) {
    appStore.showError(t('admin.subscriptions.validityDaysRequired'))
    return
  }

  submitting.value = true
  try {
    if (batchAssignEnabled.value) {
      batchAssignResult.value = await adminAPI.subscriptions.bulkAssign({
        user_ids: assignUsers.value.map(user => user.id),
        group_id: assignForm.group_id,
        validity_days: assignForm.validity_days,
      })
      const result = batchAssignResult.value
      const successfulUserIDs = new Set(
        Object.entries(result.statuses ?? {})
          .filter(([, status]) => status !== 'failed')
          .map(([userID]) => userID)
      )
      if (successfulUserIDs.size === 0) {
        result.subscriptions.forEach(subscription => successfulUserIDs.add(subscription.user_id))
      }
      assignUsers.value = assignUsers.value.filter(user => !successfulUserIDs.has(user.id))
      if (result.failed_count > 0) {
        appStore.showError(t('admin.subscriptions.batchAssign.result', { success: result.success_count, failed: result.failed_count }))
      } else {
        appStore.showSuccess(t('admin.subscriptions.batchAssign.result', { success: result.success_count, failed: result.failed_count }))
      }
      await Promise.all([loadSubscriptions(), loadPendingSubscriptions()])
      return
    }
    const grant = await adminAPI.subscriptions.assign({
      user_id: assignForm.user_id!,
      group_id: assignForm.group_id!,
      validity_days: assignForm.validity_days
    })
    appStore.showSuccess(grant.activation_status === 'pending'
      ? t('admin.subscriptions.subscriptionQueued')
      : t('admin.subscriptions.subscriptionAssigned'))
    submitting.value = false
    closeAssignModal()
    await Promise.all([loadSubscriptions(), loadPendingSubscriptions()])
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToAssign'))
    console.error('Error assigning subscription:', error)
  } finally {
    submitting.value = false
  }
}

const handleExtend = (subscription: UserSubscription) => {
  extendingSubscription.value = subscription
  extendForm.days = 30
  showExtendModal.value = true
}

const closeExtendModal = () => {
  showExtendModal.value = false
  extendingSubscription.value = null
}

const handleExtendSubscription = async () => {
  if (!extendingSubscription.value) return

  // 前端验证：调整后的过期时间必须在未来
  if (extendingSubscription.value.expires_at) {
    const expiresAt = new Date(extendingSubscription.value.expires_at)
    const newExpiresAt = new Date(expiresAt.getTime() + extendForm.days * 24 * 60 * 60 * 1000)
    if (newExpiresAt <= new Date()) {
      appStore.showError(t('admin.subscriptions.adjustWouldExpire'))
      return
    }
  }

  submitting.value = true
  try {
    await adminAPI.subscriptions.extend(extendingSubscription.value.id, {
      days: extendForm.days
    })
    appStore.showSuccess(t('admin.subscriptions.subscriptionAdjusted'))
    closeExtendModal()
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToAdjust'))
    console.error('Error adjusting subscription:', error)
  } finally {
    submitting.value = false
  }
}

const handleRevoke = (subscription: UserSubscription) => {
  revokingSubscription.value = subscription
  showRevokeDialog.value = true
}

const confirmRevoke = async () => {
  if (!revokingSubscription.value) return

  try {
    await adminAPI.subscriptions.revoke(revokingSubscription.value.id)
    appStore.showSuccess(t('admin.subscriptions.subscriptionRevoked'))
    showRevokeDialog.value = false
    revokingSubscription.value = null
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToRevoke'))
    console.error('Error revoking subscription:', error)
  }
}

const handleRestore = (subscription: UserSubscription) => {
  restoringSubscription.value = subscription
  showRestoreDialog.value = true
}

const confirmRestore = async () => {
  if (!restoringSubscription.value) return

  try {
    await adminAPI.subscriptions.restore(restoringSubscription.value.id)
    appStore.showSuccess(t('admin.subscriptions.subscriptionRestored'))
    showRestoreDialog.value = false
    restoringSubscription.value = null
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToRestore'))
    console.error('Error restoring subscription:', error)
  }
}

const handleResetQuota = (subscription: UserSubscription) => {
  setSelectedIds([subscription.id])
  resettingSubscription.value = subscription
  showResetQuotaConfirm.value = true
}

const openBulkResetWeekly = () => {
  if (selectedCount.value <= 0) return
  resettingSubscription.value = null
  showResetQuotaConfirm.value = true
}

const resetWeeklyConfirmMessage = computed(() => {
  if (resettingSubscription.value) {
    return t('admin.subscriptions.resetWeeklyConfirmSingle', {
      user: resettingSubscription.value.user?.email || resettingSubscription.value.id,
    })
  }
  return t('admin.subscriptions.resetWeeklyConfirm', { count: selectedCount.value })
})

const closeIssueCardsModal = () => {
  if (issuingCards.value) return
  showIssueCardsModal.value = false
  issueCardsForm.quantity = 1
  issueCardsForm.validity_days = 30
}

const subscriptionResultLabel = (subscriptionId: string): string => {
  const subscription = subscriptions.value.find(item => item.id === subscriptionId)
  if (!subscription) return subscriptionId
  const email = subscription.user?.email
  const group = subscription.group?.name
  if (email && group) return `${email} · ${group}`
  return email || group || subscriptionId
}

const setIssueOperationResult = (result: ResetCardIssueResult) => {
  operationResult.value = {
    kind: 'issue',
    success_count: result.success_count,
    failed_count: result.failed_count,
    total_issued: result.total_issued,
    items: result.items.map(item => ({
      subscription_id: item.subscription_id,
      label: subscriptionResultLabel(item.subscription_id),
      success: item.success,
      detail: item.success
        ? t('admin.subscriptions.operationResultIssuedDetail', { count: item.issued_count })
        : undefined,
      error: item.success ? undefined : (item.error_code || item.error || t('common.error')),
    })),
  }
}

const setWeeklyOperationResult = (result: WeeklyResetResult) => {
  operationResult.value = {
    kind: 'weekly',
    success_count: result.success_count,
    failed_count: result.failed_count,
    total_issued: 0,
    items: result.items.map(item => ({
      subscription_id: item.subscription_id,
      label: subscriptionResultLabel(item.subscription_id),
      success: item.success,
      detail: item.success
        ? t('admin.subscriptions.operationResultResetDetail', {
          resetAt: item.reset_at ? formatDateTimeToMinute(item.reset_at) : t('common.unknown'),
          endAt: item.weekly_window_end ? formatDateTimeToMinute(item.weekly_window_end) : t('common.unknown'),
        })
        : undefined,
      error: item.success ? undefined : (item.error_code || item.error || t('common.error')),
    })),
  }
}

const closeOperationResult = () => {
  operationResult.value = null
}

const issueResetCards = async () => {
  if (selectedCount.value <= 0 || issuingCards.value) return
  if (!Number.isInteger(issueCardsForm.quantity) || issueCardsForm.quantity < 1 || issueCardsForm.quantity > 1000) {
    appStore.showError(t('admin.subscriptions.resetCardQuantityInvalid'))
    return
  }
  if (!Number.isInteger(issueCardsForm.validity_days) || issueCardsForm.validity_days < 1 || issueCardsForm.validity_days > 3650) {
    appStore.showError(t('admin.subscriptions.resetCardValidityInvalid'))
    return
  }
  issuingCards.value = true
  try {
    const result = await adminAPI.subscriptions.issueResetCards({
      subscription_ids: selectedIds.value,
      quantity: issueCardsForm.quantity,
      validity_days: issueCardsForm.validity_days,
    })
    if (result.failed_count > 0) {
      appStore.showError(t('admin.subscriptions.issueResetCardsPartial', {
        success: result.success_count,
        failed: result.failed_count,
      }))
    } else {
      appStore.showSuccess(t('admin.subscriptions.issueResetCardsSuccess', { count: result.total_issued }))
    }
    setIssueOperationResult(result)
    showIssueCardsModal.value = false
    issueCardsForm.quantity = 1
    issueCardsForm.validity_days = 30
    clearSelection()
    await loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.issueResetCardsFailed'))
    console.error('Error issuing reset cards:', error)
  } finally {
    issuingCards.value = false
  }
}

const confirmResetQuota = async () => {
  const ids = resettingSubscription.value ? [resettingSubscription.value.id] : selectedIds.value
  if (ids.length === 0) return
  if (resettingQuota.value) return
  resettingQuota.value = true
  try {
    const result = await adminAPI.subscriptions.resetWeekly(ids)
    if (result.failed_count > 0) {
      appStore.showError(t('admin.subscriptions.resetWeeklyPartial', {
        success: result.success_count,
        failed: result.failed_count,
      }))
    } else {
      appStore.showSuccess(t('admin.subscriptions.resetWeeklySuccess', { count: result.success_count }))
    }
    setWeeklyOperationResult(result)
    showResetQuotaConfirm.value = false
    resettingSubscription.value = null
    clearSelection()
    await loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToResetWeekly'))
    console.error('Error resetting quota:', error)
  } finally {
    resettingQuota.value = false
  }
}

// Helper functions
const getDaysRemaining = (expiresAt: string): number | null => {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  if (diff < 0) return null
  return Math.ceil(diff / (1000 * 60 * 60 * 24))
}

const formatRemainingExpiry = (expiresAt: string): string | null => {
  const duration = getRemainingExpiryDuration(expiresAt)
  if (!duration) return null
  if (duration.unit === 'days') {
    return t('admin.subscriptions.daysRemaining', { days: duration.days })
  }
  if (duration.hours) {
    return t('admin.subscriptions.hoursMinutesRemaining', {
      hours: duration.hours,
      minutes: duration.minutes
    })
  }
  return t('admin.subscriptions.minutesRemaining', { minutes: duration.minutes })
}

const isExpiringSoon = (expiresAt: string): boolean => {
  const days = getDaysRemaining(expiresAt)
  return days !== null && days <= 7
}

const getProgressWidth = (used: number | null | undefined, limit: number | null): string => {
  if (!limit || limit === 0) return '0%'
  const usedValue = used ?? 0
  const percentage = Math.min((usedValue / limit) * 100, 100)
  return `${percentage}%`
}

const getProgressClass = (used: number | null | undefined, limit: number | null): string => {
  if (!limit || limit === 0) return 'status-fill--neutral'
  const usedValue = used ?? 0
  const percentage = (usedValue / limit) * 100
  if (percentage >= 90) return 'status-fill--danger'
  if (percentage >= 70) return 'status-fill--warning'
  return 'status-fill--success'
}

const formatResetDuration = (parts: RemainingDurationParts): string => {
  if (parts.days > 0) {
    return t('admin.subscriptions.resetInDaysHours', { days: parts.days, hours: parts.hours })
  }

  if (parts.hours > 0) {
    return t('admin.subscriptions.resetInHoursMinutes', { hours: parts.hours, minutes: parts.minutes })
  }

  return t('admin.subscriptions.resetInMinutes', { minutes: parts.minutes })
}

const formatQuotaEndDuration = (parts: RemainingDurationParts): string => {
  if (parts.days > 0) {
    return t('admin.subscriptions.quotaEndsInDaysHours', { days: parts.days, hours: parts.hours })
  }

  if (parts.hours > 0) {
    return t('admin.subscriptions.quotaEndsInHoursMinutes', { hours: parts.hours, minutes: parts.minutes })
  }

  return t('admin.subscriptions.quotaEndsInMinutes', { minutes: parts.minutes })
}

const formatDailyUsageWindow = (subscription: UserSubscription): string => {
  if (isOneTimeDailyQuota(subscription) && subscription.expires_at) {
    const parts = getRemainingDurationParts(subscription.expires_at)
    return parts ? formatQuotaEndDuration(parts) : t('admin.subscriptions.windowNotActive')
  }

  return formatResetTime(subscription.daily_window_start, 'daily')
}

// Format reset time based on window start and period type
const formatResetTime = (windowStart: string | null, period: 'daily' | 'weekly' | 'monthly'): string => {
  if (!windowStart) return t('admin.subscriptions.windowNotActive')

  const start = new Date(windowStart)
  const now = new Date()

  // Calculate reset time based on period
  let resetTime: Date
  switch (period) {
    case 'daily':
      resetTime = new Date(start.getTime() + 24 * 60 * 60 * 1000)
      break
    case 'weekly':
      resetTime = new Date(start.getTime() + 7 * 24 * 60 * 60 * 1000)
      break
    case 'monthly':
      resetTime = new Date(start.getTime() + 30 * 24 * 60 * 60 * 1000)
      break
  }

  const parts = getRemainingDurationParts(resetTime, now)

  return parts ? formatResetDuration(parts) : t('admin.subscriptions.windowNotActive')
}

// Handle click outside to close dropdowns
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('[data-assign-user-search]')) showUserDropdown.value = false
  if (!target.closest('[data-filter-user-search]')) showFilterUserDropdown.value = false
  if (columnDropdownRef.value && !columnDropdownRef.value.contains(target)) {
    showColumnDropdown.value = false
  }
}

onMounted(() => {
  loadUserColumnMode()
  loadSavedColumns()
  loadSubscriptions()
  loadPendingSubscriptions()
  loadGroups()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  if (filterUserSearchTimeout) {
    clearTimeout(filterUserSearchTimeout)
  }
  if (userSearchTimeout) {
    clearTimeout(userSearchTimeout)
  }
})
</script>

<style scoped>
.sub-bulk-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.sub-bulk-actions__count {
  color: var(--color-text-secondary);
  font-size: var(--font-size-xs);
  white-space: nowrap;
}

.reset-card-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.75rem;
  padding-left: 3rem;
  color: var(--color-text-tertiary);
  font-size: var(--font-size-3xs);
}

.sub-op-result {
  display: grid;
  gap: 0.75rem;
  max-height: min(60vh, 32rem);
  overflow-y: auto;
}

.sub-op-result__summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  font-weight: 600;
}

.sub-op-result__item {
  display: grid;
  gap: 0.35rem;
  padding: 0.75rem;
  border: 1px solid var(--glass-border);
  border-radius: var(--radius-lg);
  background: var(--glass-layer-inset-bg);
}

.sub-op-result__item-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.sub-op-result__label {
  min-width: 0;
  overflow: hidden;
  color: var(--color-text-primary);
  font-size: var(--font-size-sm);
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sub-op-result__detail {
  color: var(--color-text-secondary);
  font-size: var(--font-size-xs);
}

.sub-op-result__error {
  color: var(--color-danger, #dc2626);
  font-size: var(--font-size-xs);
  overflow-wrap: anywhere;
}

.admin-pending-list {
  display: grid;
  gap: 1rem;
  margin-top: 1rem;
  padding: 1rem;
}

.admin-pending-list__header,
.admin-pending-item > div,
.admin-pending-item dl > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.admin-pending-list__header h2 {
  color: var(--color-text-primary);
  font-size: var(--type-section-title-size);
}

.admin-pending-list__header p,
.admin-pending-item dt {
  color: var(--color-text-tertiary);
  font-size: var(--type-caption-size);
}

.admin-pending-list__items {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr));
  gap: 0.75rem;
}

.admin-pending-item {
  display: grid;
  gap: 0.75rem;
  padding: 0.875rem;
  border: 1px solid var(--glass-border);
  border-radius: var(--radius-lg);
  background: var(--glass-layer-inset-bg);
  backdrop-filter: blur(var(--glass-layer-inset-blur)) saturate(var(--glass-saturate));
}

.admin-pending-item dl {
  display: grid;
  gap: 0.375rem;
}

.admin-pending-item dd {
  color: var(--color-text-secondary);
  text-align: right;
}

.usage-row > * + * {
  margin-top: 0.25rem;
}

.usage-label {
  flex-shrink: 0;
  width: 2.5rem;
  color: var(--color-text-tertiary);
  font-size: var(--font-size-xs);
  font-weight: 500;
}

.usage-amount {
  color: var(--color-text-secondary);
  font-size: var(--font-size-xs);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.reset-info {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  padding-left: 3rem;
  color: #2563eb;
  font-size: var(--font-size-3xs);
}

.dark .reset-info {
  color: #60a5fa;
}

.batch-assign__toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}

.batch-assign__option:disabled {
  opacity: 0.5;
}

.batch-assign__selected {
  margin-top: 0.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.batch-assign__count {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.batch-assign__list {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 10rem;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.batch-assign__item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.25rem 0.75rem;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border-subtle);
  background: var(--glass-bg-subtle);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.batch-assign__user {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.batch-assign__uid {
  color: var(--color-text-tertiary);
}

.batch-assign__remove {
  display: inline-flex;
  align-items: center;
  padding: 0.125rem;
  border: 0;
  background: transparent;
  color: var(--color-icon-muted);
  cursor: pointer;
}

.batch-assign__result {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.batch-assign__errors {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 10rem;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  color: var(--color-text-danger);
}
</style>
