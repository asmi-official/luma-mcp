# Jadwal tayang dan publikasi konten — luma-backend-projek

## Ringkas

**Jadwal tayang** (`marketing_schedules`) membuat konten AI secara berulang: brief, kategori, tema, jenis media,
pengulangan (`once` sekali, `daily` harian, `weekly` mingguan dengan hari), jam tayang (WIB), tanggal mulai/selesai,
akun tujuan, referensi. Worker **perencana** membuat konten dan baris **tayang** (`marketing_publications`, satu per
akun per jam tayang) menjelang jam tayang; worker **penerbit** memposting tayang yang jatuh tempo ke Instagram,
Facebook, atau TikTok, atau menandainya **Unggah Manual** untuk akun manual.

Status tayang (`status`, label layar):

| Nilai | Label | Arti |
|---|---|---|
| `pending` | Terjadwal | menunggu jam tayang / konten jadi |
| `publishing` | Sedang Diposting | sedang dikirim ke platform |
| `published` | Tayang | sudah tayang (atau ditandai sudah diunggah) |
| `failed` | Gagal | platform menolak / error; `error` berisi alasan |
| `skipped` | Dilewati | konten tidak siap saat jam tayang, posting TikTok belum diatur, akun dihapus, atau server mati saat jam tayang |
| `cancelled` | Dibatalkan | dibatalkan pengguna |
| `manual` | Unggah Manual | akun manual: konten siap, pemilik mengunggah sendiri |

## Untuk user

Menu **Pemasaran → Jadwal Tayang** (`/pemasaran/jadwal`): "AI membuat konten sebelum jam tayang, lalu Luma memostingnya
ke akun yang kamu izinkan." Tab **Akan Tayang (7 hari)**, **Riwayat (60 hari)** (postingan yang sudah lewat
jam tayangnya, dengan status dan link post), dan **Jadwal**. Form jadwal: "Pilih brief,
akun yang boleh tayang, dan jam tayangnya. Kontennya dibuat otomatis oleh AI." Isi nama (contoh "Promo Mingguan ASMI"),
brief, kategori, tema (contoh "Promo beli 2 gratis 1 sampai 31 Desember"), jenis konten (gambar, slide, Story, atau video), pengulangan, hari, jam tayang
(maks. 6 per hari), tanggal mulai/selesai, akun, referensi. Aksi jadwal: **Edit**, **Hentikan** / **Aktifkan**,
**Hapus**.

