# Glosarium istilah Luma

Istilah yang dipakai di aplikasi dan dokumen, beserta sebutan lain untuk hal yang sama. Pencarian
(`search_service_docs`) menemukan bagian dokumen lewat sebutan mana pun, dan relasi (`explore`, `trace_path`)
memperlakukan semuanya sebagai satu hal. Kolom "Sama dengan" dipisah koma, hanya sebutan yang benar-benar berarti sama.

| Istilah | Sama dengan | Arti |
|---|---|---|
| Owner | Pemilik usaha, pemilik toko | Pendaftar utama sebuah usaha di Luma (role `Owner`); satu Owner = satu usaha |
| Company pusat | Pusat, kantor pusat, toko utama | Company yang dibuat saat registrasi (`company_cabang = false`) |
| Cabang | branch, outlet | Lokasi usaha selain pusat (`companies.company_cabang = true`) |
| Pengelola cabang | kepala cabang, manager cabang | Akun login yang dibuat dari form Cabang (`type_user = pengelola_cabang`) |
| Karyawan | pegawai, staff, employee | Data karyawan di menu Karyawan; bisa diberi akses login |
| Role Pengguna | role, peran, jabatan | Role buatan Owner beserta akses menunya (`ROLE_OWNER`) |
| Kode perusahaan | company_code, kode cabang | 4 karakter acak untuk nomor dokumen |
| SKU | kode produk | Nomor produk otomatis `PROD/<tahun>/<kode>/<urut>` |
| Kategori produk | kategori | Kategori untuk produk (`CATEGORY_OWNER`), dikelola di menu Kategori |
| Event Promo | Event & Promo, Promo & Event, promo, diskon | Promo diskon untuk produk dalam periode tertentu |
| Harga Spesial | special_price, harga khusus | Jenis promo dengan harga tetap |
| Penyesuaian stok | Inventory, inventori, stock adjustment | Catatan tambah/kurang stok per cabang (tidak mengubah stok produk) |
| Pengeluaran | Pembelian, belanja, purchase | Catatan belanja barang & biaya operasional (`PBL/...`) |
| Metode Pembayaran | metode bayar, payment method | Tunai, QRIS, Virtual Account yang diaktifkan usaha |
| Midtrans | payment gateway | Penyedia pembayaran untuk QRIS dan Virtual Account |
| Virtual Account | VA | Metode bayar transfer bank lewat Midtrans |
| Tunai | cash, bayar tunai | Metode bayar tanpa payment gateway |
| AI Connect | koneksi AI | Menu Luma untuk menyambungkan usaha ke Middleware AI dan akun AI |
| Middleware AI | middleware-skill-ai, middleware | Server AI di depan 9Router (`middleware-skill-mcp-9router-ai`) |
| 9Router | router AI | Router model AI milik user yang menjawab chat |
| Secret key user | secret key, msk key, API key middleware | Key `msk_...` dari halaman Profil web Middleware AI |
| Akun AI user | akun AI, akun Gemini | Akun layanan AI milik user (Gemini, ChatGPT, API OpenAI) untuk gambar/video/musik/chat cadangan |
| Brief | Brief brand, brief & aset | Data brand yang dibaca AI (nama, warna, target, logo, foto produk) |
| Pustaka Aset | aset pemasaran, aset referensi | Folder gambar/video contoh untuk referensi gaya |
| Kategori konten | gaya caption | Kategori yang mengarahkan gaya caption AI (`CONTENT_CATEGORIES`) |
| Konten pemasaran | Konten AI, konten promosi, postingan | Gambar/video + caption buatan AI |
| Tayang konten | Publikasi, tayang, posting | Satu jadwal posting konten ke satu akun sosial media |
| Jadwal tayang | jadwal posting, jadwal konten | Aturan berulang untuk membuat dan menayangkan konten |
| Akun sosial media | akun sosmed, social account | Akun Instagram/Facebook/TikTok usaha |
| Unggah Manual | tayang manual, cara tayang manual | Akun yang kontennya diunggah sendiri oleh pemilik |
| Posting otomatis | cara tayang otomatis, publish otomatis | Akun yang diposting Luma lewat API platform |
| Skill | skill middleware | Panduan (`SKILL.md`) yang disisipkan ke prompt chat |
| Context pack | profil bisnis | Fakta tetap yang selalu disisipkan ke chat |
| Catatan memori | memory note, catatan pengalaman | Pelajaran dari percakapan, disisipkan bila cocok |
| Server MCP | MCP, integrasi MCP | Layanan alat (Canva, dll.) yang dipakai model lewat middleware |
| MCP dari GitHub | pasang MCP, MCP install | Repo GitHub yang dijalankan sebagai server MCP di container |
```
