# Sales Order: pesanan partai dari masuk sampai dikirim — luma-backend-projek

## Ringkas

Menu **Sales Order** berisi pesanan partai dari toko online (`toko-online`) dan yang dibuat admin. Cara bayarnya **Lunas**,
**DP**, atau **Tempo**, dipilih penjual di setiap pesanan. Barangnya lalu dikerjakan dan dikirim, dan yang belum dibayar tercatat di **Hutang Piutang** (`hutang-piutang`). SO terpisah dari **Order Customer**, yang hanya untuk menu QR.

## Untuk user

| Tab | Isi | Yang dilakukan |
|---|---|---|
| **Baru** | Pesanan toko online yang belum dijawab. Kalau memakai promo, detailnya menampilkan potongan dan siapa yang menanggungnya | **Terima Pesanan** atau **Tolak** dengan alasan |
| **Belum Dibayar** | Sudah diterima, menunggu persetujuan customer, DP, atau pembayaran penuh | Menunggu, atau mengecek bukti transfer. Angka merah = bukti yang perlu dicek |
| **Dikerjakan** | Sudah lunas, DP-nya sudah masuk, atau Tempo-nya disetujui; yang harus siap duluan di atas | **Buat DO** untuk mengirim barangnya (`delivery-order`) |
| **DO & POD** | Semua DO dari semua pesanan | Konfirmasi barang sampai dengan mengunggah atau mengecek POD (`delivery-order`). Angka merah = foto yang perlu dicek |
| **History** | Semua barangnya sudah diterima, ditolak, atau dibatalkan | |

**Status mengikuti barangnya** (di tab **Dikerjakan**, dan sama di halaman **Pesanan** customer)
- Belum ada yang dikirim: **Lunas, Dikerjakan**, **DP Dibayar, Dikerjakan**, atau **Dikerjakan**.
- Sebagian sudah dibuatkan DO: **Dikirim Sebagian**, dengan jumlahnya, misalnya "Dikirim 300 dari 500 pcs".
- Semua sudah dibuatkan DO tetapi POD-nya belum lengkap: **Dalam Pengiriman**. Tanda **Cek POD** = foto dari customer perlu dicek.
- Semua sudah diterima: **Selesai**, atau **Barang Diterima** kalau belum lunas.
- Diterima kurang: kembali ke **Dikirim Sebagian** sampai sisanya dikirim. Kalau sisanya sedang di-return: **Menunggu Return**.
- DO yang batal dan DO pengganti return tidak dihitung. Status ini dihitung dari DO-nya, tidak diisi sendiri.

**Cara bayar**

| Pilihan | Dibayar | DO bisa dibuat |
|---|---|---|
| **Lunas** | Semua sebelum dikerjakan | Setelah uangnya pas |
| **DP**, sisanya **Sebelum dikirim** | DP sebelum dikerjakan, sisanya sebelum DO | Setelah semuanya dibayar |
| **DP**, sisanya **Setelah diterima** | DP sebelum dikerjakan, sisanya paling lambat di jatuh tempo | Setelah DP-nya pas |
| **Tempo** | Semua paling lambat di jatuh tempo | Setelah customer menekan **Saya Setuju** |

- Dipilih di **Buat SO** atau **Terima Pesanan**. Untuk DP: persen atau nominalnya, kapan sisanya dibayar, dan **Kalau customer batal** (**DP kembali** atau **DP hangus**). Untuk barang yang dikirim sebelum lunas: **Jatuh tempo** dalam hari (1 sampai 365).
- Jatuh tempo dihitung dari hari **semua** barang diterima, bukan dari tanggal pesan. Sebelum itu belum ada tanggalnya.
- Barang yang dikirim sebelum lunas memakai **batas hutang** customer. Tanpa batas, atau kalau melebihinya, hanya bisa **Lunas** atau DP yang sisanya **Sebelum dikirim**. Owner bisa langsung menekan **Beri Batas Hutang** atau **Ubah Batas Hutang**.
- DP dan Tempo harus disetujui customer dulu: buka link di WhatsApp, isi nama, lalu **Saya Setuju** (atau **Saya Setuju, Bayar DP**). **Minta Diubah** mengirim permintaannya ke penjual, statusnya **Customer Minta Diubah**.
- **Ubah Cara Bayar** bisa selama belum ada uang yang masuk. Customer harus menyetujuinya lagi.
- **DO Ditahan**: customer itu punya tagihan lain yang lewat jatuh tempo. Terbuka sendiri setelah lunas, atau Owner menekan **Izinkan Kirim** dengan alasan.
- Penjualan baru dihitung saat **lunas**, penuh di tanggal itu. DP yang sudah masuk belum menjadi penjualan.

