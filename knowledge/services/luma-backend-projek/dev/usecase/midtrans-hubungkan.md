# Hubungkan Midtrans (payment gateway) — luma-backend-projek

## Ringkas

Owner menyimpan credential Midtrans (Merchant ID, Client Key, Server Key). Server Key diuji ke API Midtrans sebelum
disimpan; ketiganya disimpan **terenkripsi** (AES-256-GCM, kunci `ENCRYPTION_KEY`). Tiap usaha bisa menyimpan dua mode:
**Sandbox** (tes, tanpa uang asli) dan **Production** (pembayaran asli), lalu memilih satu yang dipakai. Koneksi ini syarat untuk mengaktifkan metode bayar non-tunai (`metode-pembayaran`).

## Untuk user

Di menu **Metode Pembayaran**, bagian **Koneksi Midtrans** berisi kartu **Sandbox** dan **Production**. Tekan **Hubungkan**
di salah satunya; panduannya: **Login ke Midtrans** (tombol **Buka Midtrans Sandbox** / **Buka Midtrans Production**),
pastikan environment-nya sama, buka Settings → Access Keys, **Salin credential** (Merchant ID, Client Key, Server Key) ke
form Luma. **Jaga Server Key**: credential rahasia, jangan dibagikan. Server Key yang tersimpan tidak ditampilkan lagi.

**Tes pembayaran di Sandbox**
1. Hubungkan **Sandbox**. Mode pertama yang dihubungkan langsung **Dipakai**; kalau Production sudah dipakai, tekan **Pakai Mode Ini**.
2. Aktifkan QRIS, lalu jual lewat **Kasir** dengan QRIS. Kasir menampilkan **Mode tes**.
3. Di layar **Bayar via QRIS (Tes)** tekan **Salin**, lalu **Buka Simulator**, tempel di **QR Code Image Url**, tekan **Scan QR**,
   dan selesaikan pembayarannya. Jangan membayar QR tes dengan uang asli.
4. Siap menerima pembayaran asli: hubungkan **Production**, tekan **Pakai Mode Ini**, lalu **Ya, Pakai**.

Transaksi tes bertanda **Tes** di Riwayat Transaksi. Stok tidak berkurang, tidak ada notifikasi, dan tidak dihitung sebagai
penjualan. Tunai selalu transaksi asli, walaupun mode tes sedang dipakai.

- Hanya **Owner**: role lain mendapat "Hanya Owner yang dapat mengakses credential payment gateway".
- "Credential Midtrans tidak valid": Server Key ditolak Midtrans; salin ulang dari environment yang sama dengan kartunya.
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
| Pilih mode yang dipakai | `PUT /api/payment-gateway/active` | `activatePaymentGatewayService` |
| Putuskan (`?environment=`) | `DELETE /api/payment-gateway` | `deletePaymentGatewayService` |

