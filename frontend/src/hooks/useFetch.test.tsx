import { act, renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/client'
import { useFetch } from './useFetch'

describe('useFetch', () => {
  it('membatalkan permintaan lama saat deps berganti', async () => {
    const sinyal: AbortSignal[] = []
    const fetcher = vi.fn((filter: string) => (signal: AbortSignal) => {
      sinyal.push(signal)
      return new Promise<string>((resolve) => setTimeout(() => resolve(filter), 10))
    })

    const { result, rerender } = renderHook(({ filter }) => useFetch(fetcher(filter), [filter]), {
      initialProps: { filter: 'a' },
    })
    rerender({ filter: 'b' })

    await waitFor(() => expect(result.current.loading).toBe(false))
    expect(result.current.data).toBe('b')
    expect(sinyal[0]?.aborted).toBe(true)
  })

  it('menyimpan ApiError dan memuat ulang saat diminta', async () => {
    let panggilan = 0
    const { result } = renderHook(() =>
      useFetch(async () => {
        panggilan += 1
        if (panggilan === 1) throw new ApiError(503, 'HTTP_503', 'Server sedang bermasalah.')
        return 'ok'
      }, []),
    )

    await waitFor(() => expect(result.current.error?.kode).toBe('HTTP_503'))
    act(() => result.current.muatUlang())
    await waitFor(() => expect(result.current.data).toBe('ok'))
    expect(result.current.error).toBeNull()
  })
})
