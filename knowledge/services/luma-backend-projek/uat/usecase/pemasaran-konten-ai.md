# Konten pemasaran dibuat AI — luma-backend-projek

## Ringkas

Pengguna memesan konten (gambar atau video + caption) untuk akun sosial media terpilih. Konten masuk **antrean**;
worker membuatnya satu per satu lewat **Middleware AI** dengan secret key usaha (`ai-connect`), memakai brief brand,
kategori konten, dan gambar referensi. Satu konten dibuat per platform; satu **tayang** (publikasi) per akun. Hasil
langsung **Disetujui** bila semua akun tujuannya posting otomatis; bila ada akun manual, hasilnya **Perlu Ditinjau**.

Status konten (`status`, label layar):

| Nilai | Label | Arti |
|---|---|---|
| `queued` | Antre | menunggu worker |
| `generating` | Sedang Dibuat | AI sedang bekerja |
| `draft` | Perlu Ditinjau | selesai, menunggu disetujui/ditolak |
| `approved` | Disetujui | siap/akan ditayangkan |
| `rejected` | Ditolak | tidak akan dijadwalkan |
| `failed` | Gagal | AI gagal; `error` berisi alasannya |

## Untuk user

Menu **Pemasaran → Konten** (`/pemasaran/konten`). Tab **Semua**, **Diproses**, **Perlu Ditinjau**, **Disetujui**,
**Ditolak**, **Gagal**. Buat konten: pilih brief, akun yang boleh menayangkan (**Tayang di**), kategori (atau ketik
kategori baru), perintah untuk AI (contoh "Promo beli 2 gratis 1 sampai 31 Desember"; kosong = AI memilih ide), gambar
**Referensi** dari Pustaka Aset (maks. 3, gaya editing yang ditiru), jenis gambar/video (video 8, 16, atau 24 detik),
dan **Waktu tayang** (kosong = segera setelah jadi; maks. 60 hari ke depan). "Satu konten per platform. Kartunya
diperbarui sendiri saat gambar & caption siap."

Detail konten menampilkan **Gaya ditiru**, **Warna**, **Referensi**, **Jadwal**, **Dibuat**, **Ditinjau**. Aksi:
**Edit** caption, setujui, tolak, buat ulang (boleh ganti perintah), **Hapus**.

- "Isi Warna Brand di brief <brand> dulu": warna brand wajib, karena gambar AI memakai warna itu.
- "Luma AI bisnis ini belum tersambung. Minta Owner membuka menu AI Connect sekali.": Owner belum pernah membuka AI
  Connect.
- "Konten sedang dibuat AI": tunggu sampai selesai sebelum mengubah, membuat ulang, atau meninjau.
- Gagal dengan "AI tidak berhasil ..., silakan buat ulang": klik buat ulang. Bila berulang, cek akun AI di AI Connect.
- Konten **Sedang Dibuat** lebih dari 45 menit otomatis dianggap gagal (server terputus).
- Menghapus konten membatalkan tayang yang belum jalan ("Konten dihapus sebelum jam tayang").

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buat konten (masuk antrean) | `POST /api/marketing-contents/generate` | `marketing-contents/service.ts` `generateContentService` |
| Daftar (`status` dipisah koma, `platform_id`, `category_id`, `brief_id`, `schedule_id`) | `GET /api/marketing-contents` | `getAllContentsService` |
| Detail | `GET /api/marketing-contents/{id}` | `getContentByIdService` |
| Ubah caption | `PUT /api/marketing-contents/{id}` | `updateContentService` |
| Setujui / tolak | `POST /api/marketing-contents/{id}/approve` / `/reject` | `reviewContentService` |
| Buat ulang | `POST /api/marketing-contents/{id}/regenerate` | `regenerateContentService` |
| Hapus | `DELETE /api/marketing-contents/{id}` | `deleteContentService` |
| Proses antrean (otomatis) | worker `marketing-content-generation`, tiap 5 detik | `worker/marketing-contents/worker.ts`, `marketing-contents/generator.ts` |

## Input (buat)

