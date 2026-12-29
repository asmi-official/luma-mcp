# Database — luma-backend-projek

PostgreSQL, database `luma`. Struktur dikelola migrasi Umzug di `migrations/` (riwayat di tabel `migrations_meta`);
di development `sequelize.sync({ alter: true })` juga berjalan. Hampir semua tabel **soft delete** (`deleted_at`,
`deleted_by`) dan punya `created_by` / `updated_by` (email pengubah, atau `system` untuk worker), `user_id` (pembuat)
dan `owner_id` (usaha).

## Tabel

| Tabel | Isi | Kolom penting |
|---|---|---|
| `users` | Semua akun login | `email`, `username`, `phone` (unik global), `password` (bcrypt), `role`, `type_user` (`owner`/`pengelola_cabang`/`karyawan`/`pembeli`), `company_id`, `header_id` (Owner), `photo_url`, `agree`, `password_changed_at` |
| `password_resets` | Kode Lupa Password (tanpa soft delete) | `user_id`, `code_hash`, `attempts` (tebakan salah), `expires_at`, `created_at` |
| `companies` | Pusat, cabang, dan supplier | `company_type` (`branch` = pusat atau cabang, `supplier` = pemasok), `company_name`, `company_code` (4 karakter, unik), `company_cabang` (true = cabang), `header_id` (pusat; untuk supplier: cabang yang membeli), `owner_id`, `user_id`, `address`, `phone`, `contact_name` (penanggung jawab), `email`, dan `active` (ketiganya baru dipakai supplier; `active` = false berarti tidak dipakai lagi), `open_time`, `close_time`, `tax_rate` (pajak penjualan, persen), `business_type_id` (jenis usaha, `BUSINESS_TYPE`), `bank_name`, `bank_account_no`, `bank_account_name` (rekening untuk transfer Sales Order, atau rekening supplier) |
| `karyawans` | Data karyawan | `owner_id`, `branch_id` (company), `name`, `email`, `phone`, `employee_id` (unik per usaha), `role`, `flex_params_role_id`, `active` (akses login), `user_id` (akun), `last_login` |
| `karyawan_branches` | Cabang yang boleh dikelola karyawan | `karyawan_id`, `company_id` (unik per pasangan) |
| `flex_params` | Master serbaguna | `type_param` (`CATEGORY_OWNER`, `ROLE_OWNER`, `MENU_APP_LUMA`, `PAYMENT_METHODS`, `UNIT`, `TRANSACTION_SOURCE`, `VA_BANK`, `EWALLET`, `BUSINESS_TYPE`, `SOCIAL_PLATFORMS`, `CONTENT_CATEGORIES`, `CONTENT_FORMATS`), `value_param`, `description`, `owner_id` (null = global/bawaan), `company_id` (cabang, untuk kategori), `source_param_id` (kategori hasil salin: kategori paling awal), `conversion` (untuk satuan), `header_id`, `level`, `icon`, `color_icon`, `color_bg_icon`, `active`, `photo_url` |
| `role_menu_permissions` | Role ↔ menu | `owner_id`, `flex_param_role_id`, `flex_param_menu_id` (unik per kombinasi yang belum dihapus) |
| `naming_series` | Penghitung nomor dokumen | `type_naming_series` (`PRODUCT`, `INVOICE`, `KARYAWAN`, `PURCHASE`, `PRODUCTION`, `FEEDBACK`), `owner_id`, `prefix`, `year`, `company_code`, `seq` |
| `files` | File upload | `file_url`, `ref_id`, `ref_type` (`FILE_USER`, `FILE_PRODUCT`, `FILE_FLEX_PARAM`, `FILE_PURCHASE`, `FILE_MARKETING_CONTENT`, `FILE_MARKETING_BRIEF_ASSET`, aset pustaka) |
| `products` | Produk | `owner_id`, `company_id` (cabang), `sku`, `name` (unik per cabang), `category`, `category_id`, `unit`, `cost_price`, `sell_price` (DECIMAL 12,2; 0 = hanya dijual partai), `stock`, `bulk_price` (harga partai), `min_order`, `lead_time_days` (lama pengerjaan, hari; ketiganya boleh kosong), `made_to_order` (true = dibuat saat dipesan: `stock` tidak dipakai, bahannya yang berkurang), `active`, `promo_id`, `promo_discount`, `photo_url`, `stock_correction_reason`, `stock_corrected_at`, `stock_corrected_by` (koreksi stok terakhir), `source_product_id` (hasil salin: produk paling awal; kosong bila dibuat sendiri) |
| `promos` | Promo | `owner_id`, `company_id` (cabang), `name` (unik per cabang), `discount_type` (`percentage`/`fixed`/`special_price`), `discount_value`, `start_date`, `end_date`, `start_time`, `end_time`, `status` |
| `inventories` | Stok masuk: satu belanja barang/bahan | `owner_id`, `company_id`, `name`, `unit_id` (`UNIT`), `stock` (jumlah masuk), `remaining_stock` (sisa), `notes` |
| `inventory_items` | Produk pemakai barang + takaran | `inventory_id`, `product_id`, `quantity` (per 1 produk), `unit_id` |
| `purchases` | Pengeluaran/pembelian | `owner_id`, `purchase_number` (`PBL/...`), `purchase_date`, `company_id`, `supplier_name`, `note`, `total_amount` (DECIMAL 14,2; negatif = uang kembali dari supplier), `status` (`Draft`/`Selesai`/`Void`), `attachment_url`, `purchase_order_id` (terisi kalau tercatat dari PO), `delivery_order_id` (terisi kalau ongkir DO) |
| `purchase_items` | Rincian pembelian | `purchase_id`, `item_name`, `product_id`, `quantity` (desimal), `unit`, `unit_price`, `subtotal` |
| `transactions` | Transaksi penjualan (tanpa soft delete) | `owner_id`, `company_id`, `transaction_no` (`TRX-...`), `source_id` (`TRANSACTION_SOURCE`), `payment_method_id` (`PAYMENT_METHODS`), `status` (`pending`/`paid`/`cancelled`/`refunded`), `status_note`, `subtotal`, `discount`, `tax_rate`, `tax`, `total`, `cash_received`, `refunded_at`, `refunded_by`, `refund_restocked` (stoknya kembali atau tidak), `shift_id`, `refund_shift_id`, `paid_at`, `payment_proof` (JSONB dari Midtrans, atau bukti transfer bank untuk Sales Order), `is_test` (dibayar lewat Sandbox, tidak dihitung), `user_id` (kasir; Owner untuk pesanan QR), `customer_name` dan `customer_phone` (pesanan dari menu QR dan Sales Order), `sales_order_id` (pembayaran SO; stok tidak ikut berubah), `invoice_sent_at` dan `invoice_error` (hasil invoice WhatsApp otomatis), `delivered_at` (pesanan QR sudah dikirim ke pelanggan; kosong = masih menunggu) |
| `transaction_items` | Produk di transaksi | `transaction_id`, `product_id`, `product_name`, `quantity`, `normal_price`, `price`, `cost_price` (disalin saat dijual), `promo_id`, `made_to_order` (disalin saat dijual) |
| `cashier_shifts` | Buka dan tutup kasir (tanpa soft delete) | `owner_id`, `company_id`, `user_id` (kasir), `opening_cash`, `closing_cash`, `note`, `opened_at`, `closed_at`, `closed_by` |
| `sales_orders` | Pesanan partai dari toko online atau dibuat admin (tanpa soft delete) | `owner_id` (supplier), `company_id`, `so_no` (`SO/...`), `buyer_id` (kosong kalau dibuat admin), `buyer_name`, `contact_name`, `contact_phone`, `address`, `customer_po_no`, `note`, `status` (`waiting`/`confirmed`/`paid`/`sent`/`rejected`/`cancelled`), `total` (tanpa pajak), `confirmed_at`, `paid_at`, `sent_at`, `rejected_at`, `cancelled_at`, `reject_reason` (alasan ditolak atau dibatalkan), `transfer_proof_url`, `transfer_proof_at`, `transfer_reject_reason` (bukti transfer dan alasan ditolaknya), `invoice_sent_at`, `invoice_error`, `is_test` (dibayar lewat Sandbox), `refund_due` (uang customer yang harus dikembalikan: kelebihan transfer, atau transfer SO yang batal), `refund_proof_url`, `refunded_at`, `refunded_by`, `confirmed_by` (nama yang menerima pesanan), `check_code` (kode QR, berbeda dari `id`) |
| `sales_order_items` | Produk di Sales Order | `sales_order_id`, `product_id`, `product_name`, `unit`, `quantity`, `price`, `lead_time_days` (disalin saat dipesan) |
| `sales_order_transfers` | Uang transfer yang sudah dicocokkan, satu baris per transfer | `sales_order_id`, `amount`, `proof_url`, `recorded_by`, `created_at` |
| `delivery_orders` | Pengiriman satu Sales Order (tanpa soft delete) | `owner_id`, `company_id`, `sales_order_id`, `do_no` (`DO/...`), `status` (`shipping`/`checking`/`received`/`cancelled`), `recipient_name`, `sender_name` (driver kalau jasa angkut), `address`, `courier` (kosong = tim sendiri), `driver_phone`, `vehicle_no`, `shipping_paid_by` (`company`/`customer`), `shipping_cost`, `receipt_uploaded_at`, `receipt_reject_reason`, `original_returned_at`, `issued_by`/`received_by`/`cancelled_by` (nama saat itu), `cancel_reason`, `shortage_reason` (kenapa diterima kurang), `receipt_url` (foto surat jalan), `received_at`, `cancelled_at`, `note_sent_at` (surat jalan terakhir terkirim ke WhatsApp customer), `check_code` (kode QR, berbeda dari `id`) |
| `delivery_order_items` | Jumlah per produk di satu DO | `delivery_order_id`, `sales_order_item_id`, `quantity`, `stock_before` (stok sebelum dipotong; kosong = stoknya tidak dipotong), `made_to_order`, `received_quantity` (diterima customer; kosong = sama dengan `quantity`), `returned_quantity` (kembali ke gudang dan masih bagus) |
| `productions` | Pembuatan satu produk dari bahan (tanpa soft delete) | `owner_id`, `company_id`, `production_no` (`PRD/...`), `status` (`running`/`done`/`cancelled`), `product_id`, `product_name`, `unit`, `quantity` (rencana), `result_quantity` (yang jadi), `failure_note`, `worker_name`, `started_by`, `finished_at`, `finished_by`, `cancelled_at`, `cancelled_by`, `cancel_reason` |
| `material_uses` | Bahan yang terpakai per stok masuk | `inventory_id`, `name`, `unit`, `quantity`, salah satu dari `production_id`, `transaction_id`, `delivery_order_id`, `returned_at` (terisi = bahannya sudah kembali) |
| `return_orders` | Return dari customer atau ke supplier (tanpa soft delete) | `owner_id`, `company_id`, `return_no` (`RT/...`), `type` (`sales` = dari customer, `purchase` = ke supplier), `kind` (`damaged` = barang rusak, `unfulfilled` = SO lunas yang tidak bisa dipenuhi), `status` (`proposed`/`revising`/`open` = resmi/`done`/`cancelled`), `resolution` (`replacement`/`refund`), `sales_order_id`, `delivery_order_id` (barang rusak dari customer), `purchase_order_id` (tipe `purchase`), `reason`, `photo_url`, `history` (JSON usulan jumlah dan permintaan ubah), `approved_by`, `approved_at`, `approval_recorded_by` dan `approval_proof_url` (terisi kalau dicatat penjual, bukan lewat link), `refund_amount` (disepakati sejak usulan), `refund_account`, `document_sent_at`, `check_code` (kode QR), `refund_proof_url`, `is_test`, `issued_by`, `finished_at`, `finished_by`, `cancelled_at`, `cancelled_by`, `cancel_reason` |
| `return_order_items` | Jumlah per produk di satu return | `return_order_id`, `sales_order_item_id` atau `purchase_order_item_id`, `quantity`, `refund_amount` (bagiannya dari uang kembali) |
| `purchase_orders` | Pesanan bahan ke supplier (tanpa soft delete) | `owner_id`, `company_id`, `po_no` (`PO/...`), `status` (`ordered`/`partial`/`received`/`cancelled`), `supplier_id`, data supplier dan rekeningnya saat terbit (`supplier_name`, `supplier_contact`, `supplier_phone`, `supplier_address`, `bank_*`), `delivery_address`, `needed_date`, `note`, `total`, `issued_by`, `sent_at` (PDF terkirim ke WhatsApp), `paid_at`, `paid_by`, `paid_amount`, `received_at`, `closed_at`, `closed_by`, `close_reason`, `cancelled_at`, `cancelled_by`, `cancel_reason`, `approved_at`/`approved_by` (supplier setuju), `change_request` + `change_requested_at`/`change_requested_by` (supplier minta diubah), `check_code` (kode QR) |
| `purchase_order_items` | Barang di PO | `purchase_order_id`, `name`, `unit_id`, `unit`, `quantity`, `price`, `products` (JSON: produk pemakai dan takarannya) |
| `purchase_payments` | Pembayaran PO dan jawaban supplier (tanpa soft delete) | `purchase_order_id`, `purchase_id` (Pengeluarannya), `kind` (`full`; `deposit` dan `final` belum dipakai), `amount`, `paid_date`, `proof_url`, `recorded_by`, `sent_at`, `auto_confirm_at` (batas 3 hari), `received_at`, `received_by` (kosong = dikonfirmasi otomatis), `denied_at`, `denied_by`, `denied_note`, `cancelled_at`, `cancelled_by`, `cancel_reason` |
| `purchase_receipts` | Satu kedatangan barang dari supplier | `purchase_order_id`, `return_order_id` (terisi = barang pengganti dari return), `photo_url` (foto surat jalan), `reject_photo_url`, `received_by`, `recorded_by` |
| `purchase_receipt_items` | Jumlah yang datang per barang | `purchase_receipt_id`, `purchase_order_item_id`, `quantity` (yang diterima baik), `rejected_quantity`, `reject_reason`, `bonus_quantity` (masuk stok tanpa tagihan), `excess_quantity` (kelebihan yang dikembalikan), `inventory_id` (stok masuk yang dibuatnya; kosong kalau semuanya ditolak) |
| `payment_gateways` | Credential Midtrans | `owner_id`, `provider` (`MIDTRANS`), `environment` (`sandbox`/`production`), `is_active`, `merchant_id`, `client_key`, `server_key` (terenkripsi), `is_connected` |
| `payment_methods` | Metode bayar usaha | `owner_id`, `key_payment_param_id` (`PAYMENT_METHODS`), `payment_gateway_id`, `active` |
| `ai_connector_credentials` | Secret key Middleware AI usaha | `owner_id`, `api_key` (terenkripsi), `key_prefix`, `source` (`own`/`automatic`), `account_email`, `account_password` (terenkripsi), `is_connected`, `last_error`, `last_checked_at`, `trial_chats` dan `trial_insights` (jatah coba AI bawaan yang sudah terpakai) |
| `ai_chats` | Obrolan Chat AI | `owner_id`, `user_id`, `title`, `summary`, `summarized_until` |
| `ai_chat_messages` | Tanya jawab Chat AI | `chat_id`, `question`, `attachments` (nama file saja), `answer` |
| `mcp_connections` | Sambungan AI milik Owner (Luma MCP) dan key API integrasi | `owner_id`, `name`, `type` (`key`/`login` = Luma MCP, `api` = API integrasi), `key_prefix`, `access` (izin data dan cabang key `api`; `test` = key uji coba), `last_used_at`, `expires_at`, `callback_id` dan `callback_token` (terenkripsi) untuk memanggil AI-nya, `callback_error`; rahasia berupa hash |
| `notifications` | Kabar di tombol lonceng, semua jenis | `type`, `title`, `message`, `menu`, `reference_id`, `company_id`, `user_id` (hanya untuk satu orang), `read_by` (yang sudah membaca), `details` (persen lalu laporan salin ke cabang) |
| `feedbacks` | Laporan ke tim Luma | `feedback_number` (`FB/...`), `type`, `title`, `module`, `details`, `status`, `attachment_url`, `reporter_name` |
| `feedback_status_histories` | Riwayat status laporan | `feedback_id`, `status`, `note` |
| `feedback_responses` | Tanggapan tim | `feedback_id`, `author_name`, `message` |
| `marketing_social_accounts` | Akun sosial media | `owner_id`, `platform_id`, `publish_mode` (`api`/`manual`), `account_name`, `username`, `external_id`, token terenkripsi, `token_expires_at`, `status` (`connected`/`expired`/`error`), `is_active`, `last_error`, `last_checked_at` |
| `marketing_briefs` | Brief brand | `owner_id`, `brand_name` (unik per cabang), `description`, `target_audience`, `brand_colors`, `hashtags` (JSONB), `notes`, `version`, `is_active` |
| `marketing_brief_assets` | Logo, foto produk, dan contoh gaya brief | `brief_id`, `kind` (`logo`/`foto_produk`/`contoh_gaya`), `name`, `product_id`, `file_id`, `file_url`, `position`, `is_active` |
| `marketing_asset_folders` | Folder Pustaka Aset | `owner_id`, `name` (unik per cabang) |
| `marketing_assets` | Aset Pustaka Aset | `owner_id`, `folder_id`, `name`, `media_type` (`image`/`video`), `file_url`, `thumbnail_url` |
| `marketing_contents` | Konten buatan AI atau diunggah sendiri (`brief_id` kosong) | `owner_id`, `brief_id`, `brief_version`, `platform_id`, `format_id`, `category_id`, `prompt`, `media_type` (`image`/`carousel`/`story`/`video`), `mcp_connection_id` (dibuat AI milik Owner), `mcp_called_at`, `is_manual` (gambar diunggah pengguna), `slide_count`, `slides` (JSONB: `prompt`, `file_id`, `url` per slide), `duration_sec`, `story_template`, `with_text_overlay`, `with_music`, `music_url`, `brand_colors`, `status`, `error`, `evaluation`, `style_notes`, `image_prompt`, `image_model`, `result_url`, `thumbnail_url`, `caption`, `scheduled_at`, `reviewed_at`, `reviewed_by`, `started_at`, `finished_at` |
| `marketing_content_scenes` | Adegan video | `content_id`, `position`, `title`, `duration_sec`, `visual`, `dialog`, `speaker`, `on_screen_text`, `music_level` (`full`/`soft`/`none`), `uses_product`, `status`, `attempts`, `clip_url`, `error` |
| `marketing_content_references` | Referensi konten | `content_id`, `asset_id`, `position` |
| `marketing_schedules` | Jadwal tayang | `owner_id`, `name`, `brief_id`, `category_id`, `category_ids` (bergantian tiap hari tayang; kosong = `category_id`), `theme`, `media_type`, `slide_count`, `duration_sec`, `story_template`, `with_text_overlay`, `with_music`, `mcp_connection_id`, `is_manual`, `prepare_weekly`, `with_story`, `facebook_single_image`, `repeat_type` (`once`/`daily`/`weekly`), `days_of_week`, `publish_times`, `start_date`, `end_date`, `is_active` |
| `marketing_schedule_accounts` | Akun tujuan jadwal | `schedule_id`, `social_account_id` |
| `marketing_schedule_references` | Referensi jadwal | `schedule_id`, `asset_id`, `position` |
| `marketing_publications` | Tayang per akun | `owner_id`, `schedule_id`, `content_id`, `social_account_id`, `scheduled_at`, `status`, `error`, `permalink`, `published_at`, `insights` (JSONB: `reach`, `views`, `likes`, `comments`, `shares`, `saves`, `interactions`), `insights_at` |
| `marketing_audience_snapshots` | Audiens per akun per hari | `owner_id`, `company_id`, `social_account_id`, `snapshot_date` (unik per akun), `status` (`ready`/`too_small`/`need_permission`/`empty`), `followers`, `reach`, `views`, `interactions` (28 hari), `demographics` (JSONB: `followers`/`engaged` → `age`/`gender`/`city`/`country` → jumlah orang) |
| `migrations_meta` | Riwayat migrasi | nama file migrasi |

