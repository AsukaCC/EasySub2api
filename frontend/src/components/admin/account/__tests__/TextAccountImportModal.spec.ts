import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import TextAccountImportModal from '../TextAccountImportModal.vue'

const { save } = vi.hoisted(() => ({ save: vi.fn() }))
vi.mock('@/api/admin/accountLogin', () => ({ importLoginCredentials: save }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('requires a platform, retries an uncertain request once with the same key, then keeps only failed rows', async () => {
  const wrapper = mount(TextAccountImportModal, { global: { stubs: {
    BaseDialog: { template: '<div><slot/><slot name="footer"/></div>' },
    Select: { template: `<button type="button" @click="$emit('update:modelValue', 'openai')"/>` }
  } } })
  const last = 'b---- pass ----MY'
  const text = `a----pass----MY\n\n${last}`
  await wrapper.get('textarea').setValue(text)
  expect(wrapper.get('[type="submit"]').attributes('disabled')).toBeDefined()
  await wrapper.get('form button').trigger('click')
  save.mockRejectedValueOnce(new Error('timeout'))
    .mockResolvedValueOnce({ created: 1, errors: [{ line: 3, reason: 'save' }] })
    .mockResolvedValueOnce({ created: 1, errors: [] })
  const submit = async () => {
    await wrapper.get('form').trigger('submit')
    await flushPromises()
  }
  await submit()
  expect(wrapper.get('textarea').element.value).toBe(text)
  await submit()
  expect(save.mock.calls[1]).toEqual(['openai', text, save.mock.calls[0][2]])
  expect(wrapper.get('textarea').element.value).toBe(last)
  expect(wrapper.emitted('close')).toBeUndefined()
  await submit()
  expect(save.mock.calls[2][2]).not.toBe(save.mock.calls[1][2])
  expect(wrapper.emitted('imported')).toHaveLength(2)
  expect(wrapper.emitted('close')).toHaveLength(1)
})
