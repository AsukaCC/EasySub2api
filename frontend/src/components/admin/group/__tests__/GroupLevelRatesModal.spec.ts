import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { adminAPI } from '@/api'
import type { AdminGroup } from '@/types'
import GroupLevelRatesModal from '../GroupLevelRatesModal.vue'

vi.mock('@/api', () => ({ adminAPI: { groups: { update: vi.fn() } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

function mountModal() {
  const rule = { id: 'a', name: 'Morning', enabled: true, start_at: '2026-12-01T00:00:00Z', end_at: '2026-12-31T00:00:00Z', discount_coefficient: 0.8, activation_spend: 0 }
  return mount(GroupLevelRatesModal, {
    props: { show: true, group: { id: 'group', dynamic_rate_rules: [rule, { ...rule, id: 'b', apply_user_multiplier: true }] } as AdminGroup },
    global: { stubs: { BaseDialog: { template: '<div><slot/><slot name="footer"/></div>' }, PlatformIcon: true, Icon: true, DateTimePicker: true } },
  })
}

describe('GroupLevelRatesModal user multiplier', () => {
  it('defaults legacy and new rules to off without resetting configured rules', async () => {
    const wrapper = mountModal()
    await wrapper.get('.level-rates-modal__section-heading button').trigger('click')
    expect(wrapper.findAll('[role="switch"]').map(button => button.attributes('aria-checked'))).toEqual(['false', 'true', 'false'])
    wrapper.unmount()
  })
  it('persists each switch independently', async () => {
    const wrapper = mountModal()
    await wrapper.get('#dynamic-user-rate-0').trigger('click')
    await wrapper.get('#dynamic-user-rate-1').trigger('click')
    await wrapper.get('.btn-primary').trigger('click')
    await flushPromises()
    expect(adminAPI.groups.update).toHaveBeenCalledWith('group', { dynamic_rate_rules: [
      expect.objectContaining({ id: 'a', apply_user_multiplier: true }),
      expect.objectContaining({ id: 'b', apply_user_multiplier: false }),
    ] })
    wrapper.unmount()
  })
})
