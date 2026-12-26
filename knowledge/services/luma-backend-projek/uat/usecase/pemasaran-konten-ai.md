# Konten pemasaran: dibuat AI atau diunggah sendiri — luma-backend-projek

## Ringkas

Pengguna memesan konten (gambar, slide, Story, atau video, + caption) untuk akun sosial media terpilih. Konten masuk **antrean**;
worker membuatnya satu per satu lewat **Middleware AI** dengan secret key usaha (`ai-connect`), memakai brief brand,
kategori konten, dan gambar referensi. Satu konten dibuat per platform; satu **tayang** (publikasi) per akun. Hasil
langsung **Disetujui** bila semua akun tujuannya posting otomatis; bila ada akun manual, hasilnya **Perlu Ditinjau**.

Gambar yang sudah jadi juga bisa **diunggah sendiri** tanpa AI (tombol **Unggah**): tanpa brief, kategori, dan kuota AI, dan
langsung **Disetujui**.

Pembuatnya dipilih di **Dibuat Oleh**: **AI Luma** (bawaan, akun di AI Connect), **AI yang tersambung lewat Luma MCP** (lihat
`luma-mcp-sambungan`), atau **Manual**. Konten yang tidak dibuat AI Luma menunggu dengan status `queued`.

Status konten (`status`, label layar):

| Nilai | Label | Arti |
|---|---|---|
| `queued` | Antre | menunggu worker, AI milik Owner ("Menunggu <nama AI>"), atau gambar dari pengguna ("Menunggu gambarmu") |
| `generating` | Sedang Dibuat | AI sedang bekerja |
| `draft` | Perlu Ditinjau | selesai, menunggu disetujui/ditolak |
| `approved` | Disetujui | siap/akan ditayangkan |
| `rejected` | Ditolak | tidak akan dijadwalkan |
| `failed` | Gagal | AI gagal; `error` berisi alasannya |

## Untuk user

Menu **Pemasaran → Konten** (`/pemasaran/konten`). Tab **Semua**, **Diproses**, **Perlu Ditinjau**, **Disetujui**,
**Ditolak**, **Gagal**. Buat konten: pilih brief, akun yang boleh menayangkan (**Tayang di**), kategori (atau ketik
kategori baru), perintah untuk AI (contoh "Promo beli 2 gratis 1 sampai 31 Desember"; kosong = AI memilih ide), gambar
**Referensi** dari Pustaka Aset (maks. 3, gaya editing yang ditiru), **Jenis Konten** (**Gambar**, **Slide**, **Story**, atau **Video**), dan **Waktu tayang** (kosong = segera setelah jadi; maks. 60 hari ke depan). "Satu konten per platform. Kartunya
diperbarui sendiri saat gambar & caption siap."

**Dibuat Oleh** (juga ada di form Jadwal Tayang; video selalu AI Luma):
- **AI Luma**: Luma membuat gambar dan caption sendiri dengan akun di AI Connect.
- **Luma MCP: <nama AI>**: AI milik Owner yang izin Pemasarannya **Baca & ubah**. Luma memanggilnya otomatis bila
  panggilannya sudah diatur; kalau belum, buka chat AI itu dan ketik `/agent-luma-konten`.
- **Manual, pakai AI mana saja**: untuk AI yang tidak bisa tersambung, termasuk yang gratis dan aplikasi Gemini. Buka kontennya,
  **Salin** briefnya ke AI itu bersama gambar contohnya, unggah gambarnya, tempel captionnya, lalu **Simpan Hasil**.

Kalau tidak dikerjakan menjelang jam tayang, AI Luma yang membuatnya. Konten manual **Segera setelah jadi** menunggu sampai
gambarnya diunggah. Konten yang **Gagal** dibuat AI (gambar, slide, Story) bisa diselesaikan dengan cara manual lewat **Selesaikan sendiri**.

