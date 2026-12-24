# Transaksi: Kasir dan Riwayat Transaksi — Luma CRM

## Kasir (`/kasir`)

"Katalog produk untuk transaksi hari ini". Pilih cabang di sidebar dulu, karena produk dan stoknya per cabang.

**Cara menjual**
1. Cari produk ("Cari Produk...") atau saring kategori, lalu ketuk produknya. Harga promo dipakai otomatis; "Stok habis" tidak
   bisa dipilih.
2. Atur jumlah di **Pesanan Baru**. Terlihat Subtotal, **Hemat dari promo**, **PPN 10%**, dan Total. Di HP buka lewat
   **Lihat Pesanan**.
3. Pilih **Metode Pembayaran**: **Tunai** atau **QRIS** (yang nonaktif tidak bisa dipilih).
4. QRIS: pelanggan memindai QR di layar **Bayar via QRIS**. Layar berubah sendiri saat uangnya masuk.
   Selama Midtrans Sandbox dipakai, Kasir menampilkan **Mode tes** dan judulnya **Bayar via QRIS (Tes)**: tekan **Salin**, **Buka
   Simulator**, tempel di QR Code Image Url, lalu Scan QR.
5. **Pembayaran Berhasil**: **Cetak Struk** bila perlu.

| Tombol | API |
|---|---|
| Bayar | `POST /api/transactions` |
| (otomatis menunggu QRIS) | `POST /api/transactions/{id}/check-payment` |
| Batalkan QRIS | `POST /api/transactions/{id}/cancel-payment` |

## Riwayat Transaksi (`/riwayat-transaksi`)

"Lihat semua transaksi penjualan dari kasir di setiap cabang, lengkap dengan item dan metode pembayarannya." Ringkasan **Total
Penjualan**, **Transaksi Tercatat**, **Rata-rata Transaksi**. Pencarian "Cari nomor transaksi, produk, atau kasir..."; saring
periode (Hari Ini, 7 Hari Terakhir, Bulan Ini, Bulan Lalu, 90 Hari Terakhir, Semua periode), status, metode, dan cabang.

Tanda **Tes**: dibayar lewat Midtrans Sandbox, tidak dihitung di ringkasan.

**Detail Transaksi**: item pesanan, total, dan **Bukti Pembayaran Midtrans** (ID transaksi, dibayar lewat, waktu lunas). Tombol
**Cek Pembayaran** untuk yang masih Menunggu dan **Cetak Struk**.

| Tombol | API |
|---|---|
| Daftar | `GET /api/transactions` |
| Detail | `GET /api/transactions/{id}` |
| **Cek Pembayaran** | `POST /api/transactions/{id}/check-payment` |

Detail aturan: `luma-backend-projek/usecase/transaksi-kasir`.

```relasi
Kasir | memanggil | POST /api/transactions
Riwayat Transaksi | memanggil | GET /api/transactions
Riwayat Transaksi — tombol Cek Pembayaran | memanggil | POST /api/transactions/{id}/check-payment
```