## Relasi utama

- `users.header_id` → Owner; `users.company_id` → `companies` (tempat pengelola cabang / karyawan).
- `companies.header_id` → company pusat (supplier: cabang yang membeli); `companies.owner_id` → Owner.
- `karyawans.branch_id` → `companies`; `karyawans.user_id` → `users`; `karyawans.flex_params_role_id` → `flex_params`.
- `products.company_id`, `promos.company_id`, dan `company_id` di semua tabel `marketing_*` utama → `companies` (cabang pemilik).
- `karyawan_branches.karyawan_id` → `karyawans`; `karyawan_branches.company_id` → `companies`.
- `companies.business_type_id` → `flex_params` (`Layanan & Penjualan`, `Supply Chain`, `Keduanya`).
- `products.category_id` → `flex_params`; `products.promo_id` → `promos`; `products.source_product_id` → `products`. `flex_params.source_param_id` → `flex_params`.
- `inventory_items.inventory_id` → `inventories`; `inventory_items.product_id` → `products`; `inventories.company_id` → `companies`.
- `purchase_items.purchase_id` → `purchases`; `purchase_items.product_id` → `products`.
- `transaction_items.transaction_id` → `transactions`; `transaction_items.product_id` → `products`.
- `sales_order_transfers.sales_order_id` → `sales_orders`; `purchases.delivery_order_id` → `delivery_orders`.
- `sales_order_items.sales_order_id` → `sales_orders`; `sales_order_items.product_id` → `products`.
- `delivery_orders.sales_order_id` → `sales_orders`; `delivery_order_items.delivery_order_id` → `delivery_orders`; `delivery_order_items.sales_order_item_id` → `sales_order_items`.
- `transactions.return_order_id` → `return_orders`: transaksi yang batal otomatis karena seluruh pesanannya dikembalikan. Untuk penjualan, transaksi ini tetap dihitung (`status = 'paid' OR return_order_id IS NOT NULL`), lalu uangnya dikurangi lewat `return_orders` di tanggal kembalinya.
- `return_orders.delivery_order_id` → `delivery_orders` (DO asal); `delivery_orders.return_order_id` → `return_orders` (hanya DO pengganti); `return_order_items.return_order_id` → `return_orders`; `return_order_items.sales_order_item_id` → `sales_order_items`.
- `purchase_orders.supplier_id` → `companies` (`supplier`), `purchase_orders.company_id` → `companies` (cabang pemesan); `purchases.purchase_order_id`, `return_orders.purchase_order_id`, `purchase_order_items.purchase_order_id`, dan `purchase_receipts.purchase_order_id` → `purchase_orders`; `purchase_receipt_items.inventory_id` → `inventories`.
- `sales_orders.company_id` → `companies` (cabang supplier); `sales_orders.buyer_id` → `users` (pembeli).
- `transactions.sales_order_id` → `sales_orders`.
- `transactions.company_id` → `companies`; `transactions.user_id` → `users`.
- `transactions.shift_id` dan `refund_shift_id` → `cashier_shifts`; `cashier_shifts.company_id` → `companies`.
- `payment_methods.payment_gateway_id` → `payment_gateways`.
- `marketing_contents.brief_id` → `marketing_briefs`; `marketing_publications.content_id` → `marketing_contents`;
  `marketing_publications.social_account_id` dan `marketing_audience_snapshots.social_account_id` → `marketing_social_accounts`.

## Yang perlu diingat saat membaca data

- Selalu saring `deleted_at IS NULL` (soft delete) dan `owner_id` usaha yang ditanya.
- Credential (Midtrans, token sosial media, secret key middleware) terenkripsi; tidak bisa dibaca langsung dari tabel.
- `inventories` dan `products.stock` terpisah: transaksi lunas mengurangi `products.stock`, belum mengurangi `remaining_stock`.
- Cabang tidak punya tabel sendiri: cari `companies` dengan `company_cabang = true`.
- Supplier juga ada di `companies`: saring `company_type = 'branch'` untuk pusat dan cabang, `'supplier'` untuk supplier.

```relasi
luma-backend-projek | menyimpan data di | luma
Company pusat | berisi | Cabang
Pembelian | berisi | Rincian barang pembelian
Transaksi | berisi | Produk terjual
Konten pemasaran | berisi | Tayang konten
```
