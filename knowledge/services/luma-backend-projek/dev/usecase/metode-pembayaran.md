# Metode pembayaran — luma-backend-projek

## Ringkas

Usaha mengaktifkan metode bayar yang tersedia (master `flex_params` `PAYMENT_METHODS`: **Tunai**, **QRIS**,
**Virtual Account**, **E-Wallet**). Tunai bebas diaktifkan. Metode selain Tunai hanya bisa diaktifkan bila **Midtrans sudah
terhubung dan aktif** (`midtrans-hubungkan`). Satu usaha satu baris per jenis metode.

## Untuk user

**Kasir** hanya memakai **Tunai** dan **QRIS**. Virtual Account dan E-Wallet disiapkan untuk aplikasi pemesanan pelanggan nanti;
kartunya menampilkan logo bank dan e-wallet yang didukung.

Menu **Metode Pembayaran** (`/data-master/metode-pembayaran`, "Aktifkan metode pembayaran dan atur biaya
transaksinya"). Ringkasan **Total Metode**, **Metode Aktif**, **Metode Nonaktif**; pencarian "Cari nama metode...".
**Tambah Metode** memilih jenis metode; toggle tiap baris untuk aktif/nonaktif. Bila Midtrans belum terhubung,
halaman menampilkan peringatan dan metode non-tunai tidak bisa diaktifkan; **Koneksi Midtrans** (Sandbox untuk tes, Production
untuk pembayaran asli) ada di halaman ini. Kasir memberi tanda **Mode tes** selama Sandbox dipakai.

- "Payment gateway belum terhubung": hubungkan Midtrans dulu (hanya Owner).
- "Payment gateway belum aktif": koneksi Midtrans dimatikan; aktifkan lagi.
- "Metode pembayaran ini sudah terdaftar untuk owner Anda": jenis metode itu sudah ada; cukup aktifkan barisnya.
- "Akun Anda belum terhubung ke usaha mana pun": akun ini tidak tertaut ke usaha mana pun; hubungi Owner/Tim IT.
- Menonaktifkan selalu boleh.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Tambah | `POST /api/payment-methods` | `payment-methods/service.ts` `createPaymentMethodService` |
| Daftar (+ `key_payment`, ringkasan gateway) | `GET /api/payment-methods` | `getAllPaymentMethodsService` |
| Detail | `GET /api/payment-methods/{id}` | `getPaymentMethodByIdService` |
| Aktif/nonaktif (`{"active": true}`) | `PUT /api/payment-methods/{id}` | `updatePaymentMethodService` |
| Hapus (soft delete) | `DELETE /api/payment-methods/{id}` | `deletePaymentMethodService` |

Membaca: semua akun usaha (dipakai Kasir). Mengubah: butuh menu **Metode Pembayaran**.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `key_payment_param_id` | Ya (tambah) | id `flex_params` bertipe `PAYMENT_METHODS` |
| `active` | Tidak saat tambah (default `false`); Ya saat ubah | |

`payment_gateway_id` tidak dikirim client: diisi server dengan gateway Midtrans usaha saat metode non-tunai pertama kali
diaktifkan.

## Alur

1. Usaha requester: Owner → dirinya; user lain → `header_id`, atau pemilik company tempatnya; tidak ada → 403.
2. Jenis metode harus `flex_params` `PAYMENT_METHODS`. Tunai dikenali dari `value_param` = `TUNAI` (huruf besar/kecil
   diabaikan).
3. Non-tunai dan diaktifkan: gateway Midtrans usaha harus ada dan `is_connected = true`.
4. Tolak bila usaha sudah punya baris untuk jenis itu.
5. Ubah hanya mengganti `active` (dan mengisi `payment_gateway_id` bila masih kosong).
6. Respons hanya membawa ringkasan gateway (`id`, `provider`, `is_connected`); credential tidak pernah ikut.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Jenis kosong | `Validasi gagal` + `key_payment_param_id wajib diisi` | 400 | `payment-methods/service.ts` |
| 2 | Jenis bukan `PAYMENT_METHODS` / tidak ada; baris tidak ada | `Metode pembayaran tidak ditemukan` | 404 | idem |
| 3 | Midtrans belum terhubung | `Payment gateway belum terhubung` (field `payment_gateway_id`: `Hubungkan Midtrans terlebih dahulu sebelum mengaktifkan metode pembayaran ini`) | 400 | idem |
| 4 | Midtrans nonaktif | `Payment gateway belum aktif` (field `payment_gateway_id`: `Midtrans belum aktif, aktifkan terlebih dahulu`) | 400 | idem |
| 5 | Jenis sudah ada | `Metode pembayaran ini sudah terdaftar untuk owner Anda` (field `key_payment_param_id`: `Metode pembayaran ini sudah terdaftar`) | 409 | idem |
| 6 | Ubah tanpa `active` | `Validasi gagal` + `active wajib diisi` | 400 | idem |
| 7 | User tidak ada | `User tidak ditemukan` | 404 | idem |
| 8 | User tidak terikat usaha | `Akun Anda belum terhubung ke usaha mana pun` | 403 | `access/service.ts` |
| 9 | Dipakai membayar saat nonaktif | `<metode> sedang nonaktif. Aktifkan di menu Metode Pembayaran` | 400 | `payment-methods/service.ts` |

## Respons

`Metode pembayaran berhasil dibuat` (201), `Berhasil mengambil data metode pembayaran`, `Berhasil mengambil metode
pembayaran`, `Metode pembayaran berhasil diupdate`, `Metode pembayaran berhasil dihapus`.

## Data yang dicek

`payment_methods` (`owner_id`, `key_payment_param_id`, `payment_gateway_id`, `active`), `flex_params`
(`type_param = PAYMENT_METHODS`), `payment_gateways` (`is_connected`).

```relasi
Metode Pembayaran | membuka | /data-master/metode-pembayaran
Metode Pembayaran — tombol Tambah Metode | memanggil | POST /api/payment-methods
Metode Pembayaran | memanggil | PUT /api/payment-methods/{id}
Payment gateway belum terhubung | ditolak bila | Aturan: metode non-tunai butuh Midtrans terhubung
Payment gateway belum aktif | ditolak bila | Aturan: metode non-tunai butuh Midtrans terhubung
Aturan: metode non-tunai butuh Midtrans terhubung | membutuhkan | Midtrans
Midtrans | diatur di | Metode Pembayaran
Tunai | dibedakan dengan | QRIS
QRIS | membutuhkan | Midtrans
Virtual Account | membutuhkan | Midtrans
E-Wallet | membutuhkan | Midtrans
Kasir | membutuhkan | Tunai
Kasir | membutuhkan | QRIS
```