**Membayar (customer)**
- Setelah diterima, invoice PDF berisi link bayar dikirim ke WhatsApp customer. Link-nya bisa dibuka tanpa akun.
- Lewat **Midtrans** (QRIS, Virtual Account, atau E-Wallet yang aktif dan cukup batasnya): tercatat dengan sendirinya. Nomor VA berlaku 24 jam. Yang ditagih DP-nya dulu, lalu sisanya; sisanya boleh dilunasi lebih cepat.
- Lewat **Transfer Bank** ke rekening cabang: customer mengunggah foto atau PDF bukti di link yang sama, lalu statusnya **Menunggu Dicek**.
- Begitu lunas, invoice lunas dikirim ke WhatsApp customer.
- Invoice bisa diunduh customer dari link yang sama, dan penjual dari **Unduh Invoice** di detail pesanan. QR-nya untuk cek keaslian (`cek-dokumen`).

**Mengecek bukti transfer**
1. Buka pesanan berstatus **Menunggu Dicek** dan lihat buktinya.
2. Isi **Uang yang masuk di rekening** (terisi sebesar yang sedang ditagih: DP, sisanya, atau semuanya). Cocokkan dengan rekening, bukan hanya dengan fotonya.
3. Pas: **Sudah Lunas**, atau **DP Sesuai** untuk DP.
4. Kurang: **Tagih Sisanya**. Uangnya tercatat dan customer dikabari sisanya lewat WhatsApp, tetapi pesanan belum bisa dikerjakan. Sisanya boleh dibayar dengan transfer atau Midtrans.
5. Lebih dari DP: kelebihannya mengurangi sisa tagihan. Lebih dari seluruh tagihan: **Sudah Lunas**, dan kelebihannya bukan penjualan; kembalikan sendiri, lalu unggah buktinya di **Kelebihan transfer** dan tekan **Simpan, Sudah Dikembalikan**. Pengiriman tidak perlu menunggunya.
6. Uangnya tidak ada: **Bukti Tidak Sah** dengan alasan. Customer dikabari dan bisa mengirim bukti baru.

Tidak ada tombol untuk menandai lunas tanpa bukti.

**Membuat SO untuk customer**
1. **Buat SO**, lalu isi nama customer, nomor WhatsApp, cabang, produk, jumlahnya, dan **Cara Bayar**. Alamat, nomor PO, dan catatan boleh kosong.
   Produk yang dijual per karton punya isian **Karton** dan satuan lepas sendiri, dan menjadi dua baris di SO karena harganya berbeda.
   Promo yang cocok muncul di **Promo yang cocok** (`promo-supplier`). Potongannya tertulis di invoice, dan barang gratis menjadi baris seharga Rp 0 yang ikut dikirim. Barang gratis yang bukan produk bertanda **Tanpa stok**, atau memakai stok Inventory.
   Bonus atau potongan dari supplier yang disimpan untuk nomor WhatsApp itu muncul di **Disimpan untuk customer ini**, sudah tercentang (juga di **Terima Pesanan**). Hilangkan centangnya kalau mau dipakai di SO lain. Dibagikan dari `purchase-order`; potongannya tertulis sebagai **Potongan** di invoice, dan asal PO-nya hanya terlihat penjual.
   Saldo credit note customer itu di cabang yang sama muncul sebagai **Saldo customer**, juga tercentang, dan dipotong sesudah promo dan diskon (`credit-note`). Kalau saldo menutup semuanya, SO langsung lunas Rp 0.
2. **Kirim Invoice**. SO langsung masuk **Belum Dibayar**, dan customer tidak perlu punya akun.