**Slide** (carousel): 3, 4, atau 5 gambar yang digeser, ceritanya nyambung sampai ajakan di slide terakhir. Tiap slide memakai
minimal 1 kuota gambar AI. Logo asli dari brief hanya tampil di slide terakhir. Bila berhenti di tengah, slide yang sudah jadi tetap tersimpan: klik **Lanjutkan**.
Semua slide dalam satu postingan memakai satu warna latar. Mau lain? Tulis di **Catatan untuk AI** pada brief, contoh "warna latar berbeda tiap slide",
atau "warna latar bergantian antar postingan": gilirannya dihitung Luma dari urutan Warna Brand, dan Story hari itu ikut warna yang sama.

**Story**: satu gambar tegak 9:16 yang hilang setelah 24 jam, tanpa caption. Belum ada Story berupa video.

Slide dan Story bisa untuk Instagram dan Facebook. Akun TikTok yang Otomatis tidak bisa dipilih.

**Unggah** (gambar sendiri): pilih **Postingan** atau **Story**, pilih 1 sampai 10 gambar (JPG, PNG, WEBP, maks. 10 MB per
gambar), atur urutannya, centang akun tujuan, isi caption (Postingan saja, opsional), lalu **Posting Sekarang** atau pilih
waktu (**Jadwalkan**, maks. 60 hari ke depan).
- Postingan dengan dua gambar atau lebih menjadi slide. Ukuran semua slide mengikuti gambar pertama (paling pas 1080×1350).
- Di Story, setiap gambar menjadi satu Story dan tayang berurutan (paling pas 1080×1920).
- Gambar dengan ukuran lain tidak dipotong: sisanya diisi latar blur dari gambar itu.
- Akun Otomatis langsung diposting saat jam tayang; untuk akun Manual, unduh gambarnya dari **Jadwal Tayang** lalu unggah sendiri.
- Konten unggahan tidak bisa **Buat Ulang**. Untuk mengganti gambarnya, hapus lalu unggah lagi.

**Video** (vertikal 9:16) punya pilihan tambahan:
- cerita: **Drama singkat (dialog)** (tokoh berdialog: hook, masalah, produk, reaksi, ajakan beli) atau **Showcase produk**
  (sinematik produk tanpa tokoh, dengan narasi);
- panjang **30**, **45**, atau **60 detik**, dibuat dari adegan 10 detik satu per satu lalu disambung (30 = 3 adegan,
  45 = 4 adegan + 5 detik, 60 = 6 adegan). Tiap adegan memakai 1 kuota video harian akun Gemini dan butuh 1 sampai 3 menit;
- **Tampilkan teks di layar** dan **Pakai backsound** (musik dibuat AI; mengecil saat ada ucapan).

Di detail video ada daftar adegan dengan status **Belum dibuat**, **Sedang dibuat**, **Jadi**, **Gagal**. Tiap adegan bisa
**Ubah** (teks layar dan musik: **Musik penuh** / **Musik pelan** / **Tanpa musik**, tanpa kuota AI; dialog baru memakai 1 kuota
video) atau **Buat ulang adegan**. Bila berhenti di tengah (misalnya kuota habis), adegan yang sudah jadi tetap tersimpan:
klik **Lanjutkan**. **Buat Ulang Semua** membuat storyboard dan semua adegan dari awal.

**Evaluasi AI**: sebelum membuat konten, AI membandingkan hasil postingan 90 hari terakhir cabang itu di platform yang sama
(jangkauan, tayangan, interaksi), lalu memakai 3 pelajarannya untuk ide, gambar, dan caption. Bisa dibaca di detail konten,
baris **Evaluasi AI**. Mulai jalan setelah ada minimal 5 postingan yang sudah tayang lebih dari 24 jam dan punya angka; Story hanya
dibandingkan dengan Story. Sebelum itu konten tetap dibuat, tanpa evaluasi.

**Momen**: bila perintah dikosongkan, ide AI mengikuti momen terdekat dari waktu tayang sampai 14 hari sesudahnya, misalnya
Ramadhan, Idul Fitri, Idul Adha, Natal, Tahun Baru, Imlek, 17 Agustus. Perintah yang diisi tidak diubah.

