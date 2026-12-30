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
| Inventory | inventori, Inventory & GR, GR, goods receipt | Menu barang per cabang: stok masuk dan takaran produk (versi lama: penyesuaian stok). Nama barunya di layar **Inventory & GR**; GR (Goods Receipt) = barang diterima |
| Stok masuk | belanja stok, barang masuk, batch | Satu belanja barang/bahan per cabang beserta produk yang memakainya |
| Takaran produk | takaran, resep, bahan per produk | Jumlah barang yang terpakai untuk satu produk |
| Produksi | olah bahan, batch produksi | Pembuatan produk dari bahan Inventory sampai hasilnya masuk stok produk (`PRD/...`) |
| Cara Menyiapkan | made_to_order, dibuat saat dipesan, diproduksi dulu | Pilihan per produk: punya stok sendiri, atau bahannya langsung berkurang saat terjual |
| Transaksi | penjualan, order, transaksi kasir | Penjualan yang dibayar di Kasir |
| Omzet | total penjualan, pendapatan kotor | Jumlah total transaksi lunas |
| Kasir | POS, point of sale | Menu untuk menjual produk |
| Chat AI | Analis AI, tanya AI | Tanya jawab Owner dengan AI tentang usahanya |
| Luma MCP | sambungan AI, konektor Luma | Cara Owner menyambungkan Claude/ChatGPT/Gemini miliknya ke data Luma |
| API integrasi | x-api-key, API key, open API, integrasi aplikasi | Cara Owner menghubungkan aplikasi luar ke data Luma, di halaman Profil |
| Key uji coba | sandbox, usaha contoh, `luma_test_` | Key API integrasi yang hanya membuka salinan sebagian usaha Owner, untuk developer mencoba |
| Bantuan & Feedback | Bantuan & Masukan, feedback, laporan masalah | Laporan dan masukan ke tim Luma |
| Pengeluaran | Pembelian, belanja, purchase | Catatan belanja barang & biaya operasional (`PBL/...`) |
| Purchase Order | PO, pesanan pembelian, pesan bahan | Pesanan bahan sebuah cabang ke supplier (`PO/...`) |
| DP | uang muka, down payment, panjar | Sebagian uang yang dibayar sebelum pesanan dikerjakan; sisanya dibayar sebelum dikirim atau setelah diterima |
| Tempo | bayar tempo, TOP, term of payment, kredit | Barang diterima dulu, dibayar paling lambat di tanggal jatuh tempo |
| Piutang | tagihan customer, bon customer | Uang Sales Order yang belum dibayar customer, di menu Hutang Piutang |
| Hutang | utang, hutang supplier | Uang Purchase Order yang belum dibayar ke supplier, di menu Hutang Piutang |
| Batas hutang | limit kredit, plafon, credit limit | Paling banyak seorang customer boleh berhutang, diatur Owner |
| Surat Promo | promo supplier, promo partai, PRM | Promo atau bonus untuk Sales Order (`PRM/...`) yang disetujui supplier dulu, dibuat di menu Debit & Credit Note |
| Kesepakatan harga | harga sepakat, HRG | Harga beli yang disetujui supplier untuk satu masa (`HRG/...`); terisi sendiri di PO |
| Kesepakatan biaya | biaya ditanggung supplier, BYA | Biaya yang ditanggung supplier (`BYA/...`), misalnya ongkir ke gudang |
| Credit note | nota kredit, potongan customer, saldo customer, CN | Potongan untuk customer (`CN/...`) sesudah Sales Order disetujui: memotong tagihan, jadi saldo, atau ditransfer, di menu Debit & Credit Note |
| Debit note | nota debit, klaim promo, klaim supplier, salah harga, DN | Tagihan ke supplier (`DN/...`) untuk promo, bonus, salah harga, atau biaya yang ditanggungnya, di menu Debit & Credit Note |
| Metode Pembayaran | metode bayar, payment method | Tunai, QRIS, Virtual Account, E-Wallet yang diaktifkan usaha |
| Midtrans Sandbox | mode tes, sandbox, pembayaran tes | Mode Midtrans untuk mencoba pembayaran tanpa uang asli; hasilnya tidak dihitung sebagai penjualan |
| Midtrans | payment gateway | Penyedia pembayaran untuk QRIS dan Virtual Account |
| E-Wallet | dompet digital, ewallet | Metode bayar GoPay, ShopeePay, OVO lewat Midtrans |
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
