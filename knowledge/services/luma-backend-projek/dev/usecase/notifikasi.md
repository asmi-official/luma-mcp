# Notifikasi — luma-backend-projek

## Ringkas

Kabar penting usaha di tombol lonceng, kanan atas setiap halaman. Semua jenis ada di satu tabel `notifications`, dibedakan lewat
`type`. Notifikasi hanya tampil di dalam aplikasi Luma, belum dikirim ke HP, WhatsApp, atau email.

## Untuk user

Angka merah di lonceng adalah jumlah yang belum dibaca. Klik lonceng untuk melihat daftarnya, klik satu notifikasi untuk
membuka menunya (cabang aktif ikut pindah), atau klik **Tandai semua dibaca**.

| Notifikasi | Kapan muncul | Menu yang dibuka |
|---|---|---|
| Pembayaran berhasil | Pembayaran lewat Midtrans (sekarang QRIS di Kasir) lunas | Riwayat Transaksi |
| Pembayaran masuk, stok kurang | Pembayaran lunas, tetapi stoknya keburu terjual | Riwayat Transaksi |
| Transaksi dibatalkan | Transaksi Lunas dibatalkan, beserta siapa dan alasannya | Riwayat Transaksi |
| Uang kasir kurang / Uang kasir lebih | Uang di laci tidak cocok saat Tutup Kasir | Riwayat Transaksi |
| Stok menipis | Penjualan membuat stok produk menjadi 10 atau kurang | Produk |
| Stok habis | Penjualan membuat stok produk menjadi 0 | Produk |
| Produk sedang disalin / Kategori sedang disalin | Salin ke Cabang baru dimulai; baris ini lalu berganti menjadi hasilnya | Produk / Kategori |
| Produk selesai disalin / Kategori selesai disalin | Salin ke Cabang selesai | Laporan per cabang |
| {n} produk dilewati saat disalin | Salin produk selesai, tetapi ada produk yang kategorinya belum ada di cabang tujuan | Laporan per cabang, dengan **Buka Kategori** |
| Produk gagal disalin / Kategori gagal disalin | Salinannya dibatalkan seluruhnya, beserta alasannya | Produk / Kategori |
| Promo berakhir besok | Sehari sebelum tanggal selesai promo | Event Promo |
| Konten sudah tayang | Posting otomatis berhasil | Jadwal Tayang |
| Konten tidak jadi tayang | Posting otomatis gagal atau dilewati, beserta alasannya | Jadwal Tayang |
| Laporan Anda sedang ditinjau / sedang diproses / sudah selesai / tidak dilanjutkan | Tim Luma mengubah status laporan | Bantuan & Feedback |

- Penjualan Tunai tidak dikabarkan, karena kasir sudah melihatnya sendiri.
- Stok menipis hanya dikabarkan sekali saat melewati 10, bukan di setiap penjualan. Mengubah stok di menu Produk tidak mengirim kabar.
- Owner melihat semua notifikasi usahanya. Karyawan hanya melihat notifikasi dari menu dan cabang yang boleh dibukanya.
  Status laporan hanya terlihat oleh yang mengirim laporan, dan kabar salin ke cabang hanya oleh yang menyalin.
- Sudah dibaca dicatat per orang. Notifikasi yang lebih dari 90 hari dihapus otomatis.

## Pemicu

- `GET /api/notifications` (login): `notifications/service.ts` `getNotificationsService`. Dipanggil aplikasi tiap 30 detik.
- `POST /api/notifications/read` (login): `readNotificationsService`.
- Pengirim: `notifications/events.ts`, dipanggil dari `transactions/service.ts`, `cashier-shifts/service.ts`, `copy-jobs/service.ts`, dan `marketing-publications/publisher.ts`.
- Worker `notifications` tiap 5 menit: promo yang berakhir besok, perubahan status laporan, dan pembersihan.

## Input

| Endpoint | Field | Wajib | Keterangan |
|---|---|---|---|
| daftar | `page`, `limit` | Tidak | terbaru lebih dulu |
| read | `ids` | Tidak | 1 sampai 100 id; tanpa `ids` berarti semua yang terlihat oleh user |

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | `ids` kosong, bukan array, atau lebih dari 100 | `Validasi gagal` (field `ids`: `ids harus berisi 1 sampai 100 notifikasi`) | 400 | `notifications/service.ts` |
| 2 | Isi `ids` bukan UUID | `Validasi gagal` (field `ids`: `Notifikasi tidak valid`) | 400 | `utils/quantity.ts` |
| 3 | Akun tidak tertaut usaha | `Akun Anda belum terhubung ke usaha mana pun` | 403 | `access/service.ts` |

## Respons

```json
{"status":"success","message":"Berhasil mengambil notifikasi","count_unread":1,"data":[{"id":"<uuid>","type":"STOCK_LOW",
 "title":"Stok menipis","message":"Es Teh tersisa 9.","menu":"Produk","reference_id":"<id produk>","company_id":"<uuid>",
 "company":{"id":"<uuid>","company_name":"Pusat"},"is_read":false,"details":null,"created_at":"2026-12-24T08:00:00.000Z"}],
 "meta":{"page":1,"limit":20,"total":1,"total_pages":1}}
```

## Data yang dicek

`notifications`, `transactions`, `products` (`stock`), `promos` (`end_date`), `marketing_publications`, `feedback_status_histories`.

```relasi
Tombol lonceng | memanggil | GET /api/notifications
Tandai semua dibaca | memanggil | POST /api/notifications/read
Tombol lonceng | sama dengan | Notifikasi
Stok menipis | muncul saat | Penjualan membuat stok produk 10 atau kurang
Promo berakhir besok | muncul saat | Sehari sebelum tanggal selesai promo
```