| Field | Wajib | Aturan |
|---|---|---|
| `brief_id` | Ya | brief milik usaha, aktif, punya warna brand |
| `account_ids` | Ya | daftar akun sosial media usaha yang aktif, minimal 1 (ada batas maksimal) |
| `category_id` / `category_name` | Ya (salah satu) | kategori aktif; nama baru tersimpan otomatis bila punya akses menu **Kategori Konten** |
| `prompt` | Tidak | maks. 2000 karakter; kosong = AI mengusulkan ide |
| `reference_asset_ids` | Tidak | maks. 3 aset Pustaka Aset milik usaha; video harus punya pratinjau |
| `media_type` | Tidak | `image` (bawaan) / `video` |
| `duration_sec` | Video | 8, 16, atau 24 |
| `publish_at` | Tidak | ISO; tidak lewat (toleransi 1 menit), maks. 60 hari |

## Alur

1. Validasi brief, akun, kategori, perintah, referensi, media, waktu tayang. Peminta bukan Owner: usaha harus sudah
   punya secret key middleware.
2. Kelompokkan akun per platform → satu konten per platform (`status = queued`, format mengikuti platform dan jenis
   media, `brief_version` dicatat), referensi disimpan berurutan, satu tayang per akun (`scheduled_at` = waktu tayang
   atau sekarang).
3. Worker (tiap 5 detik, satu per satu): tandai konten `generating` > 45 menit sebagai gagal; ambil antrean berikutnya.
4. Proses satu konten lewat middleware (`X-API-Key` usaha):
   - tanpa perintah → AI mengusulkan ide (chat);
   - gambar: AI membaca referensi → catatan gaya + prompt gambar (warna dari brief); gambar dibuat via
     `/v1/images/edits` bila brief punya foto produk/logo (tampil apa adanya), selain itu `/v1/images/generations`;
   - video: AI menyusun adegan ±8 detik, tiap adegan dibuat lewat `/v1/videos/generations` (Veo, foto produk terlampir),
     klip disambung menjadi satu video vertikal + pratinjau (butuh ffmpeg);
   - caption ditulis terpisah dari brief + kategori (maks. 2200 karakter).
5. Simpan file hasil (`files` `ref_type = FILE_MARKETING_CONTENT`), ganti hasil lama; status `approved` (semua akun
   otomatis) atau `draft`.
6. Setujui: tayang yang menunggu persetujuan dilanjutkan. Buat ulang: kembali `queued`, hasil lama diganti setelah hasil
   baru jadi.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Brief kosong / tidak ada / nonaktif | `Validasi gagal` + `Brief wajib dipilih` / `Brief tidak ditemukan` / `Brief <brand> sedang nonaktif` | 400 | `marketing-contents/service.ts` |
