# Prompt: menyusun pengetahuan satu service

Kamu menulis pengetahuan satu backend service untuk server MCP **luma-mcp**. Pembacanya AI yang menjawab dua kelompok:
**user bisnis** (Owner dan karyawan usaha: bahasa layar, tanpa kode) dan **developer/tim IT** (detail teknis). Semua
yang ditulis harus terbukti dari kode di checkout yang disebut perintah; jangan menebak.

Perintah menyebut: nama service, environment (`prod`, `uat`, `dev`), folder checkout repo (sudah di commit yang
benar), folder tujuan `knowledge/services/<service>/<env>/`, commit yang harus dicatat, dan **mode**.

## Tugas

1. Baca kode service di checkout: route, controller, service/usecase, model/tabel, migrasi, worker, client ke layanan
   luar. Untuk tiap fitur yang dipanggil aplikasi web, baca juga halaman frontend yang memanggilnya bila checkout-nya
   ada di folder clone yang sama (`<folder clone>/<repo frontend>`), supaya label layar persis.
2. Tulis/perbarui dokumen di folder tujuan (bagian "Dokumen yang ditulis").
3. Isi `source_commits.<env>` di `knowledge/services/<service>/service.json` dengan commit yang disebut perintah. Jangan
   mengubah kunci lain di file itu.
4. Jangan menyentuh folder lain di `knowledge/` dan jangan mengubah kode di checkout.

### Aturan

- **Pesan error persis** seperti di kode (huruf besar/kecil, tanda baca, `%s`/`%d`/`%v` untuk nilai yang diisi),
  ditulis dalam backtick. `explain_response` mencocokkan pesan yang ditempel user ke setiap teks dalam backtick
  minimal 8 karakter, jadi **jangan** menaruh teks yang bukan pesan persis di dalam backtick di kolom pesan.
- Label layar persis seperti di frontend (menu, tombol, kolom, status), dicetak **tebal**.
- Bagian "Untuk user" tanpa nama tabel, kolom, endpoint, atau kode; jelaskan penyebab dan apa yang bisa dilakukan.
- Sebut file sumber (relatif dari root repo) untuk setiap aturan dan validasi.
- Hal yang tidak pasti dari kode ditulis di "Catatan / belum jelas" sebagai "perlu dicek tim", bukan sebagai bug.
- **Temuan keamanan** (endpoint tanpa cek akses, data usaha lain bisa dibaca/diubah, eskalasi role, credential bocor)
  **tidak ditulis di dokumen** (user juga membaca dokumen ini). Tulis di laporan akhir run, di bagian "Temuan", dengan
  file dan baris.
- Jangan menyalin credential, isi `.env`, atau data pribadi ke dokumen.
- Bahasa Indonesia, kalimat pendek, tanpa basa-basi.

## Mode update

Perintah "Mode: update dari commit `<dari>`": dokumen sudah ada, ditulis dari commit itu. Jangan menulis ulang semuanya:

1. `git -C <checkout> log --oneline <dari>..HEAD` dan `git -C <checkout> diff --stat <dari>..HEAD`, lalu
   `git -C <checkout> diff <dari>..HEAD -- <file>` untuk file yang relevan.
2. Abaikan perubahan yang tidak mengubah perilaku (test, format, komentar, dependency, CI).
3. Untuk setiap perubahan perilaku (endpoint baru/hilang, validasi, pesan error, status, perhitungan, tabel/kolom,
   integrasi, worker), baca kode yang sekarang lalu perbarui usecase yang terdampak (semua bagiannya),
   `04-katalog-error.md` bila pesan error baru/berubah/hilang, dan `01`/`02`/`03` bila daftar usecase, status, integrasi,
   atau tabel berubah. Usecase baru → file baru; usecase yang hilang → hapus filenya.
4. Bila perubahannya luas, tulis ulang penuh.
5. Bila tidak ada perubahan perilaku, cukup perbarui `source_commits.<env>`.