Filter tayang: **Terjadwal**, **Konten Sedang Dibuat**, **Menunggu Persetujuan**, **Tayang**, **Unggah Manual**,
**Gagal / Error**, **Dilewati**, **Konten Ditolak**, **Konten Gagal Dibuat**. Aksi tayang: coba ulang ("Luma mencoba
memosting lagi dalam beberapa saat."), batalkan, **Tandai Sudah Tayang** ("Untuk konten yang kamu unggah sendiri. Link
post opsional."), salin caption, **Hapus dari daftar**.

**Atur Posting TikTok**: TikTok mewajibkan pemilik memilih sendiri cara setiap video tayang, jadi postingan TikTok
otomatis tidak dikirim sebelum diatur. Setelah kontennya jadi, tayang itu berlabel **Perlu Diatur** dan punya tombol
**Atur Posting TikTok**. Formnya: pratinjau, akun tujuan, **Caption**, **Siapa yang bisa melihat** (wajib dipilih, tidak
ada bawaan), izin **Komentar** / **Duet** / **Stitch**, tanda **Konten ini mempromosikan merek, produk, atau jasa**
(**Usaha sendiri** dan/atau **Kerja sama berbayar dengan pihak lain**), dan **Dibuat dengan AI**. Tekan **Setujui
Jadwal** (atau **Posting** bila jamnya sudah lewat). Tayang yang sudah Dilewati atau Gagal langsung dikirim lagi setelah
diatur. Bila kontennya dibuat ulang, atur lagi. Video bisa perlu beberapa menit sampai muncul di profil TikTok.
Selama Luma belum lolos audit TikTok, postingan hanya bisa **Hanya saya** dan akun TikTok-nya harus privat.

Kapan konten dibuat: untuk akun otomatis sekitar **2 jam** sebelum jam tayang; bila ada akun manual (butuh persetujuan)
sekitar **24 jam** sebelumnya. Konten akun manual harus disetujui di menu **Konten**; konten untuk akun otomatis
diposting tanpa menunggu persetujuan.

Pilihan untuk konten rutin di form jadwal:

- **Dibuat Oleh**: AI Luma, AI yang tersambung lewat Luma MCP, atau **Manual** (lihat `pemasaran-konten-ai`). Selain AI Luma, kontennya
  diminta sekitar 24 jam sebelum tayang, atau sejak Sabtu bila **Siapkan seminggu** nyala.
- **Siapkan seminggu tiap Sabtu**: mulai hari Sabtu, AI membuat semua konten Senin sampai Minggu berikutnya sekaligus,
  jadi sempat dicek di menu **Konten** atau tab **Akan Tayang**. Jadwal yang baru dibuat langsung menyiapkan sisa minggu
  ini. Tidak ada untuk jadwal **Sekali**.
- **Kategori bergantian** (maks. 7): kategori berganti tiap hari tayang, urut dari atas, lalu kembali ke yang pertama.
  Semua konten di hari yang sama memakai kategori yang sama.
- **Sekalian Story**: 30 menit setelah setiap postingan, Story dengan topik yang sama tayang di Instagram dan Facebook.
- **Facebook cukup 1 gambar** (jadwal slide): slide hanya untuk Instagram, Facebook memakai satu gambar.

Tanpa tema, AI memilih satu topik per hari yang dipakai semua platform dan Story-nya, sambil mengikuti hasil postingan
sebelumnya dan momen terdekat. Konten yang gagal dibuat (misalnya kuota gambar habis) dicoba lagi tiap jam selama 2 hari,
kecuali video.

- Jadwal mengikuti cabang brief-nya; akun, kategori, dan referensi harus dari cabang itu.
- "Semua jam tayang jadwal ini sudah lewat": pilih tanggal/jam yang akan datang.
- Tayang **Dilewati** dengan alasan "Konten belum selesai dibuat AI sampai jam tayang" / "Konten ditolak dan belum dibuat
  ulang sampai jam tayang": buat ulang/setujui konten lalu **coba ulang**.
- "Setujui kontennya dulu di menu Konten, lalu coba ulang": tayang untuk akun manual menunggu persetujuan.
- "Instagram hanya menerima gambar JPEG; buat ulang kontennya" / "Instagram mengambil file dari alamat publik HTTPS":
  masalah file/alamat server; buat ulang konten, bila berulang hubungi Tim IT.
- "Atur dulu posting TikTok ini di Jadwal Tayang, lalu kirim": klik **Atur Posting TikTok** di tayang itu.
- Slide dan Story hanya untuk Instagram dan Facebook (akun TikTok Otomatis ditolak).
- Konten dari tombol **Unggah** di menu Konten juga muncul di sini. Untuk akun Manual, slide diunduh satu per satu.
- Mengubah, menghentikan, atau menghapus jadwal membuang tayang yang belum terjadi; perencana membuatnya lagi sesuai isi
  jadwal baru.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Jadwal: tambah / daftar (`search`) / detail | `POST`/`GET /api/marketing-schedules`, `GET /api/marketing-schedules/{id}` | `marketing-schedules/service.ts` |
| Jadwal: ubah (isi lengkap) | `PUT /api/marketing-schedules/{id}` | `updateScheduleService` |
| Jadwal: hentikan / aktifkan (`{"is_active": bool}`) | `PATCH /api/marketing-schedules/{id}/active` | `setScheduleActiveService` |
| Jadwal: hapus | `DELETE /api/marketing-schedules/{id}` | idem |
| Tayang: kalender (`from`, `to` maks. 62 hari, `schedule_id`, `status`) | `GET /api/marketing-publications` | `marketing-publications/service.ts` |
| Tayang: coba ulang | `POST /api/marketing-publications/{id}/retry` | `retryPublicationService` |
| Tayang: batalkan | `POST /api/marketing-publications/{id}/cancel` | `cancelPublicationService` |
| Tayang: tandai sudah tayang (`permalink` opsional) | `POST /api/marketing-publications/{id}/mark-published` | `markPublishedService` |
| Tayang TikTok: info akun terbaru (nama, pilihan privasi, durasi maksimal) | `GET /api/marketing-publications/{id}/tiktok` | `marketing-publications/tiktok-settings.ts` |
| Tayang TikTok: simpan pengaturan (`title`, `privacy_level`, `allow_comment`, `allow_duet`, `allow_stitch`, `own_brand`, `branded_content`, `ai_generated`) | `PUT /api/marketing-publications/{id}/tiktok` | `saveTikTokSettingsService` |
| Tayang: hapus dari daftar (`ids`, maks. 200) | `POST /api/marketing-publications/delete`, `DELETE /api/marketing-publications/{id}` | `deletePublicationsService` |
| Perencana (otomatis) | worker `marketing-schedule-planner`, tiap 1 menit | `marketing-schedules/planner.ts` |
| Penerbit (otomatis) | worker `marketing-publisher`, tiap 30 detik | `marketing-publications/publisher.ts` |

## Input jadwal

| Field | Wajib | Aturan |
|---|---|---|
| `name` | Ya | maks. 150 |
| `brief_id` | Ya | brief usaha, aktif, punya warna brand |
| `category_id` / `category_name` | Ya | seperti di `pemasaran-konten-ai` |
| `categories` | Tidak | daftar `{category_id}` / `{category_name}`, 1–7, bergantian tiap hari tayang; menggantikan `category_id` / `category_name` |
| `mcp_connection_id`, `is_manual` | Tidak | pembuat kontennya, seperti di `pemasaran-konten-ai` |
| `prepare_weekly` | Tidak | default false; diabaikan bila `once` |
| `with_story` | Tidak | default false; diabaikan bila `media_type` `story` |
| `facebook_single_image` | Tidak | default false; hanya untuk `carousel` |
| `theme` | Tidak | maks. 1000; kosong = AI memilih ide |
| `media_type`, `slide_count`, `duration_sec` | Tidak | `image`/`carousel`/`story`/`video`; slide 3/4/5 gambar; video 30/45/60 detik |
| `story_template`, `with_text_overlay`, `with_music` | Tidak | pilihan video, sama seperti di `pemasaran-konten-ai` |
| `repeat_type` | Ya | `once`, `daily`, `weekly` |
| `days_of_week` | Ya bila `weekly` | angka 0 (Minggu)–6 (Sabtu), minimal 1 |
| `publish_times` | Ya | `HH:MM` 24 jam WIB, 1–6 jam |
| `start_date` | Ya | `YYYY-MM-DD` |
| `end_date` | Tidak (abaikan bila `once`) | ≥ `start_date` |
| `account_ids` | Ya | 1–20 akun aktif milik usaha |
| `reference_asset_ids` | Tidak | maks. 3 |
| `is_active` | Tidak | default true; aktif harus punya jam tayang yang akan datang |

## Alur

1. Validasi jadwal (lihat tabel). Simpan jadwal, akun, dan referensi. `next_publish_at` dihitung dari jadwal (WIB).
2. Perencana tiap menit: untuk jam tayang yang sudah dekat (2 jam; 24 jam bila ada akun manual atau pembuatnya bukan AI Luma), buat satu konten AI per
   platform dan satu tayang per akun; dijalankan berulang tanpa membuat dobel. `prepare_weekly`: sejak Sabtu, semua jam
   tayang sampai Minggu pekan berikutnya. `with_story`: tambah satu konten Story per platform 30 menit setelahnya.
   Konten dikerjakan urut jam tayang; stok yang tayangnya lebih dari 24 jam lagi dikerjakan paling akhir. Gambar dan Story
   yang ukurannya sama dibuat sekali lalu dipakai platform lain di jam yang sama; caption tetap per platform.
3. Penerbit tiap 30 detik: tandai `publishing` > 10 menit sebagai `failed`; ambil tayang jatuh tempo:
   - akun sudah dihapus → `skipped`;
   - konten belum siap (dihapus, ditolak, gagal, belum selesai; akun manual: belum disetujui) → `skipped` dengan alasan;
   - akun manual dan konten disetujui → `manual`;
   - akun TikTok otomatis yang belum diatur, atau filenya sudah berganti sejak diatur → `skipped` "Atur dulu posting TikTok ini di Jadwal Tayang, lalu kirim";
   - terlalu lama terlewat (server mati) → `skipped` "Terlewat: server tidak berjalan saat jam tayang";
   - otomatis: token disiapkan (`pemasaran-akun-sosial-media`), file diposting (gambar: Facebook foto, Instagram foto,
     TikTok video pendek dari gambar; slide: postingan beberapa foto di Facebook, carousel di Instagram; Story: Story di
     Facebook dan Instagram, tanpa caption; video: Facebook video Halaman, Instagram Reels, TikTok) → `published` dengan
     `permalink`; error → `failed`.
4. Coba ulang: hanya `failed`/`skipped`, konten harus siap; jam tayang lewat → segera.
5. Ubah/hentikan/hapus jadwal: tayang yang belum terjadi dihapus; konten `queued` yang tidak dipakai tayang lain
   ikut dihapus (menghemat kuota AI). Konten yang sudah jadi dipakai lagi di jam yang sama, kecuali brief, kategori, tema,
   jenis, atau jumlah slidenya berubah: konten itu diganti yang baru.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Nama | `Validasi gagal` + `Nama jadwal wajib diisi` / `Maksimal 150 karakter` | 400 | `marketing-schedules/service.ts` |
| 2 | Brief | `Brief wajib dipilih` / `Brief tidak ditemukan` / `Brief <brand> sedang nonaktif` / `Isi Warna Brand di brief <brand> dulu: gambar AI memakai warna itu` | 400 | idem |
| 3 | Tema terlalu panjang | `Maksimal 1000 karakter` | 400 | idem |
| 4 | Pengulangan | `Pilih pengulangan: sekali, harian, atau mingguan` | 400 | idem |
| 5 | Tanggal | `Tanggal mulai tidak valid, gunakan format YYYY-MM-DD` / `Tanggal selesai tidak valid, ...` / `Tanggal selesai tidak boleh sebelum tanggal mulai` | 400 | idem |
| 6 | Hari | `Hari tayang harus angka 0 (Minggu) sampai 6 (Sabtu)` / `Pilih minimal satu hari tayang` | 400 | idem |
| 7 | Jam | `Isi minimal satu jam tayang` / `Jam "<nilai>" tidak valid, gunakan format 24 jam seperti 19:00` / `Maksimal 6 jam tayang per hari` | 400 | idem |
| 8 | Semua jam lewat | `Semua jam tayang jadwal ini sudah lewat, pilih tanggal atau jam yang akan datang` (aktifkan: `..., ubah tanggal atau jamnya dulu`) | 400 | idem |
| 9 | Akun / kategori / referensi / media | sama seperti `pemasaran-konten-ai` (`Maksimal 20 akun`) | 400 | idem |
| 10 | Jadwal tidak ada | `Jadwal tidak ditemukan` | 404 | idem |
| 11 | Rentang kalender | `Tanggal akhir harus setelah tanggal awal` / `Rentang maksimal 62 hari` | 400 | `marketing-publications/service.ts` |
| 12 | Status filter | `Status "<nilai>" tidak dikenal` | 400 | idem |
| 13 | Tayang tidak ada | `Jadwal tayang tidak ditemukan` | 404 | idem |
| 14 | Coba ulang status salah | `Tayang ini tidak bisa dicoba ulang` (`Hanya tayang yang gagal atau dilewati yang bisa dicoba ulang`) | 409 | idem |
| 15 | Coba ulang konten belum siap | `Konten tayang ini sudah dihapus` / `Setujui kontennya dulu di menu Konten, lalu coba ulang` / `Buat ulang kontennya dulu di menu Konten, lalu coba ulang` | 400 | idem |
| 16 | Batal status salah | `Tayang ini tidak bisa dibatalkan` (`Tayang yang sudah tayang atau sedang diposting tidak bisa dibatalkan`) | 409 | idem |
| 17 | Tandai status salah | `Tayang ini tidak bisa ditandai` (`Hanya tayang manual, gagal, atau dilewati yang bisa ditandai sudah tayang`) | 409 | idem |
| 18 | Link post salah | `Link post tidak valid, mis. https://www.instagram.com/p/...` / `Maksimal 1000 karakter` | 400 | idem |
| 19 | Hapus | `Pilih minimal satu tayang yang akan dihapus` / `Maksimal 200 tayang sekali hapus` / `Sebagian tayang tidak ditemukan` (404) / `Tayang masih berjalan` (`Tayang yang masih terjadwal atau sedang diposting tidak bisa dihapus. Batalkan dulu.`, 409) | 400/404/409 | idem |
| 20 | Ganti ke brief cabang lain | `Validasi gagal` + `Brief ini milik cabang lain` | 400 | idem |
| 21 | Story bertepatan dengan jam lain | `Validasi gagal` + `Story tayang 30 menit setelah postingan <jam>, bertepatan dengan jam tayang lain. Ubah salah satu jamnya` | 400 | `marketing-schedules/options.ts` |
| 22 | Kategori bergantian | `Kategori wajib dipilih` / `Maksimal 7 kategori` | 400 | idem |
| 23 | Pengaturan TikTok: isian | `Validasi gagal` + `Pilih siapa yang bisa melihat postingan ini` / `Konten kerja sama berbayar tidak bisa diposting sebagai privat` / `Maksimal 2200 karakter` | 400 | `marketing-publications/tiktok-settings.ts` |
| 24 | Pengaturan TikTok: bukan akun TikTok otomatis / konten belum jadi | `Pengaturan ini hanya untuk akun TikTok yang diposting otomatis` / `Kontennya belum jadi. Tunggu sampai selesai, lalu atur lagi` | 400 | idem |
| 25 | Pengaturan TikTok: status salah | `Tayang ini tidak bisa diatur` (`Hanya tayang yang belum terposting yang bisa diatur`) | 409 | idem |
| 26 | Pengaturan TikTok lewat x-api-key atau AI | `Pengaturan TikTok hanya bisa disetujui langsung di Luma` | 403 | idem |

Alasan yang disimpan penerbit di `error`: `Akun sosial media sudah dihapus`, `Konten tayang ini sudah dihapus`,
`Konten ditolak dan belum dibuat ulang sampai jam tayang`, `Konten belum selesai dibuat AI sampai jam tayang`,
`Terlewat: server tidak berjalan saat jam tayang`, `Atur dulu posting TikTok ini di Jadwal Tayang, lalu kirim`,
`Selama Luma belum lolos audit TikTok, postingan hanya bisa "Hanya saya" dan akun TikTok-nya harus privat`,
`Akun TikTok ini tidak lagi mengizinkan pilihan privasi itu. Atur ulang posting TikTok-nya, lalu kirim lagi`, `Konten dihapus sebelum jam tayang`, `Dibatalkan pengguna`,
`Instagram mengambil file dari alamat publik HTTPS:
isi PUBLIC_BASE_URL di .env (atau jalankan tunnel)`, `Instagram hanya menerima gambar JPEG; buat ulang kontennya`,
`File <video/gambar> konten tidak ditemukan di server`, `File slide <n> tidak ditemukan di server`, `ffmpeg belum terpasang di server, video TikTok tidak bisa dibuat`,
`Gambar gagal diubah menjadi video: <detail>`, plus error token akun (`Akun sosial media perlu dihubungkan ulang`, dst.)
dan pesan platform.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `marketing_publications` | `status` | `pending` → `publishing` → `published` / `failed` | Penerbit, akun otomatis |
| `marketing_publications` | `status` | `pending` → `manual` → `published` | Akun manual, lalu Tandai Sudah Tayang |
| `marketing_publications` | `status` | `pending` → `skipped` | Konten tidak siap, posting TikTok belum diatur, akun dihapus, terlewat |
| `marketing_publications` | `status` | `failed`/`skipped` → `pending` | Coba ulang, atau pengaturan TikTok disimpan |
| `marketing_publications` | `status` | `pending`/`failed`/`manual` → `cancelled` | Batalkan |
| `marketing_contents` | baris baru | — → `queued` | Perencana |
| `marketing_contents` | `status` | `failed` → `queued` | Otomatis tiap jam, konten jadwal selain video yang tayangnya masih menunggu |

## Data yang dicek

`marketing_schedules` (`repeat_type`, `days_of_week`, `publish_times`, `start_date`, `end_date`, `is_active`,
`category_ids`, `prepare_weekly`, `with_story`, `facebook_single_image`),
`marketing_schedule_accounts`, `marketing_schedule_references`, `marketing_publications` (`schedule_id`, `content_id`,
`social_account_id`, `scheduled_at`, `status`, `error`, `permalink`, `published_at`, `tiktok_settings`).

## Catatan / belum jelas

- Jam tayang ditulis dan dihitung dalam WIB (UTC+7).

```relasi
Jadwal Tayang | membuka | /pemasaran/jadwal
Jadwal Tayang | memanggil | POST /api/marketing-schedules
Jadwal Tayang — tombol Tandai Sudah Tayang | memanggil | POST /api/marketing-publications/{id}/mark-published
Jadwal tayang | menghasilkan | Konten pemasaran
Jadwal tayang | menghasilkan | Tayang konten
Jadwal tayang | membutuhkan | Brief
Jadwal tayang | membutuhkan | Akun sosial media
Tayang Terjadwal | lalu | Tayang Sedang Diposting
Tayang Sedang Diposting | lalu | Tayang
Tayang Sedang Diposting | lalu | Tayang Gagal
Tayang Terjadwal | lalu | Tayang Unggah Manual
Tayang Unggah Manual | lalu | Tayang
Jadwal Tayang — tombol Atur Posting TikTok | memanggil | PUT /api/marketing-publications/{id}/tiktok
Atur dulu posting TikTok ini di Jadwal Tayang, lalu kirim | ditolak bila | Aturan: posting TikTok harus diatur pemilik
Aturan: posting TikTok harus diatur pemilik | diatur di | Jadwal Tayang
Tayang Terjadwal | lalu | Tayang Dilewati
Tayang Gagal | lalu | Tayang Terjadwal
Tayang konten | mengirim ke | Instagram
Tayang konten | mengirim ke | Facebook
Tayang konten | mengirim ke | TikTok
Setujui kontennya dulu di menu Konten, lalu coba ulang | ditolak bila | Aturan: tayang akun manual butuh konten disetujui
Aturan: tayang akun manual butuh konten disetujui | diatur di | Konten
Tayang konten | sama dengan | Publikasi
```
