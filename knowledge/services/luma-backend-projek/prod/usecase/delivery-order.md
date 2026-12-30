# Delivery Order (DO): surat jalan dan bukti terima — luma-backend-projek

## Ringkas

**Delivery Order (DO)** mencatat satu pengiriman dari satu Sales Order yang sudah lunas, atau yang DP atau Tempo-nya sudah berjalan (`sales-order`). Satu SO boleh punya
beberapa DO kalau dikirim bertahap, dibawa tim sendiri atau lewat jasa angkut (Grab, Lalamove, dan lainnya; datanya diisi
sendiri, tanpa integrasi). DO dibuat dari SO-nya, lalu muncul di tab **DO & POD** di menu **Sales Order**, dan di sanalah barang sampai dikonfirmasi.
**POD** (bukti terima) bukan dokumen terpisah, tetapi foto surat jalan DO itu yang sudah ditandatangani. DO selesai setelah foto surat jalan yang ditandatangani customer diunggah, dan SO-nya
menjadi **Selesai** sendiri (atau **Barang Diterima** kalau belum lunas) setelah semua barangnya diterima.

## Untuk user

**Membuat DO**
1. Buka **Sales Order**, tab **Dikerjakan**, lalu buka pesanannya.
2. Tekan **Buat DO** (atau **Buat DO untuk Sisanya** kalau sebagian sudah dikirim).
3. Jumlahnya terisi sebanyak sisa yang stoknya ada, dan tidak bisa melebihi stok. Kurangi kalau dikirim bertahap; 0 berarti produk itu belum ikut. Barang yang dipesan per karton diisi karton dan satuan lepas, jadi karton boleh dikirim tidak penuh. Baris satuan lepasnya bertanda **lepas**, dan keduanya memakai satu stok.
4. Periksa **Alamat Kirim** dan **Nama Penerima** (terisi dari SO, bisa diganti). **Dikirim oleh**: **Tim Sendiri** (**Nama Pengirim** boleh kosong) atau **Jasa Angkut**.
5. Tekan **Buat dan Unduh PDF**. Cetak surat jalannya dan bawa bersama barangnya. PDF-nya bisa diunduh lagi lewat **Unduh Surat Jalan**. DO-nya langsung terbuka di tab **DO & POD**.

**Menyelesaikan DO**
1. Minta penerima menandatangani surat jalan, lalu foto.
2. Buka **Sales Order**, tab **DO & POD**, bagian **Menunggu POD**, lalu buka DO-nya. Dari pesanannya: tekan **Buka di DO & POD**.
3. Tekan **Barang Sampai, Unggah POD**, pilih fotonya, dan periksa.
4. **Semua barang diterima?** Kalau **Ya, semua**, tekan **DO Selesai**.
5. Kalau **Ada yang kurang**, isi **Diterima customer** dan **Kembali ke gudang, masih bagus** tiap produk serta alasannya. Yang kembali masuk stok lagi; yang rusak atau hilang tidak. Kekurangannya menjadi sisa kirim: tekan **Buat DO untuk Sisanya**, tanpa tagihan baru.

**Lewat jasa angkut**
1. Pesan dulu drivernya di aplikasi jasa angkut, dan sepakati dengan customer siapa yang menanggung ongkir.
2. Di **Buat DO** pilih **Jasa Angkut**, lalu isi jasa angkut, **Nama Driver**, **HP Driver**, **Plat Nomor**, dan **Ongkir ditanggung** (**Penjual** atau **Customer**). Semuanya wajib. Kalau Penjual, isi juga **Ongkir**.
3. Cetak surat jalan 2 lembar untuk dibawa driver: 1 untuk customer, 1 milik penjual. PDF dan link-nya dikirim ke WhatsApp customer kalau WhatsApp usaha terhubung; kalau tidak, tekan **Salin** dan kirim sendiri.
4. Customer menandatangani, lalu mengunggah fotonya lewat link itu. DO menjadi **Cek POD** dan penjual mendapat notifikasi.
5. Di tab **DO & POD**, penjual menekan **Cek Penerimaan**, mengisi jumlah yang diterima seperti di atas, lalu menekan **DO Selesai**; atau menolak fotonya lewat **Foto tidak jelas, minta foto baru** dengan alasan (customer diminta mengunggah foto baru).
6. Kalau customer mengirim fotonya lewat chat, penjual mengunggahnya sendiri lewat **Unggah POD dari Customer**; DO langsung selesai.
7. Kertas aslinya boleh menyusul. Tekan **Tandai Sudah Kembali** kalau sudah diterima; DO tetap selesai tanpanya.

