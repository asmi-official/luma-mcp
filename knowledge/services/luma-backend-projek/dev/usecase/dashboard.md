# Dashboard dan Insight dari Luma — luma-backend-projek

## Ringkas

Angka penjualan satu periode dibanding periode sebelumnya, untuk satu cabang atau semua cabang yang boleh dibuka peminta. Angkanya
dihitung langsung dari transaksi; tidak ada tabel khusus Dashboard. **Insight dari Luma** ditulis AI dari angka yang sama.

## Untuk user

Buka **Dashboard** (`/dashboard`). Pilih cabang di kotak **Bisnis** dan periode di kanan atas.

- Angka tampil untuk Owner dan karyawan yang punya menu **Cabang**, hanya untuk cabang yang boleh dibukanya.
- **Estimasi Laba** = harga jual dikurangi harga modal, sebelum pajak dan belum dikurangi gaji, sewa, atau pengeluaran lain.
- **Lihat Analisis Lengkap** membuka insight lengkap dan rekomendasinya. Kalau gagal, tekan **Coba Lagi**.
- Belum ada transaksi Lunas di periode itu: insight tidak dibuat.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buka Dashboard | `GET /api/dashboard` | `dashboard/service.ts` `getDashboardService` |
| Insight dan Analisis Lengkap | `GET /api/dashboard/insight` | `dashboard/insight.ts` `getInsightService` |
| Semua produk terlaris | `GET /api/dashboard/products` | `getProductRankingService` |
| Detail satu produk | `GET /api/dashboard/products/{id}` | `getDashboardProductService` |
| Semua aktivitas | `GET /api/dashboard/activities` | `getDashboardActivitiesService` |

## Input

| Field | Wajib | Aturan | Keterangan |
|---|---|---|---|
| `period` | Tidak | `today`, `7d` (default), `30d`, `3m`, `6m`, `year`, `custom` | |
| `start_date`, `end_date` | Ya, untuk `custom` | `YYYY-MM-DD`, paling panjang 366 hari, tidak melewati hari ini | |
| `company_id` | Tidak | uuid cabang | Kosong = semua cabang yang boleh dibuka |
| `search`, `category`, `sort`, `order` | Tidak | `sort`: `rank`, `sold`, `revenue`, `growth` | Hanya `/products` |
| `search`, `type` | Tidak | `type`: `sale`, `expense`, `stock_in` | Hanya `/activities` |
| `retry` | Tidak | `true` | Hanya `/insight`, mengulang yang gagal |

## Alur

1. Pastikan peminta Owner atau punya menu Cabang, lalu tentukan cabang yang boleh dibaca.
2. Hitung periode dan pembandingnya dalam WIB. Hari ini belum selesai, jadi pembandingnya berhenti di jam yang sama.
3. Hitung total, grafik, jam ramai, produk, pasangan produk, jam sepi, stok menipis, dan aktivitas.
4. Insight: bila belum ada, AI dipanggil di latar belakang dan jawabannya `status: processing`. Layar bertanya lagi sampai `done`
   atau `failed`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Bukan Owner dan tanpa menu Cabang | `Role Anda tidak punya akses ke menu ini` | 403 | `middlewares/require-menu.ts` |
| 2 | Cabang bukan milik usaha atau tidak boleh dibuka | `Cabang tidak ditemukan` | 404 | `dashboard/service.ts` |
| 3 | `period` salah | `Validasi gagal` + `Periode tidak dikenal` | 400 | `dashboard/period.ts` |
| 4 | Format tanggal salah | `Validasi gagal` + `Tanggal harus berformat YYYY-MM-DD` | 400 | idem |
| 5 | Tanggal terbalik | `Validasi gagal` + `Tanggal akhir tidak boleh sebelum tanggal awal` | 400 | idem |
| 6 | Tanggal di masa depan | `Validasi gagal` + `Tanggal akhir tidak boleh melewati hari ini` | 400 | idem |
| 7 | Lebih dari 366 hari | `Validasi gagal` + `Rentang paling panjang 366 hari` | 400 | idem |
| 8 | Urutan produk salah | `Validasi gagal` + `Urutan tidak dikenal` | 400 | `dashboard/service.ts` |
| 9 | Jenis aktivitas salah | `Validasi gagal` + `Jenis aktivitas tidak dikenal` | 400 | idem |
| 10 | Produk tidak terjual di periode itu | `Produk ini belum terjual di periode ini` | 404 | idem |