**Hal lain**
- **Harus siap** = tanggal pesanan mulai bisa dikerjakan (lunas, DP masuk, atau Tempo disetujui) ditambah lama pengerjaan produk yang paling lama. Kosong kalau ada produk tanpa lama pengerjaan.
- **Batalkan Pesanan** hanya untuk yang belum lunas dan belum ada barang yang dikirim. Kalau uangnya sudah masuk sebagian, bukti uang kembali wajib diunggah; bukti transfer yang menunggu dicek dijawab dulu. Untuk DP dan Tempo yang uangnya sudah masuk, pilih **Siapa yang membatalkan**: DP hangus hanya kalau customer yang batal dan invoice-nya menulis **DP hangus**. Kalau penjual yang batal, DP selalu kembali penuh. Yang sudah lunas atau sebagian terkirim diurus lewat **Return** (`return-penjualan`).
- SO yang lunas tercatat di **Riwayat Transaksi** sebagai satu transaksi penuh dengan asal **Sales Order**. Totalnya belum termasuk pajak.
- Rekening diisi di **Cabang** (`cabang-kelola`), khusus cabang **Supply Chain** atau **Keduanya**.
- Invoice baru terkirim kalau WhatsApp usaha terhubung (`whatsapp-invoice`). Kalau belum, salin link bayarnya dari detail pesanan.
- Karyawan melihat menu ini setelah Owner menyalakannya di **Role Pengguna**, dan hanya SO cabang yang boleh ia kelola.
- SO boleh dipesan dan dibayar walau stoknya belum ada. Stok baru diperiksa dan berkurang saat **Buat DO** (`delivery-order`).
- SO yang dikerjakan tidak menahan stok, jadi Kasir tetap bisa menjualnya. Tanda **Stok Kurang** muncul di daftar SO kalau stoknya tidak cukup untuk semua SO yang dikerjakan dan belum dikirim. Detailnya menulis kurang berapa, berapa yang sedang diproduksi, dan tombol **Buat Produksi** (`produksi`).
- Produk **Nonaktif** tidak bisa dipilih di **Buat SO** dan tidak tampil di toko online. SO yang sudah masuk sebelumnya tetap bisa diproduksi dan dikirim.
- SO yang dibayar lewat Midtrans Sandbox adalah tes: DO-nya tidak mengurangi stok dan ongkirnya tidak masuk **Pengeluaran**.
- Belum ada: cicilan. Pilihannya hanya Lunas, DP (sekali, lalu sisanya), dan Tempo.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar, detail | `GET /api/sales-orders`, `GET /api/sales-orders/{id}` | `sales-orders/service.ts` |
| **Buat SO** | `POST /api/sales-orders` | `sales-orders/create.ts` |
| **Terima Pesanan** | `POST /api/sales-orders/{id}/confirm` | `sales-orders/service.ts` |
| **Ubah Cara Bayar** | `PUT /api/sales-orders/{id}/payment-terms` | `sales-orders/terms.ts` |
| **Izinkan Kirim** (hanya Owner) | `POST /api/sales-orders/{id}/allow-shipping` | `sales-orders/owner-actions.ts` |
| **Tolak** | `POST /api/sales-orders/{id}/reject` | `sales-orders/service.ts` |
| **Sudah Lunas**, **DP Sesuai**, **Tagih Sisanya** | `POST /api/sales-orders/{id}/transfer/accept` | `sales-orders/transfer.ts` |
| **Bukti Tidak Sah** | `POST /api/sales-orders/{id}/transfer/reject` | `sales-orders/transfer.ts` |
| **Simpan, Sudah Dikembalikan** | `POST /api/sales-orders/{id}/transfer/refund` | `sales-orders/refund.ts` |
| **Batalkan Pesanan** | `POST /api/sales-orders/{id}/cancel` | `sales-orders/cancel.ts` |
| **Buat DO** dan bukti terima | `/api/sales-orders/{id}/deliveries` | `delivery-order` |
| **Kirim Ulang** invoice | `POST /api/sales-orders/{id}/invoice` | `sales-orders/service.ts` |
| **Unduh Invoice** | `GET /api/sales-orders/{id}/invoice` | `sales-orders/service.ts` |
| Tagihan customer, tanpa login | `GET /api/sales-invoices/{id}` | `sales-orders/public-invoice.ts` |
| **Saya Setuju** atas cara bayarnya, tanpa login | `POST /api/sales-invoices/{id}/approve` | `sales-orders/terms.ts` |
| **Minta Diubah**, tanpa login | `POST /api/sales-invoices/{id}/change-request` | `sales-orders/terms.ts` |
| Bayar lewat Midtrans, tanpa login | `POST /api/sales-invoices/{id}/pay` | `sales-orders/public-invoice.ts` |
| Kirim bukti transfer, tanpa login | `POST /api/sales-invoices/{id}/transfer-proof` | `sales-orders/public-invoice.ts` |

