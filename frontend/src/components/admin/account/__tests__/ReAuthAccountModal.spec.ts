import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Account } from '@/types'
import ReAuthAccountModal from '../ReAuthAccountModal.vue'

const api = vi.hoisted(() => ({
  generateAuthUrl: vi.fn(), exchangeCode: vi.fn(), applyOAuthCredentials: vi.fn(),
  refreshOpenAIToken: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { accounts: api, gemini: api, antigravity: api, grok: api } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError: vi.fn() }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({}) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const imported = (platform: Account['platform'], id = 'imported') => ({
  id, platform, type: 'oauth', status: 'inactive', schedulable: false,
  credentials: {}, credentials_status: { login_only: true }
} as Account)

const session = (state: string) => ({
  auth_url: `https://example.test/authorize?state=${state}`, session_id: `session-${state}`, state
})

beforeEach(() => {
  vi.resetAllMocks()
  api.generateAuthUrl.mockResolvedValue(session('current'))
  api.exchangeCode.mockResolvedValue({ access_token: 'issued' })
  api.applyOAuthCredentials.mockResolvedValue({ id: 'imported', status: 'active' })
})

async function open(platform: Account['platform']) {
  const wrapper = mount(ReAuthAccountModal, {
    props: { show: false, account: null },
    global: { stubs: {
      BaseDialog: { template: '<div><slot/><footer><slot name="footer"/></footer></div>' },
      Icon: true, LoadingButtonContent: { template: '<span><slot/></span>' }
    } }
  })
  await wrapper.setProps({ show: true, account: imported(platform) })
  if (platform === 'grok') await wrapper.get('input[value="manual"]').setValue(true)
  await wrapper.get('button.btn-primary').trigger('click')
  await flushPromises()
  return wrapper
}

it.each(['gemini', 'antigravity', 'openai', 'grok', 'anthropic'] as const)(
  'applies the decoded %s callback to the original imported account', async platform => {
    const wrapper = await open(platform)
    await wrapper.get('textarea').setValue('http://localhost/auth/callback?state=current&code=abc%2F%2B%3D&scope=test')
    await wrapper.get('footer .btn-primary').trigger('click')
    await flushPromises()
    expect(api.exchangeCode.mock.calls[0]?.at(-1)).toMatchObject({
      session_id: 'session-current',
      ...(platform === 'anthropic' ? { code: 'abc/+=#current' } : { code: 'abc/+=', state: 'current' })
    })
    expect(api.applyOAuthCredentials).toHaveBeenCalledWith('imported', expect.objectContaining({
      credentials: expect.objectContaining({ access_token: 'issued' })
    }))
    expect(wrapper.emitted('reauthorized')).toHaveLength(1)
  }
)

it('uses the new session state when a bare code follows regeneration', async () => {
  const wrapper = await open('openai')
  await wrapper.get('textarea').setValue('?code=old&state=current')
  api.generateAuthUrl.mockResolvedValueOnce(session('next'))
  await wrapper.get('.components-account-oauth-authorization-flow__action-5').trigger('click')
  await flushPromises()
  await wrapper.get('textarea').setValue('fresh')
  await wrapper.get('footer .btn-primary').trigger('click')
  await flushPromises()
  expect(api.exchangeCode).toHaveBeenCalledWith('/admin/openai/exchange-code', {
    session_id: 'session-next', code: 'fresh', state: 'next'
  })
})

it('does not write a late exchange result to another account', async () => {
  const wrapper = await open('openai')
  let finish!: (result: unknown) => void
  api.exchangeCode.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await wrapper.get('textarea').setValue('first')
  await wrapper.get('footer .btn-primary').trigger('click')
  await wrapper.setProps({ show: false, account: null })
  await wrapper.setProps({ show: true, account: imported('openai', 'second') })
  finish({ access_token: 'issued' })
  await flushPromises()
  expect(api.applyOAuthCredentials).not.toHaveBeenCalled()
  expect(wrapper.emitted('close')).toBeUndefined()
})

it('rejects unrelated or failed callbacks and accepts a corrected query', async () => {
  const wrapper = await open('openai')
  for (const input of ['?code=old&state=other', '?error=access_denied&state=current', '?code=a&code=b']) {
    await wrapper.get('textarea').setValue(input)
    expect(wrapper.get('[role="alert"]').text()).toBeTruthy()
    expect(wrapper.get('footer .btn-primary').attributes('disabled')).toBeDefined()
  }
  expect(api.exchangeCode).not.toHaveBeenCalled()
  await wrapper.get('textarea').setValue('?code=a%2Bb&state=current')
  await wrapper.get('footer .btn-primary').trigger('click')
  await flushPromises()
  expect(api.exchangeCode).toHaveBeenCalledWith('/admin/openai/exchange-code', {
    session_id: 'session-current', code: 'a+b', state: 'current'
  })
})

it('prevents a second exchange while saving the first result', async () => {
  const wrapper = await open('openai')
  let finish!: (result: unknown) => void
  api.applyOAuthCredentials.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await wrapper.get('textarea').setValue('first')
  await wrapper.get('footer .btn-primary').trigger('click')
  await flushPromises()
  expect(wrapper.get('footer .btn-primary').attributes('disabled')).toBeDefined()
  await wrapper.get('footer .btn-primary').trigger('click')
  finish({ id: 'imported' })
  await flushPromises()
  expect(api.exchangeCode).toHaveBeenCalledTimes(1)
  expect(wrapper.emitted('reauthorized')).toHaveLength(1)
})

it('accepts a single OpenAI refresh token and keeps it when the provider does not rotate it', async () => {
  const wrapper = await open('openai')
  api.refreshOpenAIToken.mockResolvedValueOnce({ access_token: 'issued' })
  await wrapper.get('input[value="refresh_token"]').setValue(true)
  await wrapper.get('textarea').setValue('one\ntwo')
  expect(wrapper.get('button.btn-primary').attributes('disabled')).toBeDefined()
  await wrapper.get('textarea').setValue('one')
  await wrapper.get('button.btn-primary').trigger('click')
  await flushPromises()
  expect(api.refreshOpenAIToken).toHaveBeenCalledTimes(1)
  expect(api.applyOAuthCredentials).toHaveBeenCalledWith('imported', expect.objectContaining({
    credentials: expect.objectContaining({ access_token: 'issued', refresh_token: 'one' })
  }))
})
