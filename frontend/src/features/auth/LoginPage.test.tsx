import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { describe, expect, it } from 'vitest'
import { useSesi } from '../../stores/session'
import { LoginPage } from './LoginPage'

function renderLogin() {
  const router = createMemoryRouter(
    [
      { path: '/login', element: <LoginPage /> },
      { path: '/', element: <p>Beranda</p> },
    ],
    { initialEntries: ['/login'] },
  )
  render(<RouterProvider router={router} />)
}

describe('LoginPage', () => {
  it('menyimpan sesi dan pindah ke beranda saat login berhasil', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.type(screen.getByLabelText('Email'), 'rina.mahasiswa@contoh.ac.id')
    await user.type(screen.getByLabelText('Kata sandi'), 'rahasia123')
    await user.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByText('Beranda')).toBeInTheDocument()
    expect(useSesi.getState().token).toBe('token-uji')
    expect(useSesi.getState().pengguna?.peran).toBe('mahasiswa')
  })

  it('menampilkan pesan server saat kredensial salah', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.type(screen.getByLabelText('Email'), 'rina.mahasiswa@contoh.ac.id')
    await user.type(screen.getByLabelText('Kata sandi'), 'salah')
    await user.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Email atau kata sandi salah')
    expect(useSesi.getState().token).toBeNull()
  })

  it('memvalidasi isian sebelum mengirim', async () => {
    const user = userEvent.setup()
    renderLogin()

    await user.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByText('Format email tidak valid')).toBeInTheDocument()
    expect(screen.getByText('Kata sandi wajib diisi')).toBeInTheDocument()
  })
})