Detail konten menampilkan **Evaluasi AI**, **Gaya ditiru**, **Warna**, **Referensi**, **Jadwal**, **Dibuat**, **Ditinjau**. Aksi:
**Edit** caption, setujui, tolak, buat ulang (boleh ganti perintah), **Hapus**.

- Konten mengikuti cabang brief-nya, dan hanya bisa memakai akun, kategori, referensi, dan produk cabang itu.
- "Isi Warna Brand di brief <brand> dulu": warna brand wajib, karena gambar AI memakai warna itu.
- "Luma AI bisnis ini belum tersambung. Minta Owner membuka menu AI Connect sekali.": Owner belum pernah membuka AI
  Connect.
- "Konten sedang dibuat AI": tunggu sampai selesai sebelum mengubah, membuat ulang, atau meninjau.
- Gagal dengan "AI tidak berhasil ..., silakan buat ulang": klik buat ulang. Bila berulang, cek akun AI di AI Connect.
- Konten **Sedang Dibuat** lebih dari 2,5 jam otomatis dianggap gagal (server terputus).
- Gambar kadang dibuat dua kali: AI memeriksa hasilnya dan mengulang sekali bila ada teks, harga, atau produk yang salah.
  Tetap periksa gambar sebelum disetujui.
- Gambar tidak memuat logo halal resmi. Bila catatan brief meminta, yang ditulis hanya kata "Halal".
- Menghapus konten membatalkan tayang yang belum jalan ("Konten dihapus sebelum jam tayang").

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buat konten (masuk antrean) | `POST /api/marketing-contents/generate` | `marketing-contents/service.ts` `generateContentService` |
| Unggah gambar jadi (form-data) | `POST /api/marketing-contents/upload` | `marketing-contents/upload.ts` `uploadContentService` |
| Pilihan pembuat selain AI Luma | `GET /api/marketing-contents/makers` | `getContentMakersService` |
| Brief untuk dikerjakan manual (`prompt`, `attachments`) | `GET /api/marketing-contents/{id}/brief` | `marketing-contents/manual.ts` `getManualBriefService` |
| Simpan hasil manual (form-data `images`, `caption`) | `POST /api/marketing-contents/{id}/result` | `submitManualContentService` |
| Daftar (`company_id`, `status` dipisah koma, `platform_id`, `category_id`, `brief_id`, `schedule_id`) | `GET /api/marketing-contents` | `getAllContentsService` |
| Detail | `GET /api/marketing-contents/{id}` | `getContentByIdService` |
| Ubah caption | `PUT /api/marketing-contents/{id}` | `updateContentService` |
| Setujui / tolak | `POST /api/marketing-contents/{id}/approve` / `/reject` | `reviewContentService` |
| Buat ulang | `POST /api/marketing-contents/{id}/regenerate` | `regenerateContentService` |
| Lanjutkan video atau slide | `POST /api/marketing-contents/{id}/resume` | `resumeContentService` |
| Ubah adegan (`on_screen_text`, `dialog`, `music_level`) | `PUT /api/marketing-contents/{id}/scenes/{sceneId}` | `updateSceneService` |
| Buat ulang satu adegan | `POST /api/marketing-contents/{id}/scenes/{sceneId}/regenerate` | `regenerateSceneService` |
| Hapus | `DELETE /api/marketing-contents/{id}` | `deleteContentService` |
| Panggil AI milik Owner dan ambil alih (otomatis) | worker `marketing-content-maker`, tiap 10 detik | `worker/marketing-contents/maker-worker.ts` |
| Proses antrean (otomatis) | worker `marketing-content-generation`, tiap 5 detik | `worker/marketing-contents/worker.ts`, `marketing-contents/generator.ts` |

## Input (buat)