Kegagalan AI tidak menjadi error HTTP: `/insight` menjawab 200 dengan `status: failed`, `message` penyebabnya, dan `code`
bila AI-nya yang bermasalah (`ai_limit`, `ai_timeout`, `ai_unavailable`, `ai_trial_used`). Kegagalan dicoba lagi sendiri setelah satu jam.

## Aturan bisnis

- Uang yang dikembalikan lewat **Return** mengurangi penjualan dan laba pada tanggal uangnya kembali; jumlah transaksi dan jumlah terjual tetap. Transaksi yang batal otomatis lewat Return juga dihitung begitu.
- **Barang keluar, belum dibayar**: nilai barang Sales Order yang sudah dikirim tetapi belum dibayar, keadaan sekarang. Baru masuk Penjualan setelah lunas. DP yang hangus ditulis terpisah dan bukan penjualan.
- Hanya transaksi Lunas menurut waktu lunasnya. **Penjualan** termasuk pajak; laba dan angka produk sebelum pajak.
- `growth_percent` kosong bila tidak ada pembanding.
- Stok menipis = produk aktif yang punya harga jual, dengan stok 10 atau kurang, tanpa produk **Dibuat saat dipesan**.
- Angka periode lebih dari 31 hari disimpan di memori server 5 menit, jadi transaksi terbaru bisa telat terlihat di sana. Periode
  yang lebih pendek, stok menipis, dan aktivitas selalu dihitung baru.
- Insight disimpan di memori server: satu tulisan per cabang dan periode setiap hari, untuk periode Hari Ini tiap 3 jam. Server yang
  dinyalakan ulang menulisnya lagi saat Dashboard dibuka.
- Peluang Bisnis: temuan dan angkanya dihitung dari transaksi, sarannya ditulis AI bersama insight (satu kali panggilan AI). Bila AI
  belum selesai, gagal, atau produk dan jamnya sudah berganti sejak ditulis, tampil saran bawaan.
- Saran di detail produk adalah saran bawaan, bukan ditulis AI.

## Perubahan status dan efek samping

Tidak ada data yang berubah. `/insight` memakai akun AI milik usaha bila ada, selain itu mengurangi jatah coba (`ai_connector_credentials.trial_insights`).

## Kasus

| Kasus | Hasil | Yang bisa dilakukan user |
|---|---|---|
| Insight belum selesai | `processing` | Tunggu 1 sampai 2 menit |
| AI limit, terlalu lama, atau gangguan | `failed` + `message` + `code`; kartu Insight menampilkan **AI sedang limit** / **AI belum merespons** / **AI sedang gangguan**, Peluang Bisnis memakai saran bawaan | Tekan **Coba Lagi** beberapa saat lagi; Owner bisa menyambungkan akun AI sendiri di **AI Connect** |
| Jatah coba AI habis (`ai_trial_used`): 20 insight dari AI bawaan Luma per usaha, dan belum ada akun AI sendiri | `failed`; kartu Insight menampilkan **Jatah coba AI sudah habis**, angka Dashboard tetap jalan | Owner klik **Sambungkan AI**, hubungkan akun AI, lalu tekan **Coba Lagi** |
| AI gagal karena hal lain | `failed` + `message` | Tekan **Coba Lagi** |
| Transaksi baru belum masuk di periode panjang | Angka paling lama 5 menit yang lalu | Tunggu 5 menit, atau pilih periode 30 hari ke bawah |
| Belum ada penjualan | `empty` | Catat transaksi di Kasir |

## Contoh request

```bash
curl 'http://localhost:4000/api/dashboard?period=30d' -H 'Authorization: Bearer <token>'
```

## Respons

Pesan: `Dashboard berhasil diambil`, `Insight berhasil diambil`, `Produk terlaris berhasil diambil` (berpaginasi, dengan daftar
kategori), `Penjualan produk berhasil diambil`, `Aktivitas berhasil diambil` (berpaginasi).

## Data yang dicek

`transactions`, `transaction_items`, `products`, `companies`, `purchases`, dan stok masuk.

```relasi
Dashboard | membuka | /dashboard
Dashboard | memanggil | GET /api/dashboard/products
Dashboard | memanggil | GET /api/dashboard/products/{id}
Dashboard | memanggil | GET /api/dashboard/activities
Insight dari Luma | bagian dari | Dashboard
Insight dari Luma — tombol Coba Lagi | memanggil | GET /api/dashboard/insight
Analisis Lengkap | bagian dari | Insight dari Luma
Dashboard | membutuhkan | Menu Cabang
```
