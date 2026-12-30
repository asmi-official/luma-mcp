# Kesepakatan harga dan biaya dengan supplier — luma-backend-projek

## Ringkas

Tab **Kesepakatan** di menu **Debit & Credit Note** mencatat yang sudah disepakati dengan supplier: promo dan bonus (`promo-supplier`), **Harga**, dan **Biaya**.
Kesepakatan harga dan biaya berlaku setelah supplier setuju lewat link WhatsApp, lalu menjadi dasar `debit-note`. Harga sepakat juga terisi sendiri di `purchase-order`.

## Untuk user

**Membuat kesepakatan**
1. Buka **Debit & Credit Note**, tekan **Buat**, lalu pilih **Harga** atau **Biaya**.
2. **Harga**: pilih supplier, tambah barang yang pernah dibeli atau **Barang Baru**, lalu isi harganya, per satuan atau per karton.
   **Biaya**: tulis **Biaya apa?**, contoh "Ongkir ke gudang", lalu **Yang ditanggung**: semua, atau paling banyak sekian rupiah per PO.
3. Isi **Mulai** dan **Sampai**. **Bukti**, misalnya daftar harga atau chat, boleh kosong.
4. Kirim ke supplier. Statusnya **Menunggu Supplier** sampai supplier menekan **Saya Setuju**, lalu menjadi **Resmi**. Kalau supplier menekan **Minta Diubah**, ubah lalu kirim lagi.

**Harga sepakat di Buat PO**
- Harga barangnya terisi sendiri, dengan tulisan **Sesuai kesepakatan**.
- Kalau harga yang diketik lebih mahal, muncul peringatan dan pilihan **Pakai** harga sepakat atau **Tetap** harga yang diketik. Selisihnya bisa ditagih sesudah barangnya datang.
- Barang yang sudah punya harga sepakat lalu dipromokan atau diklaim lagi ke supplier yang sama memunculkan peringatan kuning **Harganya sudah dipotong di PO** (`promo-supplier`, `debit-note`), supaya potongannya tidak dobel. Tetap bisa dilanjutkan kalau memang disepakati dua-duanya.
- Harga yang lebih murah dari kesepakatan tidak diperingatkan.

**Daftar Kesepakatan**
- Berisi promo, bonus, harga, dan biaya sekaligus. Saring menurut tipe (**Promo**, **Bonus**, **Harga**, **Biaya**) dan status (**Belum Resmi**, **Berlaku**, **Selesai**).
- **Bisa Ditagih** menunjukkan yang sudah bisa ditagih sekarang; tekan **Tagih** untuk membuat debit note-nya. Untuk **Biaya** jumlahnya baru diketahui dari pengeluarannya.

**Mengubah dan menghentikan**
- Sebelum supplier setuju, isinya bisa diubah, atau **Batalkan Kesepakatan**. Sesudah resmi isinya terkunci: buat kesepakatan baru kalau ada yang berubah.
- **Hentikan Kesepakatan**: tidak berlaku untuk PO dan pengeluaran berikutnya. PO sebelum itu tetap memakai harga yang berlaku di tanggal PO-nya.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar gabungan promo, bonus, harga, dan biaya | `GET /api/agreements` | `agreements/list.ts` |
| Kirim ke supplier, atau simpan draf | `POST /api/supplier-agreements` | `supplier-agreements/service.ts` |
| Pilihan barang | `GET /api/supplier-agreements/materials` | `supplier-agreements/controller.ts` |
| Detail, ubah | `GET /api/supplier-agreements/{id}`, `PUT /api/supplier-agreements/{id}` | `supplier-agreements/service.ts` |
| **Unduh PDF** | `GET /api/supplier-agreements/{id}/pdf` | `supplier-agreements/document.ts` |
| **Kirim Ulang** | `POST /api/supplier-agreements/{id}/send` | `supplier-agreements/whatsapp.ts` |
| **Hentikan Kesepakatan** atau **Batalkan Kesepakatan** (wajib alasan) | `POST /api/supplier-agreements/{id}/stop` | `supplier-agreements/service.ts` |
| Harga sepakat di form PO | `GET /api/purchase-orders/agreed-prices` | `supplier-agreements/service.ts` |
| Peringatan kuning **Harganya sudah dipotong di PO** di form promo supplier dan debit note promo | `GET /api/supplier-agreements/price-overlap` | `supplier-agreements/overlap.ts` |
| Halaman supplier dan PDF-nya, tanpa login | `GET /api/public-supplier-agreements/{id}`, `GET /api/public-supplier-agreements/{id}/pdf` | `supplier-agreements/public.ts` |
| **Saya Setuju**, tanpa login | `POST /api/public-supplier-agreements/{id}/approve` | `supplier-agreements/public.ts` |
| **Minta Diubah**, tanpa login | `POST /api/public-supplier-agreements/{id}/change-request` | `supplier-agreements/public.ts` |

