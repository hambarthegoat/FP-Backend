// Alias tipe dari kontrak. schema.ts dibangkitkan dengan `npm run gen:api`; jangan diubah tangan.
import type { components } from './schema'

type Skema = components['schemas']

export type Peran = Skema['Peran']
export type Pengguna = Skema['Pengguna']
export type LoginRequest = Skema['LoginRequest']
export type LoginResponse = Skema['LoginResponse']
export type ErrorResponse = Skema['ErrorResponse']
export type DetailField = Skema['DetailField']