**Aturan dokumen**
- DO yang sudah terbit tidak bisa diubah atau dihapus. Kalau ada yang salah atau drivernya ganti, batalkan dengan alasan lalu buat DO baru. DO yang batal tetap tersimpan.
- Di kartu DO tertulis siapa yang menerbitkan, menyelesaikan, atau membatalkan, beserta waktunya. Nama penerbit juga tercetak di surat jalan.
- Begitu DO selesai, customer otomatis mendapat surat jalan berstatus **DITERIMA** di WhatsApp, juga untuk DO tim sendiri. Kartu DO menampilkan **Dokumen resmi**: siapa yang sudah memegangnya. QR-nya untuk cek keaslian (`cek-dokumen`). Kalau diterima kurang, surat jalannya menulis jumlah yang benar-benar diterima, yang dikirim, dan alasannya.
- Ongkir yang ditanggung penjual masuk **Pengeluaran** satu kali saat DO selesai. Yang ditanggung customer dibayar langsung ke driver dan tidak dicatat sebagai pengeluaran. Pengeluaran ongkir itu tidak bisa dihapus.

**Daftar DO & POD**
- **Menunggu POD**: masih di jalan (**Dalam Pengiriman**) atau fotonya perlu dicek (**Cek POD**), yang paling lama di atas. Yang sudah 3 hari atau lebih bertanda **Sudah N Hari**. **Sudah POD**: **Selesai** atau **Diterima Kurang**. **Dibatalkan**: DO yang batal.
- Angka merah di tabnya = foto dari customer yang perlu dicek. Pencarian memakai nomor DO, nomor SO, atau nama customer.
- DO pengganti return juga ada di sini, bertanda **Pengganti Return**, dan bisa juga diselesaikan dari menu **Return**.
- Unduh surat jalan, unggah atau cek POD, dan batal DO tidak ada lagi di detail SO; di sana hanya ringkasannya.