| Field | Wajib | Aturan |
|---|---|---|
| `brief_id` | Ya | brief milik usaha, aktif, punya warna brand |
| `account_ids` | Ya | daftar akun sosial media usaha yang aktif, minimal 1 (ada batas maksimal) |
| `category_id` / `category_name` | Ya (salah satu) | kategori aktif; nama baru tersimpan otomatis bila punya akses menu **Kategori Konten** |
| `prompt` | Tidak | maks. 2000 karakter; kosong = AI mengusulkan ide |
| `reference_asset_ids` | Tidak | maks. 3 aset Pustaka Aset milik usaha; video harus punya pratinjau |
| `media_type` | Tidak | `image` (bawaan) / `carousel` (slide) / `story` / `video` |
| `slide_count` | Tidak (slide) | 3 (bawaan), 4, atau 5 |
| `duration_sec` | Video | 30, 45, atau 60 |
| `story_template` | Tidak (video) | `product_showcase` (bawaan) / `drama_dialog` |
| `with_text_overlay`, `with_music` | Tidak (video) | bawaan `true` |
| `mcp_connection_id` | Tidak | AI milik Owner dari `/marketing-contents/makers`; bukan untuk video |
| `is_manual` | Tidak | `true` = gambarnya diunggah sendiri; bukan untuk video |
| `publish_at` | Tidak | ISO; tidak lewat (toleransi 1 menit), maks. 60 hari |

## Input (unggah, form-data)

| Field | Wajib | Aturan |
|---|---|---|
| `images` | Ya | 1 sampai 10 file JPG/PNG/WEBP, maks. 10 MB per file; urutannya = urutan tayang |
| `placement` | Ya | `feed` (Postingan; lebih dari satu gambar = `carousel`) / `story` (satu konten per gambar) |
| `account_ids[]` | Ya | akun aktif cabang itu, minimal 1 |
| `caption` | Tidak | maks. 2200 karakter; diabaikan untuk Story |
| `publish_at` | Tidak | sama seperti di atas; kosong = segera |
| `company_id` | Tidak | cabang; harus cabang yang boleh diakses |

## Alur

1. Validasi brief, akun, kategori, perintah, referensi, media, waktu tayang. Peminta bukan Owner: usaha harus sudah
   punya secret key middleware.
2. Kelompokkan akun per platform → satu konten per platform (`status = queued`, format mengikuti platform dan jenis
   media, `brief_version` dicatat), referensi disimpan berurutan, satu tayang per akun (`scheduled_at` = waktu tayang
   atau sekarang).
3. Worker (tiap 5 detik, satu per satu): tandai konten `generating` > 150 menit sebagai gagal; ambil antrean berikutnya.
4. Proses satu konten lewat middleware (`X-API-Key` usaha):
   - evaluasi hasil postingan sebelumnya → `evaluation` (chat; `marketing-contents/evaluation.ts`). Gagal atau data kurang =
     dilewati. Buat ulang mengevaluasi lagi, lanjutkan memakai yang sudah ada;
   - tanpa perintah → AI mengusulkan ide (chat) dari brief, evaluasi, ide sebelumnya, dan momen (`marketing-contents/moments.ts`);
   - gambar: AI membaca referensi → catatan gaya + prompt gambar (warna dari brief); gambar dibuat via
     `/v1/images/edits` bila brief punya foto produk/logo (tampil apa adanya), selain itu `/v1/images/generations`;
     gambar jadi lalu diperiksa (rasio, ejaan, harga, klaim, segel halal karangan, keaslian produk); yang bermasalah dibuat
     ulang satu kali dan yang masalahnya paling sedikit dipakai (`marketing-contents/image-review.ts`);
   - slide: semua slide dirancang sekaligus, lalu gambarnya dibuat satu per satu dan langsung disimpan di `slides`; slide 2 dan
     seterusnya dibuat dengan melihat slide 1 supaya satu gaya (`marketing-contents/carousel.ts`);
   - Story: satu gambar 1080×1920, tanpa caption;
   - video: AI menyusun storyboard sekali (panduan tokoh dan gaya, suasana musik, adegan) ke `marketing_content_scenes`; tiap
     adegan dibuat berurutan lewat `/v1/videos/generations` (Veo; foto produk hanya di adegan produk) dan langsung disimpan;
     backsound dibuat sekali lewat `/v1/music/generations` (gagal = video jadi tanpa musik); klip disambung, diberi teks layar
     dan musik, lalu dibuatkan pratinjau (butuh ffmpeg);
   - caption ditulis terpisah dari brief + kategori (maks. 2200 karakter).
