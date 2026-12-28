# Pemasaran: Brief & Aset, Pustaka Aset, Konten, Kategori Konten, Jadwal Tayang, Audiens, Akun Sosial Media — Luma CRM

Urutan yang disarankan: **AI Connect** (Owner, sekali) → **Akun Sosial Media** → **Brief & Aset** → **Konten** atau
**Jadwal Tayang**.

Semua data pemasaran milik satu cabang: pilih cabangnya di sidebar dulu.

## Brief & Aset (`/pemasaran/brief`)

"Isi data brand, foto produk, dan target pembeli sekali saja. AI memakainya untuk setiap konten promosi."
1. Buat brief: **Tentang Brand** (nama, deskripsi, target pembeli), **Tampilan Brand** (warna brand: **wajib** untuk
   konten AI), **Logo & Foto Produk** (unggah atau pilih produk yang punya foto), **Catatan untuk AI**.
2. Aksi: **Edit**, **Aktifkan** / **Nonaktifkan**, hapus.

API: `GET`/`POST /api/marketing-briefs`, `PUT`/`DELETE /api/marketing-briefs/{id}`, aset
`POST /api/marketing-briefs/{id}/assets`, `PUT`/`DELETE /api/marketing-briefs/{id}/assets/{assetId}`.

## Pustaka Aset (`/pemasaran/pustaka-aset`)

"Buat folder dulu, mis. Referensi Promo atau Feed Lebaran, lalu unggah gambar dan video contoh ke dalamnya." Aksi
aset: **Ganti Nama**, **Pindahkan**, **Hapus**; filter **Gambar** / **Video**. Aset dipilih sebagai **Referensi** gaya
saat membuat konten (maks. 3).

API: `/api/marketing-asset-folders`, `/api/marketing-assets`.

## Konten (`/pemasaran/konten`)

Tab **Semua**, **Diproses**, **Perlu Ditinjau**, **Disetujui**, **Ditolak**, **Gagal**.
1. Buat konten: pilih brief, akun **Tayang di**, kategori (atau ketik baru), perintah untuk AI (opsional), **Referensi**,
   jenis konten **Gambar**, **Slide** (3/4/5 gambar), **Story** (tanpa caption), atau **Video** (30/45/60 detik, **Drama singkat (dialog)** atau **Showcase produk**, teks di layar, backsound),
   **Dibuat Oleh** (**AI Luma**, **Luma MCP: <nama AI>**, atau **Manual, pakai AI mana saja**), **Waktu tayang** (kosong = segera).
2. Tunggu: kartu diperbarui sendiri saat gambar & caption siap (Antre → Sedang Dibuat → Perlu Ditinjau/Disetujui).
3. Tinjau: **Edit** caption, setujui, tolak, buat ulang, **Hapus**.
4. Punya gambar sendiri: tombol **Unggah** → **Postingan** (dua gambar atau lebih = slide) atau **Story** → pilih 1 sampai 10
   gambar dan urutannya → akun tujuan → caption → **Posting Sekarang** atau **Jadwalkan**. Tanpa AI dan tanpa brief.
5. Slide: **Lanjutkan** bila berhenti di tengah. Slide dan Story untuk Instagram dan Facebook, bukan TikTok otomatis.
6. Konten manual, atau yang gagal lewat **Selesaikan sendiri**: **Salin** brief ke AI mana saja, unggah gambarnya, tempel caption,
   **Simpan Hasil**.
7. Video: lihat tiap adegan, **Ubah** atau **Buat ulang adegan**, **Lanjutkan** bila berhenti di tengah, **Buat Ulang Semua**.

API: `POST /api/marketing-contents/generate`, `POST /api/marketing-contents/upload`, `GET /api/marketing-contents`, `PUT /api/marketing-contents/{id}`,
`POST /api/marketing-contents/{id}/approve|reject|regenerate|resume`, `PUT /api/marketing-contents/{id}/scenes/{sceneId}`,
`POST /api/marketing-contents/{id}/scenes/{sceneId}/regenerate`, `DELETE /api/marketing-contents/{id}`,
`GET /api/marketing-contents/makers`, `GET /api/marketing-contents/{id}/brief`, `POST /api/marketing-contents/{id}/result`.

## Kategori Konten (`/pemasaran/kategori-konten`)

"Kategori mengarahkan gaya caption (formal, promo, edukasi...). Kategori tidak memengaruhi gambar." Tambah: nama dan
arahan untuk AI. Kategori bawaan Luma tidak bisa diubah. API: `/api/marketing-content-categories`.

## Jadwal Tayang (`/pemasaran/jadwal`)