**Hal lain**
- Surat jalan tidak memuat harga. Isinya nomor DO, nomor SO, nomor PO customer, alamat, produk dan jumlah, catatan penerima, dan kolom tanda tangan.
- Salah isi atau tidak jadi dikirim: **Batalkan DO** sebelum fotonya diunggah, dan tulis alasannya. Jumlahnya kembali menjadi sisa SO. **Barangnya kembali ke gudang?** Kalau **Semua kembali**, stoknya kembali penuh; kalau **Ada yang tidak** (hilang, pecah), isi yang kembali dan hanya itu yang masuk stok. Untuk produk **Dibuat saat dipesan** pilih dulu **Belum dibuat** (bahannya kembali) atau **Sudah dibuat** (bahannya tetap terpakai).
- DO yang sudah selesai tidak bisa dibatalkan, dan fotonya tidak bisa diganti.
- Customer melihat nomor DO, produk, jumlah, dan statusnya di link invoice dan di toko online. Nama, alamat, dan fotonya tidak ditampilkan di sana.
- Stok produk berkurang begitu DO terbit, dan kartunya menampilkan **Stok berkurang** dari berapa menjadi berapa. Produk **Dibuat saat dipesan** mengurangi bahannya di Inventory. DO yang terbit sebelum aturan ini ada tidak pernah mengurangi stok, jadi pembatalannya juga tidak menambah stok.
- Barang gratis bertanda **Tanpa stok** selalu bisa dikirim. Yang dari Inventory mengurangi stok bahannya, dan kembali kalau DO-nya dibatalkan.
- Stok kurang: buat dulu lewat **Produksi** (`produksi`), atau kirim bertahap sebanyak yang ada.
- Barang rusak setelah DO selesai: buat return di menu **Return** (`return-penjualan`). DO penggantinya bertanda **Barang pengganti return, tanpa tagihan** dan tidak dihitung di jumlah terkirim SO.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar **DO & POD** | `GET /api/delivery-orders` | `delivery-orders/service.ts` `getDeliveryOrdersService` |
| **Buat dan Unduh PDF** | `POST /api/sales-orders/{id}/deliveries` | `delivery-orders/service.ts` `createDeliveryOrderService` |
| **Unduh Surat Jalan** | `GET /api/sales-orders/{id}/deliveries/{deliveryId}/note` | `delivery-orders/note.ts` |
| **Barang Sampai, Unggah POD** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt` | `delivery-orders/receipt.ts` `receiveDeliveryOrderService` |
| **Batalkan DO** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/cancel` | `delivery-orders/service.ts` `cancelDeliveryOrderService` |
| **Kirim Ulang ke WhatsApp**, atau **Kirim Ulang ke Customer** kalau sudah selesai | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/note/send` | `delivery-orders/courier.ts` |
| **DO Selesai** untuk foto dari customer | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt/accept` | `delivery-orders/receipt.ts` `acceptReceiptService` |
| **Foto tidak jelas, minta foto baru** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/receipt/reject` | `delivery-orders/receipt.ts` `rejectReceiptService` |
| **Tandai Sudah Kembali** | `POST /api/sales-orders/{id}/deliveries/{deliveryId}/original` | `delivery-orders/courier.ts` |
| Customer membuka link | `GET /api/delivery-notes/{id}` (tanpa login) | `delivery-orders/public-note.ts` |
| Customer **Unggah Foto Surat Jalan** | `POST /api/delivery-notes/{id}/receipt` (tanpa login) | `delivery-orders/public-note.ts` |

Selain yang tanpa login, semuanya butuh menu `Sales Order`. Untuk langkah DO yang sudah ada, menu `Return` juga cukup. DO satu pesanan ikut di detail SO (`deliveries`).

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `items` | Ya | `item_id` (id produk di SO) dan `quantity`; bilangan bulat, minimal satu produk lebih dari 0 |
| `address` | Ya | maks. 500 karakter |
| `recipient_name` | Ya | maks. 100 karakter |
| `sender_name` | Hanya untuk jasa angkut | nama driver, atau yang membawa; maks. 100 karakter |
| `courier` | Tidak | nama jasa angkut, maks. 50 karakter; kosong = tim sendiri |
| `driver_phone` | Kalau ada `courier` | nomor HP Indonesia |
| `vehicle_no` | Kalau ada `courier` | maks. 20 karakter |
| `shipping_paid_by` | Kalau ada `courier` | `company` (penjual) atau `customer` |
| `shipping_cost` | Kalau ditanggung penjual | rupiah, bilangan bulat lebih dari 0 |
| `reason` | Ya, untuk Batalkan DO dan menolak foto | maks. 200 karakter |
| `items` saat menyelesaikan | Tidak | `item_id`, `received`, `returned`; kosong = semua diterima. `reason` wajib kalau ada yang kurang |
| `items` saat membatalkan | Tidak | `item_id`, `returned`; kosong = semua kembali ke gudang |
| `is_made` | Ya, untuk Batalkan DO yang berisi produk Dibuat saat dipesan | `true` = sudah dibuat, `false` = bahannya kembali |
| `photo` | Ya, untuk menyelesaikan | JPG, PNG, WEBP, atau PDF; maks. 10 MB |

`GET /api/delivery-orders`: `status` (`running` = menunggu POD, bawaan; `checking`; `received`; `cancelled`), `search`, `company_id`, `page`, `limit`. Karyawan hanya melihat DO cabangnya.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Semua jumlah 0 | `Isi jumlah yang dikirim minimal untuk 1 produk` | 400 |
| 2 | Melebihi sisa yang belum dikirim | `{produk} tinggal {jumlah} {satuan} yang belum dikirim`, untuk barang per karton contohnya `Rose tinggal 9 karton + 6 botol yang belum dikirim` | 409 |
| 3 | SO belum lunas, sudah selesai dikirim, atau dibatalkan | `DO hanya bisa dibuat untuk Sales Order yang sudah lunas, atau yang DP dan Tempo-nya sudah berjalan, dan belum selesai dikirim` | 409 |
| 4 | Alamat atau penerima kosong | `Alamat kirim wajib diisi`, `Nama penerima wajib diisi` | 400 |
| 5 | File foto salah | `Foto surat jalan harus berupa JPG, PNG, WEBP, atau PDF` | 400 |
| 6 | Foto lebih dari 10 MB | `Ukuran foto maksimal 10 MB` | 400 |
| 7 | DO sudah selesai atau dibatalkan | `DO ini sudah selesai`, `DO ini sudah dibatalkan` | 409 |
| 8 | DO bukan milik SO itu | `DO tidak ditemukan` | 404 |
| 9 | Data jasa angkut belum lengkap | `Nama driver wajib diisi`, `HP driver wajib diisi, mis. 081234567890`, `Plat nomor wajib diisi`, `Pilih siapa yang menanggung ongkir`, `Ongkir wajib diisi dalam rupiah` | 400 |
| 10 | Alasan kosong | `Alasan wajib diisi` | 400 |
| 11 | Foto dari customer belum dijawab | `Foto surat jalannya masih menunggu dicek` | 409 |
| 12 | Belum ada foto yang bisa dicek | `Belum ada foto surat jalan yang perlu dicek` | 409 |
| 13 | Customer mengunggah untuk DO tim sendiri | `Foto surat jalan untuk DO ini diunggah oleh penjual` | 409 |
| 14 | Link surat jalan salah | `Surat jalan tidak ditemukan` | 404 |
| 15 | Kirim ulang tanpa WhatsApp usaha | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 16 | Melebihi stok | `Stok kurang: {produk} tinggal {jumlah} {satuan}`, atau `Stok kurang: bahan {produk} cukup untuk {jumlah} {satuan}` | 409 |
| 17 | Membatalkan tanpa menjawab sudah dibuat atau belum | `Pilih dulu pesanannya sudah dibuat atau belum` | 400 |
| 18 | Jumlah diterima atau kembali terlalu besar | `Yang diterima tidak boleh lebih dari yang dikirim`, `Yang kembali tidak boleh lebih dari yang tidak diterima`, `Yang kembali tidak boleh lebih dari yang dikirim` | 400 |
| 19 | Tidak ada satu pun yang diterima | `Kalau tidak ada barang yang diterima, batalkan DO ini` | 400 |
| 20 | DP yang sisanya disepakati dibayar sebelum dikirim, belum lunas | `Sisa pembayarannya harus lunas dulu sebelum barang dikirim` | 409 |
| 21 | Customer punya tagihan lain yang lewat jatuh tempo | `DO ditahan karena {no. SO} milik customer ini sudah lewat jatuh tempo. Tagih dulu, atau minta Owner mengizinkan kirim` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `shipping` | Dalam Pengiriman | `checking` (foto dari customer), `received` (foto dari penjual), atau `cancelled` |
| `checking` | Cek POD (customer melihatnya sebagai foto yang sedang dicek) | `received` (fotonya cocok) atau `shipping` (fotonya ditolak) |
| `received` | Selesai, atau **Diterima Kurang** | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **Dikirim bertahap**: 300 dari 500 dikirim dulu, sisanya 200 dengan DO berikutnya. SO tetap di **Dikerjakan** sampai semuanya diterima.
- **Semua sudah dibuatkan DO tetapi SO masih Dikerjakan**: masih ada DO yang belum punya foto tanda tangan, atau fotonya belum dicek.
- **Diterima 55 dari 60**: 5 sisanya dikirim dengan DO berikutnya. Yang boleh di-return hanya 55 yang diterima.
- **DO hilang atau truknya kecelakaan**: **Batalkan DO**, isi yang masih kembali, lalu buat DO baru.
- **Customer tidak menerima WhatsApp**: salin link di kartu DO dan kirim sendiri.
- **Dua orang membuat DO untuk sisa yang sama**: hanya yang pertama berhasil.

```relasi
Sales Order | lalu | Delivery Order
Delivery Order | membutuhkan | Stok produk
Delivery Order | membutuhkan | foto surat jalan yang ditandatangani
Delivery Order | sama dengan | surat jalan
POD | sama dengan | foto surat jalan yang ditandatangani
Sales Order | berisi | DO & POD
Delivery Order | lalu | Pengeluaran
DO hanya bisa dibuat untuk Sales Order yang sudah lunas, atau yang DP dan Tempo-nya sudah berjalan, dan belum selesai dikirim | muncul saat | Sales Order belum lunas
```