5. Simpan file hasil (`files` `ref_type = FILE_MARKETING_CONTENT`), ganti hasil lama; status `approved` (semua akun
   otomatis) atau `draft`.
6. Setujui: tayang yang menunggu persetujuan dilanjutkan. Buat ulang: kembali `queued`, hasil lama diganti setelah hasil
   baru jadi.
7. Unggah: gambar disesuaikan (JPEG, kanvas feed 4:5 sampai 1.91:1 atau Story 9:16, `marketing-contents/canvas.ts`), satu konten
   per platform (Story: per gambar, jam tayang berjarak 1 detik) dengan status `approved`, `brief_id` dan `category_id` kosong.
8. Dibuat AI milik Owner: permintaan yang terkumpul disampaikan dalam satu panggilan. AI Luma mengambil alih bila panggilannya
   gagal, 2 jam tanpa hasil, atau 45 menit tanpa hasil saat jam tayangnya kurang dari 3 jam lagi. AI yang hanya disuruh lewat
   chat baru diambil alih saat jam tayangnya kurang dari 3 jam lagi.
9. Manual: gambar disesuaikan ke ukuran formatnya, lalu alurnya sama dengan hasil AI (akun otomatis langsung `approved`, akun manual
   `draft`). AI Luma mengambil alih sejam sebelum jam tayang.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Brief kosong / tidak ada / nonaktif | `Validasi gagal` + `Brief wajib dipilih` / `Brief tidak ditemukan` / `Brief <brand> sedang nonaktif` | 400 | `marketing-contents/service.ts` |
