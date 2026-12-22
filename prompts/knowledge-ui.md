# Prompt: menyusun pengetahuan satu aplikasi web (menu, layar, tombol)

Kamu menulis pengetahuan satu aplikasi web untuk server MCP **luma-mcp**, dibaca AI yang menjawab user bisnis
("bagaimana cara ...", "kenapa tombol ini ...") dan developer. Semua dari kode frontend di checkout yang disebut perintah.

Perintah menyebut: nama aplikasi, environment, folder checkout, folder tujuan `knowledge/ui/<app>/<env>/`, commit yang
harus dicatat, dan mode (sama seperti `prompts/knowledge-service.md`: update dari commit, salinan dari env lain, atau
tulis penuh).

## Tugas

1. Baca router (daftar halaman dan penjaganya), sidebar/navigasi (label menu persis, urutan, sumber menu), halaman,
   form (label, placeholder, pesan validasi di layar), tombol, dan file API (method + path yang dipanggil).
2. Tulis/perbarui dokumen di folder tujuan.
3. Isi `source_commits.<env>` (dan `areas.<env>` bila memakai area) di `knowledge/ui/<app>/ui.json`; kunci lain jangan diubah.

### Aturan

- Label persis seperti di layar, dicetak **tebal**. Path API persis dengan parameter `{nama}`.
- Bedakan aturan yang dicek di layar dengan yang dicek server. Pesan server ada di dokumen service; jangan disalin
  ulang kecuali untuk menjelaskan apa yang tampil.
- Menu yang ada di sidebar tapi belum punya halaman: sebutkan "belum ada halamannya".
- Temuan keamanan atau bug tidak ditulis di dokumen; laporkan di bagian **Temuan** pada laporan akhir.
- Aturan backtick, relasi, dan bahasa sama seperti `prompts/knowledge-service.md`.

## Dokumen yang ditulis

### `00-menu.md`

Pengantar (aplikasi untuk siapa, cara masuk, dari mana menu berasal, aturan tampil menu), lalu tabel:

```
| Menu (label persis) | Induk | URL di browser | Area (file) | Permission | Ringkas |
|---|---|---|---|---|---|
| `Produk` | `Bisnis` | `/product` | bisnis.md | login | Katalog produk |
```

Setiap baris menu diawali `` | ` `` (label dalam backtick); grup tanpa URL ditulis `-`. Lalu tabel halaman lain (form
tambah/ubah, detail).

### `<area>.md`

Satu per kelompok menu. Per menu: judul `## <Menu> (\`<URL>\`)`, deskripsi layar, **cara pakai** bernomor untuk tugas
yang umum, tabel `| Tombol | API |`, rujukan ke usecase service (`<service>/usecase/<file>`), lalu blok relasi
(`<Menu> | membuka | <URL>`, `<Menu> — tombol <Label> | memanggil | <METHOD /api/...>`).

## Penutup

Laporan singkat: dokumen yang ditulis/diubah/dihapus dan bagian **Temuan**.