`/api/sales-orders` butuh menu `Sales Order`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `status` | Tidak | `waiting`, `confirmed`, `checking`, `paid`, `sent`, `rejected`, `cancelled`, atau `history` |
| `company_id`, `search` | Tidak | cabang; nomor SO, nama pembeli, atau nomor PO |
| `reason` | Ya, untuk `reject`, `cancel`, dan `transfer/reject` | maks. 200 karakter |
| `customer_name`, `customer_phone`, `company_id`, `items` | Ya, untuk Buat SO | jumlah minimal sesuai **Minimal order** produknya |
| `amount` | Tidak, untuk `transfer/accept` | uang yang masuk, rupiah bulat; bawaannya yang sedang ditagih |
| `payment_term` | Tidak, untuk Buat SO, `confirm`, dan `payment-terms` | `full` (Lunas, bawaan), `deposit` (DP), `tempo` |
| `deposit_amount`, `deposit_refundable`, `balance_due` | Ya, untuk `deposit` | rupiah, lebih kecil dari total; DP kembali atau hangus; sisanya `before_shipping` atau `after_delivery` |
| `tempo_days` | Ya, untuk `tempo` dan `after_delivery` | 1 sampai 365 |
| `trade_promo_id`, `over_limit` | Tidak, untuk Buat SO | promo yang dipakai; aturannya di `promo-supplier` |
| `cancelled_by` | Ya, membatalkan DP atau Tempo yang uangnya sudah masuk | `customer` atau `seller` |
| `name`, `terms_key`, `change` | Ya, jawaban customer | nama; `terms_key` dari halaman tagihan; `change` hanya untuk **Minta Diubah** |
| `proof` | Ya, untuk bukti transfer, uang kembali, dan membatalkan SO yang sudah ditransfer sebagian | JPG, PNG, WEBP, atau PDF; maks. 5 MB |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | SO tidak ada, atau milik usaha atau cabang lain | `Pesanan tidak ditemukan` | 404 |
| 2 | Langkahnya sudah lewat | `Pesanan ini sudah lunas`, `Pesanan ini sudah dikirim`, `Pesanan ini sudah ditolak`, `Pesanan ini sudah dibatalkan`, atau `Pesanan ini sudah diterima dan menunggu pembayaran` | 409 |
| 3 | Menjawab bukti transfer tanpa bukti yang menunggu | `Tidak ada bukti transfer yang perlu dicek` | 409 |
| 4 | Buat SO untuk cabang Layanan & Penjualan | `Cabang ini belum menerima Sales Order. Ubah Jenis Usaha-nya di menu Cabang.` | 409 |
| 5 | Jumlah di bawah minimal order | `Jumlahnya kurang dari minimal order: {produk} minimal {jumlah} {satuan}` | 409 |
| 6 | Link tagihan salah | `Tagihan tidak ditemukan` | 404 |
| 7 | Membayar padahal bukti sebelumnya belum dijawab | `Bukti transfer Anda masih dicek penjual` | 409 |
| 8 | Membayar pesanan yang tidak menunggu pembayaran | `Pesanan ini tidak menunggu pembayaran. Muat ulang halamannya.` | 409 |
| 9 | File bukti salah | `Bukti transfer harus berupa JPG, PNG, WEBP, atau PDF` | 400 |
| 10 | Cabang tanpa rekening | `Penjual ini tidak menerima transfer bank. Pilih cara bayar lain.` | 409 |
| 11 | Lebih dari 5 percobaan bayar per menit | `Terlalu sering mencoba. Coba lagi dalam {n} detik.` | 429 |
| 12 | Kirim Ulang saat WhatsApp usaha belum terhubung | `WhatsApp usaha belum terhubung. Owner bisa menghubungkannya di Metode Pembayaran` | 409 |
| 13 | Uang yang masuk kosong atau bukan rupiah bulat | `Uang yang masuk wajib diisi dalam rupiah` | 400 |
| 14 | Barang dikirim sebelum lunas, customer tanpa batas hutang | `Customer ini belum boleh berhutang. Owner bisa memberi batas hutang di menu Hutang Piutang` | 409 |
| 15 | Membatalkan selagi ada bukti yang belum dijawab | `Ada bukti transfer yang belum dicek. Cek dulu uangnya, lalu batalkan` | 409 |
| 16 | Mengembalikan kelebihan yang tidak ada, atau dua kali | `Tidak ada kelebihan transfer yang perlu dikembalikan`, `Kelebihan transfernya sudah dikembalikan` | 409 |
| 17 | Melebihi batas hutang | `Melebihi batas hutang customer ini. Hutang pesanan ini Rp{jumlah}, sisa batasnya Rp{jumlah}` | 409 |
| 18 | DP kosong, atau sama dengan totalnya | `Nominal DP wajib diisi dalam rupiah`, `DP harus lebih kecil dari totalnya. Kalau dibayar semua di muka, pilih Lunas` | 400 |
| 19 | Jatuh tempo di luar batas | `Jatuh tempo harus 1 sampai 365 hari` | 400 |
| 20 | Pilihan DP belum lengkap | `Pilih kapan sisanya dibayar`, `Pilih DP kembali atau hangus kalau customer batal` | 400 |
| 21 | Mengubah cara bayar sesudah ada uang masuk | `Sudah ada uang yang masuk, jadi cara bayarnya tidak bisa diubah` | 409 |
| 22 | Customer membayar sebelum setuju | `Setujui dulu cara bayarnya, lalu bayar` | 409 |
| 23 | Customer menyetujui syarat yang baru diganti | `Syaratnya baru saja diubah penjual. Muat ulang halamannya lalu cek lagi` | 409 |
| 24 | Membatalkan DP tanpa memilih siapa yang batal | `Pilih siapa yang membatalkan` | 400 |
| 25 | Membatalkan padahal sudah ada barang yang dikirim | `Barangnya sudah ada yang dikirim. Batalkan sisanya lewat menu Return` | 409 |
| 26 | Izinkan Kirim padahal tidak ditahan | `DO untuk pesanan ini tidak sedang ditahan` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `waiting` | Menunggu | `confirmed` atau `rejected` |
| `confirmed` | Belum Dibayar, **Menunggu Disetujui**, **Customer Minta Diubah**, **Menunggu DP**, **Kurang Rp...** kalau uangnya kurang, atau Menunggu Dicek kalau bukti transfernya belum dijawab | `paid` atau `cancelled` |
| `paid` | Lunas, Dikerjakan; **DP Dibayar, Dikerjakan** atau **Dikerjakan** (Tempo) kalau belum lunas. Setelah ada DO: **Dikirim Sebagian**, **Dalam Pengiriman**, atau **Menunggu Return** (dihitung dari DO, tidak disimpan). Tanda **DO Ditahan** kalau ada tagihan telat | `sent` sendiri setelah semua barangnya ada di DO yang selesai (yang dikembalikan lewat Return tidak dihitung), atau `cancelled` setelah semuanya dikembalikan lewat Return (`return-penjualan`). Di antaranya tampil **Menunggu Uang Kembali** |
| `sent` | **Selesai**; **Barang Diterima** beserta **Sisa Rp...** atau **Telat Rp...** kalau belum lunas; **Tidak Tertagih** kalau ditutup Owner | — (barang rusak lewat Return) |
| `rejected` | Ditolak | — |
| `cancelled` | Dibatalkan | — |