Butuh menu `Debit & Credit Note`, dan karyawan hanya melihat cabangnya. Harga sepakat di form PO butuh menu `Purchase Order`.

## Input

| Field | Wajib | Aturan |
|---|---|---|
| `kind` | Ya | `price` atau `cost`; tidak bisa diganti sesudah dibuat |
| `supplier_id` | Ya | supplier aktif milik cabang itu |
| `starts_on`, `ends_on` | Ya | tanggal selesai tidak sebelum mulai dan belum lewat |
| `prices` | Ya, untuk `price` | 1 sampai 100 barang: `name`, `price` rupiah bulat, `pack_unit` dan `pack_size` kalau per karton, `unit_id` untuk barang baru |
| `name` | Ya, untuk `cost` | nama biayanya, maks. 100 karakter |
| `max_amount` | Tidak, untuk `cost` | paling banyak per PO; kosong = ditanggung semua |
| `proof` | Tidak | foto atau PDF, maks. 5 MB |
| `as_draft` | Tidak | `true` = simpan tanpa dikirim |

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Tidak ada barang | `Barang wajib diisi minimal 1` | 400 |
| 2 | Barang ditulis dua kali | `Barang yang sama tidak boleh dua kali` | 400 |
| 3 | Barang baru tanpa satuan | `Barang baru wajib diisi satuannya` | 400 |
| 4 | Satuannya berbeda dari yang tersimpan | `{barang} sudah ada dengan satuan {satuan}. Pilih dari daftar barang` | 400 |
| 5 | Tanggalnya salah | `Tanggal selesai tidak boleh sebelum tanggal mulai`, `Tanggal selesai tidak boleh sudah lewat` | 400 |
| 6 | Supplier nonaktif atau dari cabang lain | `Supplier ini nonaktif. Aktifkan dulu di Data Supplier`, `Supplier ini tidak ada di cabang ini` | 400 |
| 7 | Mengubah yang sudah resmi | `Kesepakatan ini sudah resmi, jadi isinya terkunci. Buat yang baru kalau ada yang berubah` | 409 |
| 8 | Mengubah yang dihentikan atau batal | `Kesepakatan ini sudah dihentikan`, `Kesepakatan ini sudah dibatalkan` | 409 |
| 9 | Kirim Ulang untuk draf atau yang batal | `Kesepakatan ini belum dikirim atau sudah batal` | 409 |
| 10 | Supplier menjawab dua kali | `Kesepakatan ini sudah disetujui` | 409 |
| 11 | Supplier menjawab isi yang sedang diubah | `Kesepakatan ini sedang diubah atau sudah dibatalkan. Tunggu kabar berikutnya` | 409 |

## Status

| Nilai | Di layar | Berikutnya |
|---|---|---|
| `draft` | Draf | `proposed` atau `cancelled` |
| `proposed` | Menunggu Supplier | `active`, `revising`, atau `cancelled` |
| `revising` | Minta Diubah | `proposed` atau `cancelled` |
| `active` | Resmi; **Masanya selesai** sesudah tanggalnya lewat | `stopped` |
| `stopped`, `cancelled` | Dihentikan, Dibatalkan | — |

## Aturan bisnis

- Nomornya `HRG/...` untuk harga dan `BYA/...` untuk biaya. Suratnya punya QR untuk dicek (`cek-dokumen`).
- Yang dipakai harga di tanggal PO dibuat. Kalau satu barang disepakati dua kali, yang terakhir disetujui yang berlaku.
- Barang dicocokkan dari namanya, huruf besar dan kecil dianggap sama.
- Batas biaya dihitung per PO, dikurangi yang sudah ditagih untuk PO itu.

## Kasus

- **Harga tidak terisi di Buat PO**: supplier belum setuju, masanya belum mulai atau sudah selesai, cabang atau supplier-nya berbeda, atau nama barangnya tidak sama.
- **Belum sempat membuat kesepakatan**: salah harga dan biaya tetap bisa ditagih dengan bukti dan penjelasan (`debit-note`).
- **Supplier tidak menerima suratnya**: hubungkan WhatsApp usaha lalu **Kirim Ulang**, atau salin link-nya.

```relasi
Debit & Credit Note | berisi | Kesepakatan harga
Debit & Credit Note | berisi | Kesepakatan biaya
Kesepakatan harga | membutuhkan | Persetujuan supplier
Kesepakatan biaya | membutuhkan | Persetujuan supplier
Kesepakatan harga | lalu | Purchase Order
Kesepakatan harga | lalu | Debit note
Kesepakatan biaya | lalu | Debit note
Kesepakatan harga | memanggil | POST /api/supplier-agreements
```