| 2 | Brief tanpa warna | `Validasi gagal` + `Isi Warna Brand di brief <brand> dulu: gambar AI memakai warna itu` | 400 | idem |
| 3 | Akun kosong / tidak ada / nonaktif | `Validasi gagal` + `Pilih minimal satu akun sosial media yang boleh menayangkan konten ini` / `Sebagian akun sosial media tidak ditemukan` / `Akun <nama> sedang dinonaktifkan` / `Maksimal <n> akun` | 400 | `marketing-publications/service.ts` |
| 4 | Kategori | `Validasi gagal` + `Kategori wajib dipilih` / `Kategori tidak ditemukan` / `Kategori "<nama>" sedang nonaktif` / `Kategori "<nama>" belum ada. Pilih dari daftar, atau minta akses menu Kategori Konten.` | 400 | `marketing-content-categories/service.ts` |
| 5 | Perintah | `Validasi gagal` + `Perintah untuk AI wajib diisi` (buat ulang) / `Maksimal 2000 karakter` | 400 | `marketing-contents/service.ts` |
| 6 | Referensi | `Validasi gagal` + `Referensi harus berupa daftar id aset` / `Maksimal 3 referensi` / `Sebagian aset referensi tidak ditemukan` / `Video <nama> belum punya pratinjau, unggah ulang videonya untuk dipakai sebagai referensi` | 400 | idem |
| 7 | Media | `Validasi gagal` + `Jenis konten harus gambar, slide, Story, atau video` / `Jumlah slide harus 3, 4, 5` / `Durasi video harus 30, 45, 60 detik` / `Template cerita harus drama dialog atau showcase produk` | 400 | `marketing-contents/formats.ts` |
| 8 | Waktu tayang | `Validasi gagal` + `Waktu tayang tidak valid` / `Waktu tayang sudah lewat, pilih waktu yang akan datang` / `Waktu tayang maksimal 60 hari ke depan` | 400 | `marketing-contents/targets.ts` |
| 9 | AI belum tersambung (bukan Owner) | `Validasi gagal` + `Luma AI bisnis ini belum tersambung. Minta Owner membuka menu AI Connect sekali.` | 400 | idem |
| 10 | Konten tidak ada | `Konten tidak ditemukan` | 404 | idem |
| 11 | Sedang dibuat | `Konten sedang dibuat AI` (field `status`: `Tunggu sampai AI selesai membuat konten ini`) | 409 | idem |
| 12 | Ubah caption konten gagal | `Validasi gagal` + `Konten gagal dibuat, buat ulang dulu` | 400 | idem |
| 13 | Caption | `Validasi gagal` + `Caption harus berupa teks` / `Caption wajib diisi` / `Maksimal 2200 karakter` | 400 | idem |
| 14 | Tinjau sebelum selesai | `Konten belum siap ditinjau` (field `status`: `Hanya konten yang sudah selesai dibuat yang bisa disetujui atau ditolak`) | 409 | idem |
| 15 | Filter status salah | `Validasi gagal` + `Status "<nilai>" tidak dikenal` | 400 | idem |
| 16 | Lanjutkan / ubah adegan pada jenis konten lain | `Validasi gagal` + `Hanya konten video dan slide yang bisa dilanjutkan` / `Hanya konten video yang punya adegan` | 400 | idem |
| 17 | Adegan tidak ada | `Adegan tidak ditemukan` | 404 | idem |
| 18 | Isi adegan salah | `Validasi gagal` + `Maksimal 150 karakter` (teks layar) / `Maksimal 300 karakter` (dialog) / `Tingkat backsound harus penuh, pelan, atau tanpa musik` | 400 | idem |
| 19 | Role tanpa menu Konten | `Role Anda tidak punya akses ke menu ini` | 403 | `middlewares/require-menu.ts` |
| 20 | Slide/Story ke akun TikTok Otomatis | `Validasi gagal` + `Slide dan Story belum bisa diposting ke TikTok. Hapus centang akun <nama>` | 400 | `marketing-contents/targets.ts` |
| 21 | Unggah: isian | `Validasi gagal` + `Pilih Postingan atau Story` / `Pilih minimal satu gambar` / `Gambar ke-<n> tidak bisa dibaca, pilih file lain` | 400 | `marketing-contents/upload.ts` |
| 22 | Buat ulang / lanjutkan konten unggahan | `Validasi gagal` + `Konten ini diunggah sendiri. Untuk mengganti gambarnya, hapus lalu unggah lagi.` | 400 | `marketing-contents/service.ts` |
| 23 | Pembuat | `Validasi gagal` + `Video hanya bisa dibuat AI Luma` / `AI ini belum boleh membuat konten. Pilih Baca & ubah untuk Pemasaran di menu Luma MCP.` | 400 | `mcp-connections/callback.ts` |
| 24 | Hasil manual | `Validasi gagal` + `Pilih gambarnya dulu` / `Konten ini butuh <n> gambar, yang dikirim <n>` / `Caption wajib diisi` | 400 | `marketing-contents/manual.ts`, `result.ts` |
| 25 | Hasil manual untuk konten yang tidak menunggu | `Konten ini tidak menunggu gambar` (field `status`: `Gambarnya sudah ada, atau sedang dibuat AI Luma`) | 409 | `marketing-contents/manual.ts` |

Kegagalan saat diproses worker (disimpan di `error`, status `failed`): `Brief konten ini sudah dihapus`,
`AI tidak berhasil mengusulkan ide konten, silakan buat ulang`, `AI tidak berhasil menyusun rancangan gambar, silakan
buat ulang`, `AI tidak berhasil menyusun rancangan slide, silakan buat ulang`,
`Slide <n> gagal dibuat: <alasan>. Slide yang sudah jadi tetap tersimpan; klik Lanjutkan untuk membuat sisanya.`,
`AI tidak berhasil menyusun storyboard video, silakan buat ulang`,
`Adegan <n> (<judul>) gagal dibuat: <alasan>. Adegan yang sudah jadi tetap tersimpan; klik Lanjutkan untuk membuat sisanya.`, `AI tidak mengembalikan jawaban`,
`AI tidak mengembalikan gambar`, `Gambar hasil AI gagal diunduh`, `Data dari layanan gambar bukan gambar`,
`AI tidak mengembalikan video`, `ffmpeg belum terpasang di server, video tidak bisa diproses`, dan semua error AI Connect
(mis. `Secret key middleware ditolak`, `Middleware AI tidak merespons, silakan coba lagi`). Sumber:
`marketing-contents/generator.ts`, `clients/middleware-ai.ts`, `marketing-publications/video.ts`.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `marketing_contents` | `status` | — → `queued` → `generating` → `draft` / `approved` / `failed` | Buat, worker |
| `marketing_contents` | `status` | — → `approved` | Unggah |
| `marketing_contents` | `status` | `draft`/`approved`/`rejected` → `approved`/`rejected` | Tinjau |
| `marketing_contents` | `status` | → `queued` | Buat ulang |
| `marketing_contents` | `status` | `generating` > 150 menit → `failed` | Worker |
| `marketing_content_scenes` | `status` | `pending` → `generating` → `done` / `failed` | Worker |
| `marketing_contents` | `status` | → `queued` | Lanjutkan, ubah adegan, buat ulang adegan |
| `marketing_publications` | baris baru per akun | — → `pending` | Buat |
| `marketing_publications` | menunggu → lanjut | | Setujui |
| `marketing_publications` | → `skipped` | | Hapus konten sebelum tayang |

