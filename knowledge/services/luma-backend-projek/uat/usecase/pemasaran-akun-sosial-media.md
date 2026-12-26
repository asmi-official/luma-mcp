# Akun sosial media (Instagram, Facebook, TikTok) — luma-backend-projek

## Ringkas

Usaha menghubungkan akun sosial media tempat konten pemasaran ditayangkan. Dua cara tayang (`publish_mode`):

- **api** (posting otomatis): Luma memegang access token (terenkripsi) dan memposting sendiri. Dihubungkan lewat login
  resmi platform (tombol **Hubungkan**, OAuth) atau dengan menempel token.
- **manual**: tanpa token; Luma menyiapkan konten, pengguna mengunggah sendiri.

Platform berasal dari master `flex_params` `SOCIAL_PLATFORMS`. Posting otomatis didukung untuk `instagram`,
`facebook` (Halaman), dan `tiktok`. Token diperpanjang otomatis oleh worker (tiap 15 menit).

## Untuk user

Menu **Pemasaran → Akun Sosial Media** (`/pemasaran/akun-sosial-media`): "Hubungkan akun Instagram, Facebook, dan TikTok
bisnismu supaya konten yang kamu setujui tayang sesuai jadwal." Ringkasan akun terhubung dan **Perlu Perhatian** ("Perlu
dihubungkan ulang"). Pencarian "Cari nama akun atau username...". Aksi per akun: **Cek Koneksi**, **Edit**,
**Hubungkan Ulang**, **Aktifkan** / **Nonaktifkan**, **Putuskan**.

- Akun milik satu cabang (cabang yang sedang dipilih saat **Hubungkan**); akun yang sama tidak bisa dua kali di cabang itu.
- Hanya **Owner** yang bisa menambah, mengubah, mengecek, atau memutus akun; karyawan hanya melihat daftar.
- "Login <platform> belum disiapkan. Hubungi admin Luma.": App ID/secret platform belum diisi di server.
- "Sesi login sudah kedaluwarsa": jeda login lebih dari 10 menit; ulangi dari tombol Hubungkan.
- "Akun sudah terhubung": akun itu sudah ada di daftar; gunakan Hubungkan Ulang.
- "Token ini milik akun pribadi, bukan Halaman Facebook": untuk Facebook pakai token Halaman (Page access token).
- Status **expired** / "Perlu dihubungkan ulang": token habis dan tidak bisa diperpanjang; klik **Hubungkan Ulang**.
  TikTok token berlaku ±24 jam (diperpanjang 2 jam sebelum habis); Instagram & Facebook ±60 hari (diperpanjang 7 hari
  sebelumnya).

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Daftar platform + kemampuan (`can_connect`, `can_auto_post`) | `GET /api/marketing-social-accounts/platforms` | `getSocialPlatformsService` |
| Mulai login resmi | `GET /api/marketing-social-accounts/oauth/{platform_id}/start` | `startSocialOAuthService` |
| Callback login (dari platform, tanpa login Luma) | `GET /api/marketing-social-accounts/oauth/{platform}/callback` | `completeSocialOAuthService` |
| Tambah (token atau manual) | `POST /api/marketing-social-accounts` | `createSocialAccountService` |
| Daftar (`search`, ringkasan) | `GET /api/marketing-social-accounts` | `getAllSocialAccountsService` |
| Detail | `GET /api/marketing-social-accounts/{id}` | `getSocialAccountByIdService` |
| Ubah | `PUT /api/marketing-social-accounts/{id}` | `updateSocialAccountService` |
| Hapus | `DELETE /api/marketing-social-accounts/{id}` | `deleteSocialAccountService` |
| Cek koneksi | `POST /api/marketing-social-accounts/{id}/check` | `checkSocialAccountService` |
| Perpanjang token (otomatis) | worker `social-token-refresh`, tiap 15 menit | `worker/marketing-social-accounts/worker.ts` |

Sumber utama: `marketing-social-accounts/service.ts`, `clients/social-media.ts`, `clients/meta.ts`, `clients/tiktok.ts`.

## Input (tambah)

| Field | Wajib | Keterangan |
|---|---|---|
| `platform_id` | Ya | `flex_params` `SOCIAL_PLATFORMS` yang aktif |
| `publish_mode` | Tidak | `api` / `manual`; kosong → `api` bila ada token, selain itu `manual` |
| `account_name` | Ya bila manual | nama akun (contoh "Luma Coffee") |
| `username` | Tidak | contoh "lumacoffee" |
| `access_token` | Ya bila api | |
| `refresh_token` | Tidak | |
| `token_expires_at` | Tidak | ISO 8601, "Bila diketahui dari halaman developer" |
| `is_active` | Tidak | default true |

## Alur

1. Hanya Owner (kecuali melihat). Platform harus ada, bertipe `SOCIAL_PLATFORMS`, aktif.
2. Manual: simpan nama/username saja.
3. Api: platform harus didukung posting otomatis; token disimpan terenkripsi lalu **dites** (membaca profil; bila ada
   refresh token, dicoba diperpanjang sekali); akun yang sama di usaha yang sama ditolak. Gagal → semua dibatalkan.
   Berhasil → profil (nama, username, avatar, id eksternal) diisi dari platform, status `connected`.
4. Login resmi: state bertanda tangan berlaku 10 menit; callback menukar code menjadi token jangka panjang; setiap akun
   yang diizinkan (Facebook: tiap Halaman yang dicentang) dites lalu dibuat baru atau diperbarui (Hubungkan Ulang).
   Alamat callback: `OAUTH_REDIRECT_BASE_URL` (atau `BASE_URL`) + `/api/marketing-social-accounts/oauth/<platform>/callback`
   (Instagram & TikTok wajib HTTPS).
