# Notifikasi — luma-backend-projek

## Ringkas

Kabar penting usaha di tombol lonceng, kanan atas setiap halaman. Semua jenis ada di satu tabel `notifications`, dibedakan lewat
`type`. Notifikasi hanya tampil di dalam aplikasi Luma, belum dikirim ke HP atau email. Yang juga lewat WhatsApp hanya **Hutang jatuh tempo** dan **Batas klaim promo mendekat**, untuk Owner.

## Untuk user

Angka merah di lonceng adalah jumlah yang belum dibaca. Klik lonceng untuk melihat daftarnya. Kartunya
hanya untuk dibaca; yang bisa diklik adalah tombolnya:

- **Lihat Detail**: membuka datanya langsung di menunya, misalnya transaksinya, dan cabang aktif ikut pindah. Kalau datanya sudah
  dihapus, halamannya menampilkan `Data dari notifikasi ini tidak bisa dibuka. Mungkin sudah dihapus.`
- **Tandai dibaca** untuk satu notifikasi, atau **Tandai semua dibaca** di bawah daftar.

| Notifikasi | Kapan muncul | Yang dibuka Lihat Detail |
|---|---|---|
| Pembayaran berhasil | Pembayaran lewat Midtrans (sekarang QRIS di Kasir) lunas | Transaksinya |
| Pesanan partai baru | Pembeli mengirim pesanan di toko online | Sales Order-nya |
| Sales Order lunas | Pembayaran Midtrans untuk SO diterima | Sales Order-nya |
| DP sudah masuk | DP Sales Order sudah pas, lewat transfer atau Midtrans | Sales Order-nya |
| Syarat bayar disetujui customer | Customer menekan **Saya Setuju** untuk DP atau Tempo | Sales Order-nya |
| Customer minta syarat diubah | Customer menekan **Minta Diubah**, beserta permintaannya | Sales Order-nya |
| Hutang jatuh tempo | 3 hari sebelum dan di hari jatuh tempo hutang ke supplier. Owner juga dikabari lewat WhatsApp | Hutang Piutang |
| Cek bukti transfer | Customer mengirim bukti transfer | Sales Order-nya |
| Cek foto surat jalan | Customer mengunggah foto surat jalan DO jasa angkut | Sales Order-nya |
| Pembayaran ganda | Customer membayar SO yang sudah lunas | Transaksinya |
| Pembayaran masuk, stok kurang | Pembayaran lunas, tetapi stoknya keburu terjual | Transaksinya |
| Transaksi dibatalkan | Transaksi Lunas dibatalkan, beserta siapa dan alasannya | Transaksinya |
| Uang kasir kurang / Uang kasir lebih | Uang di laci tidak cocok saat Tutup Kasir | Laporan kasirnya di Riwayat Transaksi > Tutup Kasir |
| Stok menipis | Penjualan membuat stok produk menjadi 10 atau kurang | Detail produknya |
| Stok habis | Penjualan membuat stok produk menjadi 0 | Detail produknya |
| Produk sedang disalin / Kategori sedang disalin | Salin ke Cabang baru dimulai; baris ini lalu berganti menjadi hasilnya | Produk / Kategori |
| Produk selesai disalin / Kategori selesai disalin | Salin ke Cabang selesai | Form Salin ke Cabang dengan hasil per cabang di atasnya |
| {n} produk dilewati saat disalin | Salin produk selesai, tetapi ada produk yang kategorinya belum ada di cabang tujuan | Form Salin ke Cabang dengan hasil per cabang, kategori yang belum ada, dan **Buka Kategori** |
| Produk gagal disalin / Kategori gagal disalin | Salinannya dibatalkan seluruhnya, beserta alasannya | Produk / Kategori |
| Promo berakhir besok | Sehari sebelum tanggal selesai promo | Detail promonya |
| Konten sudah tayang | Posting otomatis berhasil | Tayangnya di Jadwal Tayang |
| Konten tidak jadi tayang | Posting otomatis gagal atau dilewati, beserta alasannya | Tayangnya di Jadwal Tayang |
| Laporan Anda sedang ditinjau / sedang diproses / sudah selesai / tidak dilanjutkan | Tim Luma mengubah status laporan | Laporannya di Bantuan & Feedback |
| Uang diterima supplier | Supplier menekan **Uang Sudah Diterima**, atau 3 hari tidak menjawab (dikonfirmasi otomatis) | Purchase Order |
| Uang belum diterima supplier | Supplier menekan **Belum Diterima** di halaman bukti bayar | Purchase Order |
| Promo menunggu izinmu | Karyawan membuat promo yang ditanggung usaha sendiri | Debit & Credit Note |
| Promo disetujui supplier / Supplier minta promo diubah / Promo dihentikan supplier | Supplier menjawab lewat link promonya | Debit & Credit Note |
| Batas klaim promo mendekat | 14, 7, dan 1 hari sebelum batas klaim, selama ada yang belum diklaim. Owner juga dikabari lewat WhatsApp | Debit & Credit Note |
| Kesepakatan Harga atau Biaya disetujui supplier / Supplier minta kesepakatan diubah | Supplier menjawab lewat link kesepakatannya | Debit & Credit Note |
| Debit note disetujui supplier / Supplier minta debit note diubah | Supplier menjawab debit note | Debit & Credit Note |
| Cek penggantian debit note / Penggantian klaim belum dicek | Supplier mengirim bukti atau barang; diulang tiap hari sampai dicek | Debit & Credit Note |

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

`reference_id` menunjuk datanya sesuai jenisnya. Untuk status laporan isinya baris riwayat status, dan id laporannya ada di
`details.feedback_id`.

## Data yang dicek

`notifications`, `transactions`, `products` (`stock`), `promos` (`end_date`), `marketing_publications`, `feedback_status_histories`.

```relasi
Tombol lonceng | memanggil | GET /api/notifications
Tandai semua dibaca | memanggil | POST /api/notifications/read
Tombol lonceng | sama dengan | Notifikasi
Stok menipis | muncul saat | Penjualan membuat stok produk 10 atau kurang
Promo berakhir besok | muncul saat | Sehari sebelum tanggal selesai promo
```