## Respons

`Konten masuk antrean AI` (201, daftar konten), `Konten berhasil diunggah` (201, daftar konten), `Gambar konten berhasil diunggah`, `Berhasil mengambil brief konten`, `Berhasil mengambil pembuat konten`, `Berhasil mengambil data konten` (+ `count_by_status`),
`Berhasil mengambil detail konten`, `Caption berhasil disimpan`, pesan setujui/tolak, `Konten masuk antrean AI lagi`,
`Pembuatan konten dilanjutkan`, `Adegan diubah, video disusun ulang`, `Adegan dibuat ulang`,
`Konten berhasil dihapus`.

## Data yang dicek

`marketing_contents` (`brief_id` kosong = diunggah sendiri; `mcp_connection_id` = dibuat AI milik Owner, `mcp_called_at`; `is_manual`; `slide_count`, `slides`; `owner_id`, `company_id`, `brief_id`, `brief_version`, `platform_id`, `format_id`, `category_id`, `prompt`,
`media_type`, `duration_sec`, `story_template`, `with_text_overlay`, `with_music`, `status`, `error`, `result_url`, `thumbnail_url`, `caption`, `scheduled_at`,
`reviewed_by`), `marketing_content_scenes` (adegan video: `position`, `status`, `error`), `marketing_content_references`,
`marketing_publications` (`content_id`, `social_account_id`).

```relasi
Konten | membuka | /pemasaran/konten
Konten | memanggil | POST /api/marketing-contents/generate
Konten — tombol Unggah | memanggil | POST /api/marketing-contents/upload
Konten pemasaran | berisi | Slide
Konten — tombol Simpan Hasil | memanggil | POST /api/marketing-contents/{id}/result
Konten manual | dibedakan dengan | Unggah konten
Konten pemasaran | membutuhkan | Luma MCP
Slide | sama dengan | Carousel
Konten pemasaran | membutuhkan | Brief
Konten pemasaran | membutuhkan | Kategori konten
Konten pemasaran | membutuhkan | Akun sosial media
Konten pemasaran | membutuhkan | AI Connect
Konten pemasaran | memanggil | middleware-skill-mcp-9router-ai
Konten Antre | lalu | Konten Sedang Dibuat
Konten Sedang Dibuat | lalu | Konten Perlu Ditinjau
Konten Sedang Dibuat | lalu | Konten Disetujui
Konten Sedang Dibuat | lalu | Konten Gagal
Konten Perlu Ditinjau | lalu | Konten Disetujui
Konten Disetujui | lalu | Tayang konten
Konten sedang dibuat AI | ditolak bila | Aturan: konten yang sedang dibuat AI tidak bisa diubah
Isi Warna Brand di brief %s dulu: gambar AI memakai warna itu | ditolak bila | Aturan: brief wajib punya warna brand
Aturan: brief wajib punya warna brand | diatur di | Brief & Aset
Konten pemasaran | berisi | Adegan video
Konten — tombol Lanjutkan | memanggil | POST /api/marketing-contents/{id}/resume
Konten pemasaran | sama dengan | Konten AI
```
