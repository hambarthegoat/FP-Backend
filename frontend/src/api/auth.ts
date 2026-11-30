import { request } from './client'
import type { LoginRequest, LoginResponse } from './types'

export function login(data: LoginRequest, signal?: AbortSignal): Promise<LoginResponse> {
  return request<LoginResponse>('/api/v1/auth/login', { method: 'POST', body: data, auth: false, signal })
}
