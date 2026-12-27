# Struk WhatsApp otomatis (invoice) — luma-backend-projek

## Ringkas

Owner menghubungkan nomor WhatsApp-nya **satu kali** dengan kode, tanpa scan QR. Sesudah itu setiap pesanan dari menu QR yang
lunas langsung dikirimi struk PDF dan link buktinya dari nomor itu. Transaksi di
Kasir tidak dikirimi otomatis: kasir mengetik nomor pembelinya lalu klik **Kirim**.

## Untuk user

**Menghubungkan (hanya Owner)**
1. Buka **Data Master → Metode Pembayaran**, bagian **Struk WhatsApp Otomatis**, klik **Hubungkan**. Nomornya diambil dari **Profil**.
2. Di WhatsApp nomor itu buka **Perangkat Tertaut** (titik tiga di Android, Pengaturan di iPhone), **Tautkan Perangkat**, lalu pilih
   tautkan dengan nomor telepon.
3. Ketik kode dari Luma. Layar berubah sendiri menjadi **WhatsApp sudah terhubung**.

**Mengganti nomor**: klik **Putuskan**, ubah nomor HP di **Profil**, lalu hubungkan lagi.

**Hal yang perlu diketahui**
- Pengirimannya memakai layanan tidak resmi, jadi WhatsApp bisa membatasi atau memblokir nomornya.
- Chat nomor yang terhubung ikut tersinkron ke server Luma, tetapi hanya dipakai untuk mengirim struk.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Lihat status | `GET /api/whatsapp` | `whatsapp/service.ts` `getWhatsappService` |
| Hubungkan, Minta Kode Baru | `POST /api/whatsapp/link` | `linkWhatsappService` |
| Putuskan | `DELETE /api/whatsapp` | `unlinkWhatsappService` |
| Pesanan lunas | otomatis | `sendPaidInvoice` |
| Kirim struk dari Kasir atau Riwayat Transaksi | `POST /api/transactions/:id/receipt` `{ phone }` | `sendCashierReceipt` |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Bukan Owner | `Hanya Owner yang dapat mengatur WhatsApp usaha` | 403 |
| 2 | Nomor HP di Profil bukan nomor Indonesia | `Nomor HP di Profil wajib diisi, mis. 081234567890` | 400 |
| 3 | Sudah terhubung | `WhatsApp usaha sudah terhubung` | 409 |
| 4 | Lebih dari 3 kode per menit | `Terlalu sering meminta kode. Coba lagi dalam %s detik.` | 429 |
| 5 | Memutuskan yang belum terhubung | `WhatsApp usaha belum terhubung` | 404 |
| 6 | Layanan pengirim mati | `Layanan WhatsApp Luma sedang tidak bisa dihubungi. Coba lagi nanti` | 503 |
| 7 | WhatsApp tidak menjawab | `WhatsApp tidak merespons. Coba lagi sebentar lagi` | 502 |
| 8 | Struk Kasir: WhatsApp usaha belum terhubung | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 9 | Struk Kasir: transaksi belum lunas atau dibatalkan | `Struk hanya untuk transaksi lunas` | 409 |
| 10 | Struk Kasir: nomor salah | `Nomor WhatsApp wajib diisi, mis. 081234567890` | 400 |
| 11 | Struk Kasir: lebih dari 20 per menit | `Terlalu banyak struk dikirim. Coba lagi dalam %s detik.` | 429 |

## Aturan bisnis

- Satu Owner satu nomor pengirim, dipakai semua cabangnya.
- Struknya satu halaman PDF (`transactions/receipt.ts`): cabang, No. Pesanan, No. Invoice, waktu bayar, metode, item, promo, pajak, total.
- Struk Kasir memuat nama kasir, uang diterima, dan kembalian, tanpa No. Pesanan. Nomor pembelinya tidak disimpan.
- Satu pesanan dikirimi satu kali. Pembayaran tes (Midtrans Sandbox) juga dikirimi.
- Gagal mengirim tidak membatalkan pesanan. Hasilnya di `transactions.invoice_sent_at` dan `invoice_error`, dan terlihat di
  detail **Riwayat Transaksi**.

## Kasus

- **Struk otomatis gagal terkirim: WhatsApp usaha terputus. Hubungkan lagi nomornya**: Luma dikeluarkan dari Perangkat Tertaut. Hubungkan lagi,
  lalu kirim yang tertinggal dengan **Kirim ke WA**.
- **Belum terhubung**: tidak ada yang dikirim dan tidak dianggap gagal.
