# Hubungkan Midtrans (payment gateway) — luma-backend-projek

## Ringkas

Owner menyimpan credential Midtrans (Merchant ID, Client Key, Server Key). Server Key diuji ke API Midtrans sebelum
disimpan; ketiganya disimpan **terenkripsi** (AES-256-GCM, kunci `ENCRYPTION_KEY`). Satu usaha satu credential per
provider. Koneksi ini syarat untuk mengaktifkan metode bayar non-tunai (`metode-pembayaran`).

## Untuk user

Di menu **Metode Pembayaran**, panel menghubungkan Midtrans menuntun langkah: **Login ke Midtrans** (Merchant
Administration Portal, tombol **Buka Midtrans**), **Pilih Environment** / **Pastikan Environment Production**, buka
Settings → Access Keys, **Salin credential** (Merchant ID, Client Key, Server Key) ke form Luma. **Jaga Server Key**:
credential rahasia, jangan dibagikan. Server Key ditampilkan tersamar (`••••abcd`); tombol mata menampilkan utuh.

- Hanya **Owner**: role lain mendapat "Hanya Owner yang dapat mengakses credential payment gateway".
- "Credential Midtrans tidak valid": Server Key ditolak Midtrans; salin ulang dari portal (Settings → Access Keys).
- "Credential Midtrans tidak memiliki akses" (403): environment (Sandbox/Production) atau akun Midtrans belum aktif.
  Server Key Sandbox ditolak di Production dan sebaliknya.
- "Midtrans sudah terhubung, gunakan update untuk mengubah credential": ubah credential, jangan hubungkan ulang.
- "Koneksi ke Midtrans timeout" / "Tidak dapat terhubung ke Midtrans": masalah jaringan server; coba lagi, bila
  berulang hubungi Tim IT.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Hubungkan | `POST /api/payment-gateway` | `payment-gateway/service.ts` `createPaymentGatewayService` |
| Status + credential (`?reveal=true` untuk Server Key utuh) | `GET /api/payment-gateway` | `getPaymentGatewayService` |
| Ubah credential / aktif-nonaktif (`is_connected`) | `PUT /api/payment-gateway` | `updatePaymentGatewayService` |
| Putuskan | `DELETE /api/payment-gateway` | `deletePaymentGatewayService` |

Tanpa `{id}`: credential diturunkan dari token Owner. Uji credential: `clients/midtrans.ts`
`verifyMidtransCredential` memanggil `GET {MIDTRANS_BASE_URL}/v2/luma-conn-test-<waktu>/status` dengan Basic Auth
Server Key. **404 = valid** (transaksi dummy memang tidak ada), 401 = salah, 403 = tidak punya akses. Tidak membuat
transaksi apa pun.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `merchant_id`, `client_key`, `server_key` | Ya (hubungkan) | string kosong saat ubah = tidak diubah |
| `is_connected` | Tidak (ubah) | menonaktifkan/mengaktifkan koneksi |

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field kosong | `Validasi gagal` + `Merchant ID wajib diisi` / `Client Key wajib diisi` / `Server Key wajib diisi` | 400 | `payment-gateway/service.ts` |
| 2 | Bukan Owner | `Hanya Owner yang dapat mengakses credential payment gateway` | 403 | idem |
| 3 | Sudah terhubung | `Midtrans sudah terhubung, gunakan update untuk mengubah credential` (field `merchant_id`: `Credential Midtrans sudah terdaftar untuk owner ini`) | 409 | idem |
| 4 | Belum terhubung (ubah/putuskan) | `Credential Midtrans belum terhubung` | 404 | idem |
| 5 | Server Key ditolak (401) | `Credential Midtrans tidak valid` (field `server_key`: `Server Key ditolak Midtrans, periksa kembali credential Anda`) | 400 | `clients/midtrans.ts` |
| 6 | Midtrans 403 | `Credential Midtrans tidak memiliki akses` (field `server_key`: `Server Key ditolak Midtrans (403). Pastikan environment dan akun Anda sudah aktif`) | 400 | idem |
| 7 | Status lain dari Midtrans | `Midtrans menolak permintaan verifikasi (HTTP <status>)` | 500 | idem |
| 8 | Timeout (10 detik) | `Koneksi ke Midtrans timeout, silakan coba lagi` | 500 | idem |
| 9 | Tidak ada koneksi | `Tidak dapat terhubung ke Midtrans, periksa koneksi internet server` | 500 | idem |
| 10 | `MIDTRANS_BASE_URL` kosong | `MIDTRANS_BASE_URL belum diatur di .env` | 500 | idem |
| 11 | `ENCRYPTION_KEY` kosong/salah | error server (pesan umum `Terjadi kesalahan pada server`) | 500 | `utils/encryption.ts` |

## Aturan bisnis

- Credential baru tidak disimpan bila uji gagal; Server Key baru saat ubah juga diuji dulu dan menyetel
  `is_connected = true`.
- `GET` saat belum terhubung menjawab 200 dengan `is_connected: false` dan credential `null` (bukan 404).
- Bila `ENCRYPTION_KEY` diganti, credential lama tidak bisa dibaca lagi (tampil kosong).
- `MIDTRANS_BASE_URL` menentukan Sandbox (`https://api.sandbox.midtrans.com`) atau Production (`https://api.midtrans.com`).

## Respons

`Midtrans berhasil dihubungkan` (201), `Berhasil mengambil status koneksi Midtrans`,
`Credential Midtrans berhasil diupdate`, `Koneksi Midtrans berhasil diputuskan`.

```json
{"status":"success","message":"Berhasil mengambil status koneksi Midtrans","data":{"provider":"MIDTRANS",
 "is_connected":true,"merchant_id":"G123456789","client_key":"Mid-client-xxxx","server_key":"••••9xYz"}}
```

## Data yang dicek

`payment_gateways` (`owner_id`, `provider = MIDTRANS`, `is_connected`; kolom credential terenkripsi).

```relasi
Metode Pembayaran — tombol Hubungkan Midtrans | memanggil | POST /api/payment-gateway
Midtrans | sama dengan | Payment gateway
Credential Midtrans tidak valid | ditolak bila | Aturan: Server Key harus diterima Midtrans
Credential Midtrans tidak memiliki akses | muncul saat | Environment Midtrans tidak cocok
Hanya Owner yang dapat mengakses credential payment gateway | ditolak bila | Aturan: hanya Owner yang mengatur Midtrans
luma-backend-projek | mengirim ke | Midtrans
```
