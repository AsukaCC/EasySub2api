import apiClient from '../client'
import type { AccountPlatform } from '@/types'

export interface LoginImportResult {
  created: number
  errors: { line: number; reason: 'format' | 'invalid' | 'duplicate' | 'save' }[]
}

export async function importLoginCredentials(platform: AccountPlatform, text: string, key: string) {
  const { data } = await apiClient.post<LoginImportResult>(
    '/admin/accounts/import/login-credentials',
    { platform, text },
    { headers: { 'Idempotency-Key': key } }
  )
  return data
}

export interface AccountLoginCredentials {
  login_username?: string
  login_password?: string
  login_totp_secret?: string
}

export async function getAccountLoginCredentials(id: string, signal?: AbortSignal) {
  const { data } = await apiClient.get<AccountLoginCredentials>(`/admin/accounts/${id}/login-credentials`, { signal })
  return data
}