5. Cek koneksi: gagal tidak dibatalkan; status disimpan `expired` dengan `last_error`.
6. Sebelum memposting, token yang habis dalam 5 menit diperpanjang dulu; akun nonaktif, manual, atau tidak `connected`
   ditolak.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Bukan Owner | `Hanya Owner yang dapat mengatur akun sosial media` | 403 | `marketing-social-accounts/service.ts` |
| 2 | Platform kosong / tidak aktif | `Validasi gagal` + `Platform wajib dipilih` / `Platform tidak ditemukan atau tidak aktif` | 400 | idem |
| 3 | Cara tayang salah | `Validasi gagal` + `Cara tayang harus salah satu dari: api, manual` | 400 | idem |
| 4 | Tanggal token salah | `Validasi gagal` + `Tanggal berlaku token tidak valid (format ISO 8601)` | 400 | idem |
| 5 | Platform belum didukung posting otomatis | `Validasi gagal` + `Posting otomatis ke <platform> belum didukung, pilih cara tayang manual` | 400 | idem |
| 6 | Manual tanpa nama | `Validasi gagal` + `Nama akun wajib diisi` / `Nama akun tidak boleh kosong` (ubah) | 400 | idem |
| 7 | Api tanpa token | `Validasi gagal` + `Access token wajib diisi untuk posting otomatis` | 400 | idem |
| 8 | Akun sama sudah ada | `Akun sudah terhubung` (field `access_token`: `Akun <nama> sudah terhubung sebelumnya`) | 409 | idem |
| 9 | Token ditolak platform | `Koneksi akun gagal` + pesan platform (TikTok: `TikTok menolak token: <pesan>`) | 400 | `clients/meta.ts`, `clients/tiktok.ts` |
| 10 | Token pribadi untuk Facebook | `Koneksi akun gagal` + `Token ini milik akun pribadi, bukan Halaman Facebook. Gunakan token Halaman (Page access token).` | 400 | `clients/meta.ts` |
| 11 | Akun tidak ada | `Akun sosial media tidak ditemukan` | 404 | `marketing-social-accounts/service.ts` |
| 12 | Cek akun manual | `Akun ini memakai cara tayang manual, tidak ada koneksi yang bisa dicek` | 400 | idem |
| 13 | Login resmi tidak ada untuk platform | `Login <platform> belum tersedia, tambahkan akun dengan cara tayang manual` | 400 | idem |
| 14 | App ID/secret belum diisi | `Login <platform> belum disiapkan. Hubungi admin Luma.` | 400 | idem |
| 15 | State kedaluwarsa/rusak | `Sesi login sudah kedaluwarsa, ulangi dari tombol Hubungkan di Luma` | 400 | idem |
| 16 | Pengguna menolak izin | `Login dibatalkan atau tidak diizinkan` | 400 | idem |
| 17 | Platform callback beda | `Platform login tidak cocok, ulangi dari tombol Hubungkan di Luma` | 400 | idem |
| 18 | Penukaran code gagal | `Login Instagram gagal` / `Login Facebook gagal` / `Login TikTok gagal` + pesan platform | 400 | `clients/meta.ts`, `clients/tiktok.ts` |
| 19 | Saat posting: akun nonaktif / manual / perlu login ulang | `Akun sosial media sedang dinonaktifkan` / `Akun ini memakai cara tayang manual` / `Akun sosial media perlu dihubungkan ulang` | 400 | idem |

## Perubahan status dan efek samping

| Entitas | Kolom | Dari → Ke | Kapan |
|---|---|---|---|
| `marketing_social_accounts` | `status` | → `connected` | Tambah/ubah/hubungkan ulang/cek berhasil, perpanjang token berhasil |
| `marketing_social_accounts` | `status`, `last_error` | → `expired` | Cek gagal; token habis dan tidak bisa diperpanjang |
| `marketing_social_accounts` | token terenkripsi, `token_expires_at` | diperbarui | Perpanjang token |

## Data yang dicek

`marketing_social_accounts` (`owner_id`, `platform_id`, `publish_mode`, `status`, `is_active`, `account_name`,
`username`, `external_id`, `token_expires_at`, `last_error`, `last_checked_at`), `flex_params` (`SOCIAL_PLATFORMS`).

```relasi
Akun Sosial Media | membuka | /pemasaran/akun-sosial-media
Akun Sosial Media — tombol Cek Koneksi | memanggil | POST /api/marketing-social-accounts/{id}/check
Akun Sosial Media — tombol Hubungkan Ulang | memanggil | GET /api/marketing-social-accounts/oauth/{platform_id}/start
Akun sosial media | membutuhkan | Platform sosial media
Platform sosial media | sama dengan | SOCIAL_PLATFORMS
luma-backend-projek | mengirim ke | Instagram
luma-backend-projek | mengirim ke | Facebook
luma-backend-projek | mengirim ke | TikTok
Akun sosial media perlu dihubungkan ulang | ditolak bila | Aturan: posting otomatis butuh akun connected
Aturan: posting otomatis butuh akun connected | diatur di | Akun Sosial Media
Hanya Owner yang dapat mengatur akun sosial media | ditolak bila | Aturan: hanya Owner yang mengatur akun sosial media
Cara tayang manual | dibedakan dengan | Posting otomatis
Jadwal Tayang | membutuhkan | Akun sosial media
```