## Kasus

- **Pesanan yang dikerjakan tidak bisa dipenuhi**: buka detailnya, tekan **Tidak Bisa Dipenuhi, Kembalikan Uang** atau **Tidak Bisa Dipenuhi, Buat Return** (butuh menu `Return`), lalu isi jumlahnya. Aturannya di `return-penjualan`.
- **Customer tidak menerima invoice**: hubungkan WhatsApp usaha, lalu **Kirim Ulang**, atau salin link bayarnya.
- **QRIS atau e-wallet tidak muncul di tagihan**: totalnya di atas batas metode itu (QRIS Rp10 juta). Pakai Virtual Account atau transfer.
- **Transfer Bank tidak muncul di tagihan**: rekening cabangnya belum diisi di menu **Cabang**.
- **Customer mengganti cara bayar**: pembayaran Midtrans sebelumnya ditutup. Kalau ternyata sudah dibayar, pesanannya tetap lunas.
- **Notifikasi Pembayaran ganda**: customer membayar SO yang sudah lunas. Kembalikan uangnya lewat **Riwayat Transaksi**.
- **Tidak ada tombol untuk menyelesaikan SO**: SO selesai lewat DO, setelah POD semua barangnya diunggah di tab **DO & POD**.
- **Pesanan berstatus Kurang Rp...**: tunggu customer mentransfer sisanya, atau batalkan dan kembalikan uangnya.
- **DO tidak bisa dibuat untuk pesanan DP**: DP-nya belum pas, atau sisanya disepakati dibayar sebelum dikirim. Lihat **Jadwal bayar** di detailnya.
- **DP hangus**: uangnya tetap milik penjual tetapi bukan penjualan. Dashboard menuliskannya terpisah.
- **Telanjur menolak**: buat SO baru untuk customer itu, atau minta ia memesan lagi.

```relasi
Transaksi | berisi | Sales Order
Sales Order | diatur di | Role Pengguna
Sales Order | lalu | Riwayat Transaksi
Sales Order | membutuhkan | Harga partai
Pesanan ini sudah lunas | muncul saat | Sales Order sudah dibayar
Sales Order | lalu | Hutang Piutang
Sales Order | lalu | Debit & Credit Note
Sales Order DP atau Tempo | membutuhkan | Persetujuan customer
Sales Order Tempo | membutuhkan | Batas hutang customer
DO Ditahan | muncul saat | Customer punya tagihan yang lewat jatuh tempo
```