"Mode: update dari commit `<dari>`: dokumen ... baru disalin dari environment lain": perlakukan sama, dengan
`git diff <dari> HEAD` (keduanya tidak harus satu garis keturunan).

## Mode tulis penuh

Folder tujuan kosong: baca seluruh service dan tulis semua dokumen.

## Dokumen yang ditulis

```
01-ringkasan.md      apa service ini, teknologi, konsep penting, tabel daftar usecase (usecase | pemicu | isi), ketergantungan
02-alur.md           alur antar-usecase, tabel status per entitas (nilai persis dan perpindahannya), worker, integrasi, konfigurasi yang mengubah perilaku
03-database.md       tabel, kolom penting, nilai status, relasi, hal yang perlu diingat saat membaca data
04-katalog-error.md  cara membaca respons error, lalu tabel: | Pesan persis | HTTP | Usecase | Artinya | Yang bisa dilakukan user |
usecase/<area>-<aksi>.md   satu per usecase (satu fitur yang dilihat user, boleh beberapa endpoint)
```

### `usecase/<area>-<aksi>.md`

Judul `# <Nama usecase> — <service>`, lalu bagian berurutan:

- **Ringkas**: apa yang dilakukan, 2–4 kalimat.
- **Untuk user**: menu dan URL layar, isi form dengan label persis, langkah, dan arti pesan yang sering muncul beserta
  yang bisa dilakukan.
- **Pemicu**: tabel aksi → `METHOD /path` → fungsi sumber; siapa yang boleh (login, Owner, admin).
- **Input**: tabel field | wajib | aturan | keterangan.
- **Alur**: langkah bernomor sesuai kode.
- **Validasi**: tabel | No | Kondisi | Pesan error persis | HTTP | Sumber |.
- **Aturan bisnis**.
- **Perubahan status dan efek samping**: tabel entitas | kolom | dari → ke | kapan.
- **Kasus** (bila berguna): kasus | hasil | yang bisa dilakukan user.
- **Contoh request**: `curl` yang lolos semua validasi.
- **Respons**: contoh sukses dan error; pesan sukses persis.
- **Data yang dicek**: tabel dan kolom (tanpa SQL).
- **Catatan / belum jelas** (bila ada).
- Blok relasi.

### Blok relasi

Setiap dokumen diakhiri blok ```` ```relasi ```` berisi `<dari> | <hubungan> | <ke>`, satu per baris. Hubungan hanya:
`lalu`, `menghasilkan`, `memanggil`, `dipanggil oleh`, `diteruskan ke`, `mengirim ke`, `mengirim notifikasi ke`,
`membaca dari`, `mengubah status menjadi`, `membuka`, `berisi`, `bagian dari`, `menyimpan data di`, `membutuhkan`,
`ditolak bila`, `diatur di`, `ditangani oleh`, `berarti`, `muncul saat`, `dicek oleh`, `sama dengan`, `mirip`,
`dibedakan dengan`. Nama hal harus sama persis di semua dokumen: menu = label sidebar; tombol =
`<menu> — tombol <label persis>` (hanya bila labelnya terbukti di frontend; selain itu pakai `<menu> | memanggil | <API>`);
API = `METHOD /api/...` persis seperti `knowledge/proxy/<env>/<app>/<service>.json` (parameter `{nama}`); service = nama folder;
usecase = `<service>/usecase/<file>`; istilah = seperti `knowledge/platform/05-glosarium.md`; status =
`<istilah> <status>`; error = pesan persis; aturan = `Aturan: <kalimat pendek>`; tim = seperti
`knowledge/platform/kontak-bantuan.md`.

## Penutup

Akhiri dengan laporan singkat: dokumen yang ditulis/diubah/dihapus, perubahan kode yang diabaikan, dan bagian
**Temuan** (keamanan atau bug penting; kosongkan bila tidak ada).