| 2 | Brief tanpa warna | `Validasi gagal` + `Isi Warna Brand di brief <brand> dulu: gambar AI memakai warna itu` | 400 | idem |
| 3 | Akun kosong / tidak ada / nonaktif | `Validasi gagal` + `Pilih minimal satu akun sosial media yang boleh menayangkan konten ini` / `Sebagian akun sosial media tidak ditemukan` / `Akun <nama> sedang dinonaktifkan` / `Maksimal <n> akun` | 400 | `marketing-publications/service.ts` |
| 4 | Kategori | `Validasi gagal` + `Kategori wajib dipilih` / `Kategori tidak ditemukan` / `Kategori "<nama>" sedang nonaktif` / `Kategori "<nama>" belum ada. Pilih dari daftar, atau minta akses menu Kategori Konten.` | 400 | `marketing-content-categories/service.ts` |
| 5 | Perintah | `Validasi gagal` + `Perintah untuk AI wajib diisi` (buat ulang) / `Maksimal 2000 karakter` | 400 | `marketing-contents/service.ts` |
| 6 | Referensi | `Validasi gagal` + `Referensi harus berupa daftar id aset` / `Maksimal 3 referensi` / `Sebagian aset referensi tidak ditemukan` / `Video <nama> belum punya pratinjau, unggah ulang videonya untuk dipakai sebagai referensi` | 400 | idem |
| 7 | Media | `Validasi gagal` + `Jenis konten harus gambar atau video` / `Durasi video harus 8, 16, 24 detik` | 400 | `marketing-contents/formats.ts` |
| 8 | Waktu tayang | `Validasi gagal` + `Waktu tayang tidak valid` / `Waktu tayang sudah lewat, pilih waktu yang akan datang` / `Waktu tayang maksimal 60 hari ke depan` | 400 | `marketing-contents/service.ts` |
| 9 | AI belum tersambung (bukan Owner) | `Validasi gagal` + `Luma AI bisnis ini belum tersambung. Minta Owner membuka menu AI Connect sekali.` | 400 | idem |
| 10 | Konten tidak ada | `Konten tidak ditemukan` | 404 | idem |
| 11 | Sedang dibuat | `Konten sedang dibuat AI` (field `status`: `Tunggu sampai AI selesai membuat konten ini`) | 409 | idem |
| 12 | Ubah caption konten gagal | `Validasi gagal` + `Konten gagal dibuat, buat ulang dulu` | 400 | idem |
| 13 | Caption | `Validasi gagal` + `Caption harus berupa teks` / `Caption wajib diisi` / `Maksimal 2200 karakter` | 400 | idem |
| 14 | Tinjau sebelum selesai | `Konten belum siap ditinjau` (field `status`: `Hanya konten yang sudah selesai dibuat yang bisa disetujui atau ditolak`) | 409 | idem |
| 15 | Filter status salah | `Validasi gagal` + `Status "<nilai>" tidak dikenal` | 400 | idem |

Kegagalan saat diproses worker (disimpan di `error`, status `failed`): `Brief konten ini sudah dihapus`,
`AI tidak berhasil mengusulkan ide konten, silakan buat ulang`, `AI tidak berhasil menyusun rancangan gambar, silakan
buat ulang`, `AI tidak berhasil menyusun rancangan video, silakan buat ulang`, `AI tidak mengembalikan jawaban`,
`AI tidak mengembalikan gambar`, `Gambar hasil AI gagal diunduh`, `Data dari layanan gambar bukan gambar`,
`AI tidak mengembalikan video`, `ffmpeg belum terpasang di server, video tidak bisa diproses`, dan semua error AI Connect
(mis. `Secret key middleware ditolak`, `Middleware AI tidak merespons, silakan coba lagi`). Sumber:
`marketing-contents/generator.ts`, `clients/middleware-ai.ts`, `marketing-publications/video.ts`.

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `marketing_contents` | `status` | — → `queued` → `generating` → `draft` / `approved` / `failed` | Buat, worker |
| `marketing_contents` | `status` | `draft`/`approved`/`rejected` → `approved`/`rejected` | Tinjau |
| `marketing_contents` | `status` | → `queued` | Buat ulang |
| `marketing_contents` | `status` | `generating` > 45 menit → `failed` | Worker |
| `marketing_publications` | baris baru per akun | — → `pending` | Buat |
| `marketing_publications` | menunggu → lanjut | | Setujui |
| `marketing_publications` | → `skipped` | | Hapus konten sebelum tayang |

## Respons

`Konten masuk antrean AI` (201, daftar konten), `Berhasil mengambil data konten` (+ `count_by_status`),
`Berhasil mengambil detail konten`, `Caption berhasil disimpan`, pesan setujui/tolak, `Konten masuk antrean AI lagi`,
`Konten berhasil dihapus`.

## Data yang dicek

`marketing_contents` (`owner_id`, `brief_id`, `brief_version`, `platform_id`, `format_id`, `category_id`, `prompt`,
`media_type`, `duration_sec`, `status`, `error`, `result_url`, `thumbnail_url`, `caption`, `scheduled_at`,
`reviewed_by`), `marketing_content_references`, `marketing_publications` (`content_id`, `social_account_id`).

```relasi
Konten | membuka | /pemasaran/konten
Konten | memanggil | POST /api/marketing-contents/generate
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
Konten pemasaran | sama dengan | Konten AI
```
