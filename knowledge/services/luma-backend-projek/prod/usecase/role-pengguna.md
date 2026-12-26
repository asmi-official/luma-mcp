# Role pengguna dan akses menu — luma-backend-projek

## Ringkas

Owner membuat role untuk timnya (mis. "Kasir", "Manager") dan memilih menu yang boleh dipakai role itu. Role disimpan
sebagai `flex_params` `type_param = ROLE_OWNER` (unik per usaha); pasangan role↔menu di `role_menu_permissions`.

## Untuk user

Menu **Role Pengguna** (`/data-master/role-pengguna`, "Atur peran dan hak akses setiap anggota tim Anda"): kartu role
dengan ringkasan **Total Role**, **Total Pengguna**, **Akses Penuh**. Tambah role: nama (contoh "manager"), deskripsi
tanggung jawab, ikon, warna, lalu centang menu yang boleh diakses. Tingkat akses ditampilkan sebagai
**Akses Dasar / Menengah / Tinggi / Penuh**.

- Role dipakai saat menambah karyawan (menu **Karyawan**) dan akun pengelola cabang (menu **Cabang**).
- Karyawan hanya melihat menu yang dicentang di role-nya. **Dashboard** dan **Bantuan & Feedback** selalu terbuka. Membuka
  halaman lain menampilkan "Anda tidak punya akses ke menu ini", dan servernya juga menolak.
- Mencentang menu induk (contoh **Data Master**) ikut membuka semua submenu-nya.
- Hanya **Owner** yang bisa membuat, mengubah, dan menghapus role. Karyawan dengan menu **Role Pengguna** hanya melihat.
- Perubahan role langsung berlaku tanpa login ulang.
- "Role Anda tidak punya akses ke menu ini": minta Owner mencentang menu itu di role Anda.
- "Role tidak ditemukan": role sudah dihapus atau milik usaha lain.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Buat role + menunya | `POST /api/role-menu-permissions` | `role-menu-permissions/service.ts` `createRoleMenuPermissionService` |
| Daftar role + menu | `GET /api/role-menu-permissions` | `getAllRoleMenuPermissionsService` |
| Detail akses satu role | `GET /api/role-menu-permissions/detail?role_name=` | `getRoleMenuPermissionByRoleService` |
| Ubah role + sinkron menu | `PUT /api/role-menu-permissions/{flex_param_role_id}` | `updateRoleMenuPermissionService` |
| Hapus role + aksesnya | `DELETE /api/role-menu-permissions/{flex_param_role_id}` | `deleteRoleMenuPermissionService` |

Membaca butuh menu **Role Pengguna**; mengubah hanya Owner.

## Input

| Field | Wajib | Keterangan |
|---|---|---|
| `role_name` | Ya (buat) | nama role; bila sudah ada (tidak peduli huruf besar/kecil) dipakai ulang |
| `flex_param_menu_id` | Ya | array id menu `MENU_APP_LUMA`, minimal 1 |
| `description`, `icon`, `color_icon`, `color_bg_icon`, `active` | Tidak | metadata role |

Ubah: `flex_param_menu_id` adalah daftar lengkap (menu di luar daftar dihapus dari role); metadata opsional.

## Alur

1. Owner usaha: Owner → dirinya; user lain → `header_id` (tanpa `header_id` ditolak).
2. Buat: cari role bernama sama di usaha; tidak ada → buat `flex_params ROLE_OWNER`.
3. Validasi semua id menu ada dan bertipe `MENU_APP_LUMA`; pasangan yang sudah ada dilewati, sisanya disimpan sekaligus.
4. Ubah: role harus `ROLE_OWNER` milik usaha; metadata diperbarui bila dikirim; pasangan menu yang tidak ada di daftar
   baru dihapus, yang baru ditambah.
5. Hapus: semua pasangan role↔menu lalu baris role-nya dihapus (soft delete).
6. Pemeriksaan menu (`access/service.ts`): Owner selalu boleh; role lain boleh bila menu itu, atau menu induknya, diberikan ke
   role-nya. Dibaca dari database setiap permintaan. `GET /api/users/profile` mengirim `menus` yang boleh dibuka.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Menu kosong | `Validasi gagal` + `flex_param_menu_id wajib diisi minimal 1 id` | 400 | `role-menu-permissions/service.ts` |
| 2 | Bukan Owner mengubah role | `Hanya Owner yang dapat mengatur role dan akses menunya` | 403 | idem |
| 3 | Role tanpa menu yang dibutuhkan (semua menu) | `Role Anda tidak punya akses ke menu ini` | 403 | `middlewares/require-menu.ts` |
| 4 | Id menu tidak ada | `Menu tidak ditemukan: <id>, <id>` | 404 | idem |
| 5 | Id bukan menu | `Validasi gagal` + `flex_param_menu_id harus merujuk ke menu dengan type_param MENU_APP_LUMA` | 400 | idem |
| 6 | Role tidak ada / bukan milik usaha | `Role tidak ditemukan` | 404 | idem |
| 7 | Detail tanpa `role_name` | `Validasi gagal` + `role_name wajib diisi` | 400 | idem |
| 8 | Role tanpa akses menu | `Akses menu role tidak ditemukan` | 404 | idem |
| 9 | Hapus tanpa id | `Validasi gagal` + `flex_param_role_id wajib diisi` | 400 | idem |
| 10 | Ganti nama ke nama role lain | `Value param sudah digunakan untuk type param ini` | 409 | `flex-params/service.ts` |
| 11 | Role dinamai Owner | `Validasi gagal` + `Nama role Owner tidak boleh dipakai` | 400 | `access/service.ts` |

## Respons

`Akses menu untuk role berhasil dibuat` (201), `Berhasil mengambil data akses menu role` (role + `menus`),
`Berhasil mengambil akses menu role`, `Akses menu untuk role berhasil diupdate`, `Role dan akses menunya berhasil dihapus`.

## Data yang dicek

`flex_params` (`type_param = ROLE_OWNER`, `owner_id`), `role_menu_permissions` (`flex_param_role_id`,
`flex_param_menu_id`, `owner_id`), `karyawans.role` / `users.role` (nama role yang dipakai).

```relasi
Role Pengguna | membuka | /data-master/role-pengguna
Role Pengguna — tombol Tambah Role | memanggil | POST /api/role-menu-permissions
Role Pengguna | berisi | Akses menu role
Akses menu role | membutuhkan | Menu aplikasi
Role Anda tidak punya akses ke menu ini | diatur di | Role Pengguna
Role tidak ditemukan | ditolak bila | Aturan: role harus milik usaha yang sama
Karyawan | membutuhkan | Role Pengguna
Kategori Konten | membutuhkan | Akses menu role
```
