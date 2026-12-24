# Buka dan Tutup Kasir — luma-backend-projek

## Ringkas

Untuk mencocokkan uang tunai di laci dengan penjualan, saat ganti shift atau di akhir hari. Kasir memasukkan modal awal waktu
membuka, lalu menghitung uang di laci waktu menutup. Luma menghitung selisihnya. Setiap akun kasir punya shift sendiri di
setiap cabang.

## Untuk user

1. **Buka Kasir** di menu **Kasir**: isi **Modal di Laci** (uang kembalian yang sudah ada, boleh 0). Tanpa ini layar Kasir belum
   bisa menerima pembayaran.
2. Jual seperti biasa.
3. **Tutup Kasir**: hitung semua uang tunai di laci termasuk modal, isi **Uang di Laci** dan **Catatan** bila perlu. Jumlah yang
   seharusnya baru muncul setelah ditutup, supaya uangnya benar-benar dihitung.
4. Laporannya ada di **Riwayat Transaksi**, tab **Tutup Kasir**, untuk yang punya menu itu.

| Hasil | Arti |
|---|---|
| Pas | Uang di laci sama dengan hitungan Luma |
| Kurang Rp... | Uang di laci lebih sedikit |
| Lebih Rp... | Uang di laci lebih banyak |
| Masih buka | Belum ditutup |

- Lupa ditutup: yang punya menu **Riwayat Transaksi** bisa membuka laporannya lalu menekan **Tutup Kasir Ini**.
- Uang tidak cocok: notifikasi "Uang kasir kurang" atau "Uang kasir lebih" dikirim.
- Seharusnya = modal awal + penjualan tunai - uang yang dikembalikan karena transaksi dibatalkan. QRIS hanya ditampilkan sebagai
  penjualan nontunai, karena uangnya tidak masuk laci.
- Uang yang diambil dari laci untuk belanja belum dicatat otomatis: tulis di Catatan.

## Pemicu

| Aksi | API | Menu | Sumber |
|---|---|---|---|
| Shift saya yang buka | `GET /api/cashier-shifts/current` | Kasir | `cashier-shifts/service.ts` `getCurrentShiftService` |
| Buka Kasir | `POST /api/cashier-shifts` | Kasir | `openShiftService` |
| Tutup Kasir | `POST /api/cashier-shifts/{id}/close` | Kasir (milik sendiri) atau Riwayat Transaksi | `closeShiftService` |
| Daftar laporan | `GET /api/cashier-shifts` | Riwayat Transaksi | `getShiftsService` |
| Satu laporan, juga dari notifikasi | `GET /api/cashier-shifts/{id}` | Riwayat Transaksi | `getShiftService` |

Tidak bisa dipakai lewat API integrasi. Pesanan dari API integrasi tidak masuk hitungan laci.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `opening_cash` (buka) | Ya | Bilangan bulat, boleh 0 |
| `company_id` (buka, daftar, current) | Tidak | Cabang |
| `closing_cash` (tutup) | Ya | Uang yang dihitung, bilangan bulat, boleh 0 |
| `note` (tutup) | Tidak | Maksimal 255 karakter |

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Modal / uang kosong atau salah | `Modal di laci wajib diisi dengan angka bulat, boleh 0` / `Uang di laci wajib diisi dengan angka bulat, boleh 0` | 400 | `cashier-shifts/service.ts` |
| 2 | Catatan terlalu panjang | `Catatan maksimal 255 karakter` | 400 | idem |
| 3 | Masih punya shift buka di cabang itu | `Kasir Anda di cabang ini masih buka. Tutup dulu sebelum membuka lagi` | 409 | idem |
| 4 | Sudah ditutup | `Kasir ini sudah ditutup` | 409 | idem |
| 5 | Milik orang, cabang, atau usaha lain | `Kasir yang dibuka tidak ditemukan` | 404 | idem |

## Aturan bisnis

- Uang transaksi yang dibatalkan keluar dari shift asalnya bila masih buka, lalu shift orang yang membatalkan, lalu shift yang
  terakhir dibuka di cabang itu. Bila tidak ada yang buka, tidak masuk hitungan laci mana pun.
- Laporan shift yang sudah ditutup tidak bisa dibuka lagi.

## Respons

Laporan: `opening_cash`, `closing_cash`, `cash_sales`, `cash_refunds`, `non_cash_sales`, `transaction_count`, `expected_cash`,
`difference` (negatif = kurang, null = masih buka), `cashier`, `closer`, `note`, `opened_at`, `closed_at`.

## Data yang dicek

`cashier_shifts`, `transactions` (`shift_id`, `refund_shift_id`).

```relasi
Kasir | memanggil | POST /api/cashier-shifts
Kasir | memanggil | POST /api/cashier-shifts/{id}/close
Riwayat Transaksi | memanggil | GET /api/cashier-shifts
Tutup Kasir | bagian dari | Kasir
Tutup Kasir | membutuhkan | Buka Kasir
```
