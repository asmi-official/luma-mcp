# Audiens dan hasil konten — luma-backend-projek

## Ringkas

Menjawab "siapa yang mengikuti dan melihat konten kita": umur, gender, kota, dan negara audiens tiap akun Instagram dan
Facebook, plus jangkauan dan interaksinya, dan hasil tiap postingan. Platform hanya memberi keadaan saat ini, jadi Luma
menyimpan satu baris per akun per hari (`marketing_audience_snapshots`). Belum ada promosi berbayar (Meta Ads) di Luma.

| Data | Instagram | Facebook (Halaman) | TikTok |
|---|---|---|---|
| Umur dan gender | ada | tidak ada (dihapus Meta, November 2025) | belum didukung |
| Kota dan negara | ada | ada | belum didukung |
| Yang berinteraksi | ada | tidak ada | belum didukung |
| Hasil per postingan | ada, termasuk Story selama tayang | ada, kecuali Story | belum didukung |

Umur, gender, dan daerah hanya ada **per akun**, tidak per postingan. Per postingan hanya angka hasilnya.

## Untuk user

Menu **Pemasaran → Audiens** (`/pemasaran/audiens`): "Umur, gender, dan daerah orang yang mengikuti dan melihat
kontenmu." Pilih **Semua Akun** atau satu akun. Tab **Dashboard**: **Pengikut**, **Jangkauan**, **Tayangan**,
**Interaksi** (28 hari terakhir), dan **Siapa Audiensmu**. Tab **Log Konten**: hasil tiap postingan, bisa dicari di
caption dan disaring menurut kategori (mis. Promo, Edukasi) atau jenis konten. Konten yang diunggah sendiri tidak punya
kategori, jadi ada di **Tanpa kategori**. Tombol **Perbarui** mengambil data sekarang.

- "<n> dari 100 pengikut": platform baru membuka umur, gender, dan daerah setelah akun punya 100 pengikut. Muncul sendiri.
- "Izin melihat audiens belum diberikan": buka **Akun Sosial Media** → **Hubungkan Ulang**, lalu setujui izin insight.
- "Data audiens belum tersedia": platform bisa terlambat sampai 48 jam.
- "Akun belum terhubung langsung": akun cara tayang manual, nonaktif, atau perlu dihubungkan ulang.
- Tanda "-" berarti platform tidak memberi angkanya, bukan nol.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar akun dan audiensnya (`company_id`) | `GET /api/marketing-audience` | `marketing-audience/service.ts` |
| Hasil postingan (`company_id`, `social_account_id`, `search`, `category_id` atau `none`, `media_type`, pagination) | `GET /api/marketing-audience/posts` | `getAudiencePostsService` |
| Perbarui satu akun | `POST /api/marketing-audience/{id}/refresh` | `refreshAudienceService` |
| Pembacaan otomatis | worker `marketing-audience`, tiap 30 menit | `worker/marketing-audience/worker.ts` |

## Alur

1. Worker mengambil akun Instagram/Facebook yang otomatis, aktif, terhubung, dan belum dibaca 6 jam terakhir. Akun yang baru dihubungkan (atau dihubungkan ulang) lewat login langsung dibaca tanpa menunggu worker.
2. Baca pengikut, lalu jangkauan, tayangan, interaksi 28 hari. Izin ditolak → `need_permission`.
3. Pengikut di bawah 100 → `too_small`. Selain itu baca demografinya: ada → `ready`, kosong → `empty`.
4. Simpan sebagai data hari ini (WIB); pembacaan berikutnya di hari yang sama memperbarui baris itu.
5. Baca hasil postingan 30 hari terakhir (Story: 24 jam) ke `marketing_publications.insights`.

Perubahan pengikut dihitung terhadap data tertua dalam 28 hari terakhir. Akses: menu **Audiens** di role, dan hanya
akun cabang yang boleh dibuka.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Akun tidak ada / cabang lain | `Akun sosial media tidak ditemukan` | 404 | `marketing-audience/service.ts` |
| 2 | Platform belum didukung | `Data audiens platform ini belum bisa dibaca Luma` | 400 | idem |
| 3 | Akun manual, nonaktif, atau terputus | `Akun ini perlu dihubungkan dulu di menu Akun Sosial Media` | 400 | idem |
| 4 | Diperbarui lagi dalam 5 menit | `Data baru saja diperbarui, coba lagi beberapa menit lagi` | 429 | idem |

## Data yang dicek

`marketing_audience_snapshots` (`status`, `followers`, `demographics`, `updated_at`), `marketing_publications`
(`insights`, `insights_at`), `marketing_social_accounts` (`status`, `publish_mode`, `is_active`).

```relasi
Audiens | membuka | /pemasaran/audiens
Audiens | memanggil | GET /api/marketing-audience
Audiens — tombol Perbarui | memanggil | POST /api/marketing-audience/{id}/refresh
Audiens | membutuhkan | Akun sosial media
Tayang konten | menghasilkan | Hasil konten
Data baru saja diperbarui, coba lagi beberapa menit lagi | ditolak bila | Aturan: data audiens diperbarui paling cepat 5 menit sekali
Audiens konten | sama dengan | Audiens
```
