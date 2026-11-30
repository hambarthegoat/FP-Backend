import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterAll, afterEach, beforeAll } from 'vitest'
import { useSesi } from '../stores/session'
import { server } from './server'

beforeAll(() => server.listen({ onUnhandledFrame: 'error' }))
afterEach(() => {
  cleanup()
  server.resetHandlers()
  sessionStorage.clear()
  useSesi.setState({ token: null, kedaluwarsaPada: null, pengguna: null, alasanKeluar: null })
})
afterAll(() => server.close())