Tanpa `{id}`: credential diturunkan dari token Owner. Uji credential: `clients/midtrans.ts`
`verifyMidtransCredential` memanggil `GET <alamat Midtrans sesuai mode>/v2/luma-conn-test-<waktu>/status` dengan Basic Auth
Server Key. **404 = valid** (transaksi dummy memang tidak ada), 401 = salah, 403 = tidak punya akses. Tidak membuat
transaksi apa pun.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `environment` | Tidak | `sandbox` atau `production`. Bawaan: `production` saat menghubungkan, mode yang dipakai saat mengubah atau memutuskan. Wajib saat memilih mode |
| `merchant_id`, `client_key`, `server_key` | Ya (hubungkan) | string kosong saat ubah = tidak diubah |
| `is_connected` | Tidak (ubah) | menonaktifkan/mengaktifkan koneksi |

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Field kosong | `Validasi gagal` + `Merchant ID wajib diisi` / `Client Key wajib diisi` / `Server Key wajib diisi` | 400 | `payment-gateway/service.ts` |
| 2 | Bukan Owner | `Hanya Owner yang dapat mengakses credential payment gateway` | 403 | idem |
| 3 | Mode itu sudah terhubung | `Midtrans sudah terhubung, gunakan update untuk mengubah credential` (field `merchant_id`: `Credential Midtrans sudah terdaftar untuk owner ini`) | 409 | idem |
| 4 | Belum terhubung (ubah/putuskan) | `Credential Midtrans belum terhubung` | 404 | idem |
| 5 | Server Key ditolak (401) | `Credential Midtrans tidak valid` (field `server_key`: `Server Key ditolak Midtrans <Sandbox/Production>. Pastikan disalin dari environment <Sandbox/Production>`) | 400 | `clients/midtrans.ts` |
| 6 | Midtrans 403 | `Credential Midtrans tidak memiliki akses` (field `server_key`: `Server Key ditolak Midtrans (403). Pastikan environment dan akun Anda sudah aktif`) | 400 | idem |
| 7 | Status lain dari Midtrans | `Midtrans menolak permintaan verifikasi (HTTP <status>)` | 500 | idem |
| 8 | Timeout (10 detik) | `Koneksi ke Midtrans timeout, silakan coba lagi` | 500 | idem |
| 9 | Tidak ada koneksi | `Tidak dapat terhubung ke Midtrans, periksa koneksi internet server` | 500 | idem |
| 10 | Mode tidak dikenal | `Validasi gagal` (field `environment`: `Mode harus sandbox atau production`) | 400 | `payment-gateway/service.ts` |
| 11 | `ENCRYPTION_KEY` kosong/salah | error server (pesan umum `Terjadi kesalahan pada server`) | 500 | `utils/encryption.ts` |

## Aturan bisnis

- Credential baru tidak disimpan bila uji gagal; Server Key baru saat ubah juga diuji dulu dan menyetel
  `is_connected = true`.
- `GET` saat belum terhubung menjawab 200 dengan `is_connected: false` dan credential `null` (bukan 404).
- Bila `ENCRYPTION_KEY` diganti, credential lama tidak bisa dibaca lagi (tampil kosong).
- Tiap mode punya credential sendiri dan alamat tetap: Sandbox `https://api.sandbox.midtrans.com`, Production `https://api.midtrans.com`.
- Mode pertama yang dihubungkan langsung dipakai (`is_active`); mode kedua hanya disimpan sampai dipilih. Paling banyak satu yang dipakai.
- Mengganti mode hanya berlaku untuk pembayaran baru. Yang masih Menunggu tetap dicek ke mode asalnya (`transactions.is_test`).

## Respons

`Midtrans berhasil dihubungkan` (201), `Berhasil mengambil status koneksi Midtrans`,
`Credential Midtrans berhasil diupdate`, `Mode Midtrans berhasil diganti`, `Koneksi Midtrans berhasil diputuskan`.

```json
{"status":"success","message":"Berhasil mengambil status koneksi Midtrans","data":{"provider":"MIDTRANS","environment":"sandbox","is_active":true,
 "is_connected":true,"merchant_id":"G123456789","client_key":"Mid-client-xxxx","server_key":"••••9xYz","gateways":[]}}
```

`gateways` berisi semua mode yang terhubung, dengan kolom yang sama.

## Data yang dicek

`payment_gateways` (`owner_id`, `provider = MIDTRANS`, `environment`, `is_active`, `is_connected`; kolom credential terenkripsi).

```relasi
Metode Pembayaran — tombol Hubungkan Midtrans | memanggil | POST /api/payment-gateway
Metode Pembayaran — tombol Pakai Mode Ini | memanggil | PUT /api/payment-gateway/active
Midtrans | sama dengan | Payment gateway
Credential Midtrans tidak valid | ditolak bila | Aturan: Server Key harus diterima Midtrans
Credential Midtrans tidak memiliki akses | muncul saat | Environment Midtrans tidak cocok
Hanya Owner yang dapat mengakses credential payment gateway | ditolak bila | Aturan: hanya Owner yang mengatur Midtrans
luma-backend-projek | mengirim ke | Midtrans
```
