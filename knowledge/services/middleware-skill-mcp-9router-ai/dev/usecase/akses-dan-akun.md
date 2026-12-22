# Akses, akun, dan role — middleware-skill-mcp-9router-ai

## Ringkas

Middleware AI mengenali pemanggil lewat middleware global `Auth` (`internal/middleware/auth.go`) dengan tiga cara:

| Cara | Untuk | Header | `user_id` | Role |
|---|---|---|---|---|
| Token login | User yang register/login di web Middleware AI | `Authorization: Bearer <access_token>` (JWT) | dari token | `user` atau `admin` |
| Secret key user | Aplikasi lain milik satu user (mis. Luma lewat AI Connect) | `X-API-Key: msk_...` atau `Authorization: Bearer msk_...` | pemilik key | selalu `user` |
| Key aplikasi pihak ketiga | Aplikasi yang memakai middleware untuk usernya | `X-API-Key` (salah satu `API_KEYS`) + `X-User-Id` (id akun atau email yang **sudah terdaftar**) | id akun dari `m_users` | selalu `user` |

Role `admin` melihat dan mengelola data semua user di `/api/*`; `user` hanya miliknya. Skill selalu global.

## Untuk user

Web **Middleware AI**: halaman **Login** dan **Register** (email + password 8–72 karakter). Register selalu menghasilkan
role `user`. Secret key dibuat di halaman **Profil** (lihat `secret-key`).

- "Email sudah terdaftar": email itu sudah punya akun; login saja.
- "Email atau password salah": cek lagi; tidak ada fitur lupa password di kode ini.
- "user di header X-User-Id belum terdaftar di middleware": user aplikasi pihak ketiga harus daftar dulu di web Middleware AI.
- Sesi habis (15 menit): web memperbarui sendiri lewat refresh token (berlaku 30 hari).

## Pemicu

| Aksi | API | Akses |
|---|---|---|
| Register | `POST /api/auth/register` | publik |
| Login | `POST /api/auth/login` | publik |
| Perbarui token | `POST /api/auth/refresh` | publik |
| Akun yang login | `GET /api/auth/me` | token login |
| Cek hidup | `GET /`, `GET /health`, `GET /api/ping` | publik / auth |

Sumber: `internal/services/auth/*`, `internal/middleware/auth.go`, `internal/pkg/userctx/userctx.go`.

## Alur

1. `Auth` melewati jalur publik (`/`, `/health`, `/images/*`, `/videos/*`, register/login/refresh, callback OAuth MCP,
   link bertanda tangan, layar login AI bertiket).
2. Key berawalan `msk_` → cari pemiliknya (`m_api_keys`, disimpan sebagai hash SHA-256).
3. `Authorization: Bearer` berbentuk JWT → token login; role dari token. Token rusak tetap boleh lewat bila membawa
   `X-API-Key` yang valid.
4. `X-API-Key` cocok dengan `API_KEYS` → bila ada `X-User-Id`, cari akun (id atau email, cache 1 menit).
5. Endpoint yang datanya per user memakai `userctx.Require()` (identitas wajib); endpoint admin memakai
   `userctx.RequireAdmin()`.
6. Admin dibuat dari `ADMIN_EMAIL`/`ADMIN_PASSWORD` saat start, atau dengan mengubah `m_users.role` di database
   (berlaku setelah login ulang/refresh).

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Tanpa kredensial | `butuh Authorization: Bearer <access_token> (login), secret key dari halaman Profil, atau header X-API-Key` (`invalid_api_key`) | 401 |
| 2 | Secret key tidak dikenal | `secret key tidak dikenal atau sudah dihapus: buat key baru di halaman Profil web middleware` (`invalid_api_key`) | 401 |
| 3 | Access token rusak/kedaluwarsa | `access token tidak valid atau kedaluwarsa, perbarui lewat /api/auth/refresh` (`invalid_token`) | 401 |
| 4 | `X-User-Id` belum terdaftar | `user di header X-User-Id belum terdaftar di middleware: daftar dulu di web middleware AI, lalu kirim id akun atau email-nya` (`unknown_user`) | 403 |
| 5 | Gangguan cek key/user | `gagal mengecek secret key, coba lagi sebentar` / `gagal mengecek user, coba lagi sebentar` | 503 |
| 6 | Register email dipakai | `Email sudah terdaftar` | 409 |
| 7 | Login salah | `Email atau password salah` | 401 |
| 8 | Refresh salah | `Refresh token tidak valid atau kedaluwarsa` | 401 |
| 9 | `/me` tanpa token login | `Endpoint ini butuh access token login (Authorization: Bearer)` | 401 |
| 10 | Akun hilang | `Akun tidak ditemukan` | 401/404 |
| 11 | Body salah | `Validasi gagal` + pesan per field | 400 |
| 12 | Endpoint admin | `Hanya admin yang boleh mengakses ini` | 403 |
| 13 | Endpoint per user tanpa identitas | `Validasi gagal` (header `X-User-Id`) | 400 |

## Respons

```json
{"status":"success","data":{"user":{"id":"<uuid>","email":"budi@contoh.com","role":"user"},
 "access_token":"eyJ...","refresh_token":"eyJ...","token_type":"Bearer","expires_in":900,"refresh_expires_in":2592000}}
```

## Data yang dicek

`m_users` (`id`, `email` huruf kecil, `password` bcrypt, `role`), `m_api_keys`.

```relasi
Middleware AI | sama dengan | middleware-skill-mcp-9router-ai
Login Middleware AI | memanggil | POST /api/auth/login
user di header X-User-Id belum terdaftar di middleware: %s | ditolak bila | Aturan: user pihak ketiga harus terdaftar di middleware
Aturan: user pihak ketiga harus terdaftar di middleware | diatur di | Register Middleware AI
Secret key user | sama dengan | msk key
Admin middleware | dibedakan dengan | User middleware
```
