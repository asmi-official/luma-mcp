# Dokumen resmi dan cek keaslian — luma-backend-projek

## Ringkas

Invoice Sales Order, surat jalan, Purchase Order, return, Surat Promo, surat kesepakatan harga dan biaya, dan debit note punya bentuk yang sama: status, kedua pihak, dan **QR**. Kedua pihak memegang dokumen yang sama,
dan siapa pun yang memindai QR-nya melihat isi asli yang tersimpan di Luma. PDF yang isinya diubah jadi ketahuan.

## Untuk user

**Mengecek dokumen**
1. Pindai QR di dokumen dengan kamera HP. Tidak perlu akun Luma.
2. Baca statusnya, misalnya **Invoice ini tercatat lunas** atau **Surat jalan ini sudah dibatalkan**.
3. Cocokkan barang, jumlah, dan harganya dengan PDF yang dipegang. Kalau berbeda, PDF itu sudah diubah dan tidak berlaku.

**Siapa yang memegang dokumen**
- Buka pesanan di **Sales Order**, lalu lihat **Dokumen resmi**. Di sana terlihat dokumennya sudah terkirim ke WhatsApp customer atau belum.
- **Unduh Invoice** dan **Unduh Surat Jalan** untuk menyimpan PDF-nya, **Kirim Ulang** untuk mengirimnya lagi.
- Customer mengunduhnya sendiri dari link tagihan dan link surat jalan. Link-nya tetap bisa dibuka setelah selesai.
- Untuk **Purchase Order**, supplier mendapat PDF berstatus **RESMI** sesudah menekan **Saya Setuju**, dan pembeli mengunduhnya dari detail PO.
- Begitu barang diterima, customer otomatis mendapat surat jalan berstatus **DITERIMA** di WhatsApp, juga untuk DO tim sendiri.

**Hal lain**
- Status di halaman cek bisa lebih baru daripada PDF. Contohnya, PDF **BELUM DIBAYAR** yang dikirim kemarin terlihat lunas setelah dibayar.
- Halaman cek tidak menampilkan nomor WhatsApp dan alamat. Surat jalan tidak menampilkan harga, dan rekening di PO dan return hanya terlihat 4 angka terakhirnya.
- Invoice tidak mencantumkan nomor rekening, hanya link tagihan resminya, supaya nomor rekening tidak bisa diganti orang di PDF.
- Dokumen yang dikirim sebelum fitur ini ada tidak punya QR. Unduh atau kirim ulang untuk mendapat yang baru.
- Surat jalan yang diterima kurang menampilkan jumlah yang benar-benar diterima beserta alasannya. Invoice yang baru ditransfer sebagian berstatus **DIBAYAR SEBAGIAN** dengan sisa tagihannya.
- Struk Kasir tidak memakai QR.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Memindai QR | `GET /api/document-checks/{kind}/{code}` (tanpa login) | `document-checks/service.ts` |
| **Unduh Invoice** (penjual) | `GET /api/sales-orders/{id}/invoice` | `sales-orders/service.ts` |
| **Unduh Invoice** (customer, tanpa login) | `GET /api/sales-invoices/{id}/pdf` | `sales-orders/public-invoice.ts` |
| **Unduh Surat Jalan** (customer, tanpa login) | `GET /api/delivery-notes/{id}/pdf` | `delivery-orders/public-note.ts` |

`kind`: `so` (invoice), `do` (surat jalan), `po` (Purchase Order), `bb` (bukti pembayaran PO, sesudah uangnya dipastikan diterima), `rt` (return, hanya yang sudah pernah disetujui), `pr` (Surat Promo), `ks` (kesepakatan harga atau biaya), atau `dn` (debit note). `code` hanya untuk mengecek, berbeda dari id di link tagihan, surat jalan, dan halaman persetujuan.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Kode tidak dikenal, atau pesanannya belum pernah diterima penjual | `Dokumen ini tidak tercatat di Luma` | 404 |
| 2 | Mengunduh invoice pesanan yang belum diterima, ditolak, atau dibatalkan | `Pesanan ini {status}, jadi tidak punya invoice` | 409 |

## Kasus

- **Dokumen tidak ditemukan saat QR dipindai**: dokumennya tidak dibuat dari Luma, atau QR-nya diganti. Tanyakan ke pihak yang memberikannya.
- **Isi PDF berbeda dengan halaman cek**: yang berlaku adalah isi di halaman cek.
- **Customer belum memegang dokumennya**: hubungkan WhatsApp usaha lalu **Kirim Ulang**, atau salin link-nya.

```relasi
Cek keaslian dokumen | sama dengan | cek QR dokumen
Sales Order | lalu | Cek keaslian dokumen
Delivery Order | lalu | Cek keaslian dokumen
Dokumen ini tidak tercatat di Luma | muncul saat | QR dokumen tidak dikenal
```
