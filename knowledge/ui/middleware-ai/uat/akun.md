# Akun dan Profil — web Middleware AI

## Layar

| Layar | URL | Isi |
|---|---|---|
| Login | `/login` | **Email** (nama@perusahaan.com), **Password** |
| Register | `/register` | **Email**, **Password** ("Minimal 8 karakter"), **Ulangi password** |
| Profil | `/profile` | "Data akunmu di middleware, dan secret key untuk menyambungkan aplikasi lain.": Email, User ID, role (Admin/User), kartu secret key (**ApiKeysCard**) |

## Cara pakai

**Membuat secret key untuk Luma (AI Connect)**
1. Login, buka **Profil**.
2. Buat key baru (beri nama, mis. "Luma"), **salin saat itu juga** (hanya ditampilkan sekali).
3. Di Luma: menu **AI Connect** → opsi akun Middleware AI → tempel key `msk_...` → simpan.
4. Hapus key yang tidak dipakai (maks. 10 key).

**User aplikasi pihak ketiga** (dengan `X-User-Id`) cukup mendaftar sekali di `/register`.

| Tombol | API |
|---|---|
| Masuk | `POST /api/auth/login` |
| Daftar | `POST /api/auth/register` |
| (sesi) | `POST /api/auth/refresh`, `GET /api/auth/me` |
| Daftar / buat / hapus key | `GET`/`POST /api/api-keys`, `DELETE /api/api-keys/{id}` |

Detail: `middleware-skill-mcp-9router-ai/usecase/akses-dan-akun`, `middleware-skill-mcp-9router-ai/usecase/secret-key`.

```relasi
Profil | membuka | /profile
Login Middleware AI | membuka | /login
Register Middleware AI | membuka | /register
Register Middleware AI | memanggil | POST /api/auth/register
Profil | memanggil | DELETE /api/api-keys/{id}
Secret key user | lalu | AI Connect
```