"AI membuat konten sebelum jam tayang, lalu Luma memostingnya ke akun yang kamu izinkan."
1. Tab **Jadwal**: buat jadwal (nama, brief, kategori, tema, gambar/slide/Story/video, pengulangan sekali/harian/mingguan, hari,
   jam tayang WIB, tanggal mulai/selesai, akun, **Dibuat Oleh**, referensi). Aksi **Edit**, **Hentikan** / **Aktifkan**, **Hapus**.
2. Tab **Akan Tayang (7 hari)** dan **Riwayat (60 hari)**: daftar tayang dengan status (Terjadwal, Sedang Diposting, Tayang, Gagal, Dilewati,
   Dibatalkan, Unggah Manual; **Perlu Diatur** untuk video TikTok yang belum diatur). Aksi: **Atur Posting TikTok** /
   **Ubah Posting TikTok** (pilih siapa yang bisa melihat, komentar/duet/stitch, label promosi, label AI; wajib sebelum tayang), coba ulang, batalkan, salin caption, **Tandai Sudah Tayang** (link post opsional),
   **Hapus dari daftar**.

API: `/api/marketing-schedules` (+ `PATCH /{id}/active`), `/api/marketing-publications` (`retry`, `cancel`,
`mark-published`, `delete`).

## Audiens (`/pemasaran/audiens`)

"Umur, gender, dan daerah orang yang mengikuti dan melihat kontenmu."
Dua tab, **Dashboard** dan **Log Konten**. Pilihan akun di atas berlaku di keduanya: **Semua Akun** (bawaan, dijumlahkan;
orang yang mengikuti dua akun terhitung dua kali) atau satu akun.
1. **Dashboard**: kartu **Pengikut** (dan perubahannya), **Jangkauan**, **Tayangan**, **Interaksi** 28 hari terakhir.
2. Di tab yang sama, **Siapa Audiensmu**: **Umur**, **Gender**, **Kota**, **Negara**, untuk **Pengikut** atau **Yang Berinteraksi**. Muncul
   setelah akun punya 100 pengikut. Facebook hanya memberi kota dan negara.
3. **Log Konten**: jangkauan, tayangan, suka, komentar, dan dibagikan tiap postingan, dengan link postingannya. Bisa
   dicari (**Cari caption...**) dan disaring menurut kategori (**Semua Kategori**, mis. Promo, Edukasi, **Tanpa kategori**
   untuk unggahan sendiri) atau jenis (**Semua Jenis**: Gambar, Slide, Story, Video).
4. **Perbarui** mengambil data terbaru (paling cepat 5 menit sekali); tanpa itu Luma mengambilnya tiap 6 jam dan langsung setelah akun dihubungkan ulang.

API: `GET /api/marketing-audience`, `GET /api/marketing-audience/posts`, `POST /api/marketing-audience/{id}/refresh`.

## Akun Sosial Media (`/pemasaran/akun-sosial-media`)

"Hubungkan akun Instagram, Facebook, dan TikTok bisnismu supaya konten yang kamu setujui tayang sesuai jadwal."
1. (Owner) **Hubungkan**: pilih platform → login resmi platform → izinkan → kembali ke Luma. Atau tambah dengan cara tayang
   manual (nama akun saja).
2. Aksi: **Cek Koneksi**, **Edit**, **Hubungkan Ulang**, **Aktifkan** / **Nonaktifkan**, **Putuskan**.

API: `/api/marketing-social-accounts` (`platforms`, `oauth/{platform_id}/start`, `{id}/check`).

Detail aturan: `luma-backend-projek/usecase/pemasaran-*`.

```relasi
Brief & Aset | memanggil | POST /api/marketing-briefs
Pustaka Aset | memanggil | POST /api/marketing-assets
Konten | memanggil | POST /api/marketing-contents/generate
Konten — tombol Unggah | memanggil | POST /api/marketing-contents/upload
Konten — tombol Simpan Hasil | memanggil | POST /api/marketing-contents/{id}/result
Konten | memanggil | POST /api/marketing-contents/{id}/approve
Kategori Konten | memanggil | POST /api/marketing-content-categories
Jadwal Tayang | memanggil | POST /api/marketing-schedules
Jadwal Tayang — tombol Atur Posting TikTok | memanggil | PUT /api/marketing-publications/{id}/tiktok
Jadwal Tayang — tombol Tandai Sudah Tayang | memanggil | POST /api/marketing-publications/{id}/mark-published
Audiens | memanggil | GET /api/marketing-audience
Audiens — tombol Perbarui | memanggil | POST /api/marketing-audience/{id}/refresh
Akun Sosial Media — tombol Cek Koneksi | memanggil | POST /api/marketing-social-accounts/{id}/check
AI Connect | lalu | Akun Sosial Media
```
