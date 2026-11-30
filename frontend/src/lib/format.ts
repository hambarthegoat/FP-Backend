const fmtWaktu = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  dateStyle: 'medium',
  timeStyle: 'short',
})

/** Waktu RFC 3339 dari API ditampilkan dalam WIB (Kamus Data Bersama). */
export function formatWaktuWIB(iso: string): string {
  return `${fmtWaktu.format(new Date(iso))} WIB`
}
